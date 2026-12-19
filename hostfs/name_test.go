package hostfs

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	errName = "Name(%q) = %q, want %q"
	errAbs  = "Abs(%q) = %q, want %q"
)

func checkNames(t *testing.T, cases string) {
	t.Helper()
	for _, c := range casefile.Fixed(t, cases, 2) {
		abs, name := c[0], c[1]
		if got := Name(abs); got != name {
			t.Errorf(errName, abs, got, name)
		}
		if got := Abs(name); got != abs {
			t.Errorf(errAbs, name, got, abs)
		}
	}
}
