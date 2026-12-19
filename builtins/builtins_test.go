package builtins_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/internal/casefile"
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
	latestVersion     = "latest"
	coreExtension     = "Core"
	releaseSeparator  = "."
	unknownConstant   = "UNKNOWN"
	allErrors         = "E_ALL"
	errStubError      = "PHP %s: %v"
	errHas            = "PHP %s has %s %s: %t, want %t"
	errRelease        = "PHP %s stubs come from PHP %s with %q"
	errTable          = "unknown table %q"
	errVersion        = "reading version %q: %v"
	errHostConstant   = "%s = %v, which differs between hosts"
	errAllErrors      = "E_ALL = %v"
	errKeyword        = "PHP %s: %s is a language construct, not a function"
)

var tables = map[string]func(*symbols.Table) []string{
	tableClasses:   classes,
	tableFunctions: functions,
	tableConstants: constants,
}

func TestStubsParseCleanly(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		tree, err := parser.Parse(builtins.Source(v), v)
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

func names[S interface{ Name() string }](seq func(func(S) bool)) []string {
	var out []string
	for s := range seq {
		out = append(out, s.Name())
	}
	return out
}

func version(tb testing.TB, field string) token.Version {
	tb.Helper()
	if field == latestVersion {
		return token.Latest
	}
	v, err := token.ParseVersion(field)
	if err != nil {
		tb.Fatalf(errVersion, field, err)
	}
	return v
}

func TestTables(t *testing.T) {
	for _, c := range casefile.Fixed(t, tableCases, 5) {
		what, name, from, to := c[0], c[2], version(t, c[3]), version(t, c[4])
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

func classes(t *symbols.Table) []string   { return names(t.Classes()) }
func functions(t *symbols.Table) []string { return names(t.Functions()) }
func constants(t *symbols.Table) []string { return names(t.Constants()) }
