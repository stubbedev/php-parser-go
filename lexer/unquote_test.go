package lexer

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	unquoteCases = "unquote.txt"
	errUnquote   = "%s: got %q, %v; want %q, %v"
)

func TestUnquote(t *testing.T) {
	for _, c := range casefile.Fixed(t, unquoteCases, 3) {
		lit, want, wantOK := c[0], c[1], casefile.Bool(t, c[2])
		got, ok := Unquote(lit)
		if got != want || ok != wantOK {
			t.Errorf(errUnquote, lit, got, ok, want, wantOK)
		}
	}
}
