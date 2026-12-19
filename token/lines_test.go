package token

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	lineBreakCases = "line_breaks.txt"
	errLineBreak   = "%q: %d %d, want %d %d"
)

func TestLineBreak(t *testing.T) {
	for _, c := range casefile.Fixed(t, lineBreakCases, 3) {
		s, wantAt, wantNext := c[0], casefile.Int(t, c[1]), casefile.Int(t, c[2])
		if at, next := LineBreak(s); at != wantAt || next != wantNext {
			t.Errorf(errLineBreak, s, at, next, wantAt, wantNext)
		}
	}
}
