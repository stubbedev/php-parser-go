package token

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	foldCases  = "fold.txt"
	errCompare = "CompareFoldASCII(%q, %q) = %d, want %d"
	errEqual   = "EqualFoldASCII(%q, %q) = %v, want %v"
	errLower   = "AppendLowerASCII(%q) = %q, want %q"
)

func TestFoldASCII(t *testing.T) {
	prefix := []byte(foldCases)
	for _, c := range casefile.Fixed(t, foldCases, 4) {
		a, b, want, lower := c[0], c[1], casefile.Int(t, c[2]), c[3]
		if got := CompareFoldASCII(a, []byte(b)); got != want {
			t.Errorf(errCompare, a, b, got, want)
		}
		if got := EqualFoldASCII([]byte(a), b); got != (want == 0) {
			t.Errorf(errEqual, a, b, got, want == 0)
		}
		if got := AppendLowerASCII(prefix, a); string(got[len(prefix):]) != lower || string(got[:len(prefix)]) != foldCases {
			t.Errorf(errLower, a, got, lower)
		}
	}
}
