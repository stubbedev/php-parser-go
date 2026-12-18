package parser

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/token"
)

func mustParse(tb testing.TB, src string, version token.Version) *ast.File {
	tb.Helper()
	tree, err := Parse(src, version)
	return treetest.Keep(tb, tree, err)
}

func mustParseGrammars(tb testing.TB, grammars GrammarRange, src string) *ast.File {
	tb.Helper()
	tree, err := grammars.Parse(src)
	return treetest.Keep(tb, tree, err)
}
