package types_test

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	testdata        = "testdata"
	docCases        = "doc.txt"
	errorCases      = "errors.txt"
	containsCases   = "contains.txt"
	hierarchyFile   = "hierarchy.txt"
	commentMark     = string(rune(token.CharHash))
	fieldSep        = string(rune(token.CharTab))
	returnStart     = "/** @return "
	returnEnd       = " */"
	selfClass       = `App\Model`
	parentClass     = `App\Base`
	templateNames   = "T U"
	templateOwner   = "test"
	substituteCases = "substitute.txt"
	truthCases      = "truthiness.txt"
	boundTemplate   = "T"
	yes             = "yes"
	no              = "no"
	truthy          = "truthy"
	falsy           = "falsy"
	maybe           = "maybe"
	noText          = ""

	errFields      = "%s: %q has %d fields, want %d"
	errConvert     = "%s: %v"
	errGot         = "%s: got %s, want %s"
	errWantError   = "%s: got error %v, want one starting %q"
	errRoundTrip   = "%s: printed as %s, which converts to %s"
	errBuiltTwice  = "%s: built twice as %d and %d"
	errImported    = "%s: imported as %s"
	errWantAnswer  = "%s: want %q, not yes or no"
	errContains    = "%s contains %s: got %v, want %v"
	errSubstituted = "%s with T as %s: got %s, want %s"
	backslash      = string(rune(token.CharBackslash))
)

type scope struct{ a *types.Arena }

func (scope) Class(name string, _ uint32) string { return strings.TrimPrefix(name, backslash) }
func (scope) Self() string                       { return selfClass }
func (scope) Parent() string                     { return parentClass }
func (scope) Alias(string) (types.Type, bool)    { return types.Type{}, false }

func (s scope) Template(name string) (types.Type, bool) {
	if !slices.Contains(strings.Fields(templateNames), name) {
		return types.Type{}, false
	}
	return s.a.Template(name, templateOwner, types.Type{}), true
}

func cases(tb testing.TB, name string, fields int) [][]string {
	tb.Helper()
	f, err := os.Open(filepath.Join(testdata, name))
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()
	var out [][]string
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		line := lines.Text()
		if line == noText || strings.HasPrefix(line, commentMark) {
			continue
		}
		parts := strings.Split(line, fieldSep)
		if len(parts) != fields {
			tb.Fatalf(errFields, name, line, len(parts), fields)
		}
		out = append(out, parts)
	}
	if err := lines.Err(); err != nil {
		tb.Fatal(err)
	}
	return out
}

func convert(a *types.Arena, src string) (types.Type, error) {
	comment := returnStart + src + returnEnd
	var d phpdoc.Doc
	d.Parse(comment, ast.Span{End: uint32(len(comment))})
	if len(d.Errors) > 0 {
		return types.Type{}, errors.New(d.Errors[0].Message)
	}
	return a.FromDoc(d.Tags[0].Type, scope{a})
}

func mustConvert(tb testing.TB, a *types.Arena, src string) types.Type {
	tb.Helper()
	t, err := convert(a, src)
	if err != nil {
		tb.Fatalf(errConvert, src, err)
	}
	return t
}

func TestFromDoc(t *testing.T) {
	a := types.NewArena()
	for _, c := range cases(t, docCases, 2) {
		if got := mustConvert(t, a, c[0]).String(); got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
	}
}

func TestFromDocErrors(t *testing.T) {
	a := types.NewArena()
	for _, c := range cases(t, errorCases, 2) {
		_, err := convert(a, c[0])
		if err == nil || !strings.HasPrefix(err.Error(), c[1]) {
			t.Errorf(errWantError, c[0], err, c[1])
		}
	}
}

func TestPrintedTypesConvertToThemselves(t *testing.T) {
	a := types.NewArena()
	for _, c := range cases(t, docCases, 2) {
		first := mustConvert(t, a, c[0])
		if again := mustConvert(t, a, first.String()); !types.Equal(first, again) {
			t.Errorf(errRoundTrip, c[0], first, again)
		}
	}
}

func TestHashConsing(t *testing.T) {
	a := types.NewArena()
	for _, c := range cases(t, docCases, 2) {
		first, second := mustConvert(t, a, c[0]), mustConvert(t, a, c[0])
		if first.ID() != second.ID() {
			t.Errorf(errBuiltTwice, c[0], first.ID(), second.ID())
		}
	}
}

func TestImport(t *testing.T) {
	from, to := types.NewArena(), types.NewArena()
	for _, c := range cases(t, docCases, 2) {
		original := mustConvert(t, from, c[0])
		if copied := to.Import(original); copied.Arena() != to || !types.Equal(original, copied) || copied.String() != c[1] {
			t.Errorf(errImported, c[0], copied)
		}
	}
}

type hierarchy map[string][]string

func (h hierarchy) Extends(class, ancestor string) bool {
	if strings.EqualFold(class, ancestor) {
		return true
	}
	for _, parent := range h[strings.ToLower(class)] {
		if strings.EqualFold(parent, ancestor) {
			return true
		}
	}
	return false
}

func (hierarchy) Filter(string) types.ClassFilter     { return types.ClassOnly }
func (hierarchy) Final(string) bool                   { return false }
func (hierarchy) Invokable(string) bool               { return false }
func (hierarchy) Variance(string, int) types.Variance { return types.Invariant }

func (hierarchy) Property(*types.Arena, string, string) (types.Type, bool) {
	return types.Type{}, false
}

func (h hierarchy) Lift(dst *types.Arena, named types.Type, ancestor string) (types.Type, bool) {
	if !h.Extends(named.Class(), ancestor) {
		return types.Type{}, false
	}
	args := make([]types.Type, named.Len())
	for i := range args {
		args[i] = named.At(i)
	}
	return dst.Named(ancestor, types.Exact, args...), true
}

func TestContains(t *testing.T) {
	h := hierarchy{}
	for _, c := range cases(t, hierarchyFile, 2) {
		key := strings.ToLower(c[0])
		h[key] = append(h[key], c[1])
	}
	a := types.NewArena()
	checker := types.NewChecker(h)
	for _, c := range cases(t, containsCases, 3) {
		container, input := mustConvert(t, a, c[0]), mustConvert(t, a, c[1])
		want := c[2] == yes
		if c[2] != yes && c[2] != no {
			t.Fatalf(errWantAnswer, c[0], c[2])
		}
		if got := checker.Contains(container, input); got != want {
			t.Errorf(errContains, container, input, got, want)
		}
	}
}

func TestSubstitute(t *testing.T) {
	a := types.NewArena()
	for _, c := range cases(t, substituteCases, 3) {
		bound := mustConvert(t, a, c[1])
		bind := func(tpl types.Type) (types.Type, bool) { return bound, tpl.Name() == boundTemplate }
		if got := a.Substitute(mustConvert(t, a, c[0]), bind).String(); got != c[2] {
			t.Errorf(errSubstituted, c[0], c[1], got, c[2])
		}
	}
}

var truthNames = [...]string{types.MaybeTruthy: maybe, types.AlwaysTruthy: truthy, types.AlwaysFalsy: falsy}

func TestTruthiness(t *testing.T) {
	a := types.NewArena()
	for _, c := range cases(t, truthCases, 2) {
		if got := truthNames[types.Truthiness(mustConvert(t, a, c[0]))]; got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
	}
}
