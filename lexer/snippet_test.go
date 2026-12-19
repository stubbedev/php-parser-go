package lexer

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	lexSourceStartCases = "lex_source_starts.txt"
	errFirstToken       = "%q: first token %v, want %s"
)

func TestLexSourceReadsASourceWithoutAnOpenTagAsCode(t *testing.T) {
	for _, tc := range casefile.Fixed(t, lexSourceStartCases, 2) {
		src, first := tc[0], tc[1]
		tokens := LexSource(src, token.Latest)
		if len(tokens) == 0 || tokens[0].Kind.String() != first {
			t.Errorf(errFirstToken, src, tokens, first)
		}
	}
}
