package parser

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	programCases   = "programs.txt"
	versionLatest  = "latest"
	versionNever   = "never"
	errCaseVersion = "case version %q reads as PHP %s"
)

func programs(tb testing.TB) []string {
	tb.Helper()
	return casefile.Strings(tb, programCases)
}

func caseVersion(tb testing.TB, field string) token.Version {
	tb.Helper()
	switch field {
	case versionLatest:
		return token.Latest
	case versionNever:
		return token.Latest + 1
	}
	v, err := token.ParseVersion(field)
	if err != nil {
		tb.Fatal(err)
	}
	if v.String() != field {
		tb.Fatalf(errCaseVersion, field, v)
	}
	return v
}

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
