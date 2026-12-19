package codex_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	containsCases = "contains.txt"
	returnStart   = "/** @return "
	returnEnd     = " */"
	yes           = "yes"
	errContains   = "%s contains %s: got %v, want %v"
	errDocType    = "%s: %v"
)

type plainScope struct{}

func (plainScope) Class(name string, _ uint32) string {
	return strings.TrimPrefix(name, string(rune(token.CharBackslash)))
}
func (plainScope) Template(string) (types.Type, bool) { return types.Type{}, false }
func (plainScope) Alias(string) (types.Type, bool)    { return types.Type{}, false }
func (plainScope) Self() string                       { return token.TextNone }
func (plainScope) Parent() string                     { return token.TextNone }

func docType(tb testing.TB, a *types.Arena, src string) types.Type {
	tb.Helper()
	comment := returnStart + src + returnEnd
	var d phpdoc.Doc
	d.Parse(comment, ast.Span{End: uint32(len(comment))})
	t, err := a.FromDoc(d.Tags[0].Type, plainScope{})
	if err != nil {
		tb.Fatalf(errDocType, src, err)
	}
	return t
}

func TestContainsThroughTheCodebase(t *testing.T) {
	cb, _ := codebase(t, projectDir)
	checker := types.NewChecker(cb)
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, containsCases, 3) {
		container, input := docType(t, a, c[0]), docType(t, a, c[1])
		if got, want := checker.Contains(container, input), c[2] == yes; got != want {
			t.Errorf(errContains, container, input, got, want)
		}
	}
}
