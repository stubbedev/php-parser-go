package parser

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const errLineBreaks = "%s parses differently with %q line breaks: %d nodes, %d errors, %d docs, want %d, %d, %d"

func shape(tb testing.TB, src string) ([]ast.Kind, int, int) {
	tb.Helper()
	tree, err := Parse(src, token.Latest)
	if err != nil {
		tb.Fatal(err)
	}
	defer func() {
		if err := tree.Close(); err != nil {
			tb.Error(err)
		}
	}()
	var kinds []ast.Kind
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		kinds = append(kinds, n.Kind())
		return true
	})
	return kinds, len(tree.Errors), len(slices.Collect(tree.Docs()))
}

func TestCorpusParsesTheSameWithEveryLineBreak(t *testing.T) {
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		lf := strings.ReplaceAll(src, token.TextCRLF, newline)
		kinds, errs, docs := shape(t, lf)
		for _, brk := range []string{token.TextCRLF, carriageReturn} {
			gotKinds, gotErrs, gotDocs := shape(t, strings.ReplaceAll(lf, newline, brk))
			if !slices.Equal(gotKinds, kinds) || gotErrs != errs || gotDocs != docs {
				t.Errorf(errLineBreaks, path, brk, len(gotKinds), gotErrs, gotDocs, len(kinds), errs, docs)
			}
		}
	}
}
