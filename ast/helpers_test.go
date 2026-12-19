package ast_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const errNoKindNamed = "no kind is named %s"

func mustParse(tb testing.TB, src string, version token.Version) *ast.File {
	tb.Helper()
	tree, err := parser.Parse(src, version)
	return treetest.Keep(tb, tree, err)
}

func kindNamed(tb testing.TB, name string) ast.Kind {
	tb.Helper()
	for k := range ast.Kind(ast.NumKinds) {
		if k.String() == name {
			return k
		}
	}
	tb.Fatalf(errNoKindNamed, name)
	return ast.KindInvalid
}
