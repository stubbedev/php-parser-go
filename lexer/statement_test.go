package lexer

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	statementStartCases = "statement_starts.txt"
	filterAll           = "all tokens"
	filterSignificant   = "significant tokens"
	errNoToken          = "%s: no token %q"
	errStatementStart   = "%s: StatementStart = %q, want %q"
)

func TestStatementStart(t *testing.T) {
	for _, tc := range casefile.Fixed(t, statementStartCases, 4) {
		name, src, from, want := tc[0], tc[1], tc[2], tc[3]
		t.Run(name, func(t *testing.T) {
			lexed := Lex(src, token.Latest)
			if src[0] != token.CharLessThan {
				lexed = LexCode(src, token.Latest)
			}
			for _, filter := range []struct {
				name   string
				tokens []Token
			}{
				{filterAll, lexed},
				{filterSignificant, Significant(lexed)},
			} {
				tokens := filter.tokens
				at := -1
				for i, tok := range tokens {
					if tok.Text(src) == from {
						at = i
					}
				}
				if at < 0 {
					t.Fatalf(errNoToken, filter.name, from)
				}
				if got := StatementStart(tokens, at); tokens[got].Text(src) != want {
					t.Errorf(errStatementStart, filter.name, tokens[got].Text(src), want)
				}
			}
		})
	}
}
