package lexer

import (
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	bracketsSrc = "<?php #[A([1, [2]])] f(g(1), {2}); [ ;"
	errCloseAt  = "open %d %q: close at %d, want %d"
)

func TestMatchingClose(t *testing.T) {
	toks := Significant(Lex(bracketsSrc, token.Latest))
	for open, want := range map[int]int{1: 12, 3: 11, 4: 10, 14: 23, 16: 18, 20: 22, 2: -1, 25: -1} {
		if got := MatchingClose(toks, open); got != want {
			t.Errorf(errCloseAt, open, toks[open].Text(bracketsSrc), got, want)
		}
	}
}
