package builtins_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/caseversion"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	tableCases        = "tables.txt"
	hostConstantCases = "host_constants.txt"
	tableClasses      = "classes"
	tableFunctions    = "functions"
	tableConstants    = "constants"
	coreExtension     = "Core"
	releaseSeparator  = "."
	unknownConstant   = "UNKNOWN"
	allErrors         = "E_ALL"
	errStubError      = "PHP %s: %v"
	errHas            = "PHP %s has %s %s: %t, want %t"
	errRelease        = "PHP %s stubs come from PHP %s with %q"
	errTable          = "unknown table %q"
	errHostConstant   = "%s = %v, which differs between hosts"
	errAllErrors      = "E_ALL = %v"
	errKeyword        = "PHP %s: %s is a language construct, not a function"
	errRedeclared     = "PHP %s: the extension stubs declare %s, which Reflection declares"
	errInspectCalls   = "PHP %s: Inspect called its function %d times"
	errInspectTable   = "PHP %s: the %s of the inspected tree differ from those of Table"
)

var tables = map[string]func(*symbols.Table) []string{
	tableClasses:   classes,
	tableFunctions: functions,
	tableConstants: constants,
}

func TestStubsParseCleanly(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		tree, err := parser.Parse(builtins.Source(v), builtins.Syntax)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tree.Errors {
			t.Errorf(errStubError, v, e)
		}
		if err := tree.Close(); err != nil {
			t.Error(err)
		}
	}
}

func namesOf[S interface{ Name() string }](seq func(func(S) bool)) []string {
	var out []string
	for s := range seq {
		out = append(out, s.Name())
	}
	return out
}

func TestTables(t *testing.T) {
	for _, c := range casefile.Fixed(t, tableCases, 5) {
		what, name, from, to := c[0], c[2], caseversion.Read(t, c[3]), caseversion.Read(t, c[4])
		have, ok := tables[c[1]]
		if !ok {
			t.Fatalf(errTable, c[1])
		}
		for v := token.PHP74; v <= token.Latest; v++ {
			want := v >= from && v <= to
			if got := slices.Contains(have(builtins.Table(v)), name); got != want {
				t.Errorf(errHas, v, what, name, got, want)
			}
		}
	}
	for v := token.PHP74; v <= token.Latest; v++ {
		if !slices.Contains(builtins.Extensions(v), coreExtension) || !strings.HasPrefix(builtins.Release(v), v.String()+releaseSeparator) {
			t.Errorf(errRelease, v, builtins.Release(v), builtins.Extensions(v))
		}
	}
}

func TestInspectSeesTheTreeOfTable(t *testing.T) {
	for _, v := range []token.Version{token.PHP74, token.Latest} {
		calls := 0
		builtins.Inspect(v, func(tree *ast.File, src string, resolved *names.Table) {
			calls++
			got := symbols.Build(tree, src, resolved)
			for what, list := range tables {
				if !slices.Equal(list(got), list(builtins.Table(v))) {
					t.Errorf(errInspectTable, v, what)
				}
			}
		})
		if calls != 1 {
			t.Errorf(errInspectCalls, v, calls)
		}
	}
}

func TestHostConstantsHaveNoValue(t *testing.T) {
	hostConstants := casefile.Strings(t, hostConstantCases)
	for c := range builtins.Table(token.Latest).Constants() {
		switch {
		case slices.Contains(hostConstants, c.Name()):
			if len(c.Parts()) != 1 || c.Parts()[0].Text != unknownConstant {
				t.Errorf(errHostConstant, c.Name(), c.Parts())
			}
		case c.Name() == allErrors:
			if len(c.Parts()) != 1 || c.Parts()[0].Text == unknownConstant {
				t.Errorf(errAllErrors, c.Parts())
			}
		}
	}
}

func TestKeywordsAreNotFunctions(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		for _, keyword := range []string{token.TextExit, token.TextDie} {
			if slices.Contains(functions(builtins.Table(v)), keyword) {
				t.Errorf(errKeyword, v, keyword)
			}
		}
	}
}

func TestExtensionsDeclareOnlyWhatReflectionLacks(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		reflection := builtins.Reflection(v)
		own, err := symbols.Parse(reflection, builtins.Syntax)
		if err != nil {
			t.Fatal(err)
		}
		declared := map[string]bool{}
		for _, name := range slices.Concat(classes(own), functions(own), constants(own)) {
			declared[strings.ToLower(name)] = true
		}
		all := builtins.Table(v)
		for _, s := range slices.Concat(extensionNames(all.Classes(), reflection), extensionNames(all.Functions(), reflection), extensionNames(all.Constants(), reflection)) {
			if declared[strings.ToLower(s)] {
				t.Errorf(errRedeclared, v, s)
			}
		}
	}
}

func extensionNames[S interface {
	Name() string
	Span() ast.Span
}](seq func(func(S) bool), reflection string) []string {
	var out []string
	for s := range seq {
		if int(s.Span().Start) >= len(reflection) {
			out = append(out, s.Name())
		}
	}
	return out
}

func classes(t *symbols.Table) []string   { return namesOf(t.Classes()) }
func functions(t *symbols.Table) []string { return namesOf(t.Functions()) }
func constants(t *symbols.Table) []string { return namesOf(t.Constants()) }
