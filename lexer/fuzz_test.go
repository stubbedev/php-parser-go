package lexer

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	errEmptyToken  = "empty token %s at %d"
	errNotLossless = "not lossless: %q"
)

func FuzzLex(f *testing.F) {
	for _, s := range snippetsAnd(f, snippetCases, malformedSnippetCases, versionSnippetCases) {
		f.Add(s, uint8(token.Latest))
	}
	f.Fuzz(func(t *testing.T, src string, minor uint8) {
		var b strings.Builder
		for _, tok := range Lex(src, token.Version(minor%uint8(token.Latest+1))) {
			if tok.End <= tok.Start {
				t.Fatalf(errEmptyToken, tok.Kind, tok.Start)
			}
			b.WriteString(tok.Text(src))
		}
		if b.String() != src {
			t.Fatalf(errNotLossless, src)
		}
	})
}
