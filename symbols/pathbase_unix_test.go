//go:build !windows

package symbols_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/symbols"
)

func TestPathBaseOf(t *testing.T) {
	for s, want := range map[string]symbols.PathBase{
		"/etc/x.php": symbols.Absolute,
		"./x.php":    symbols.FromWorkingDir,
		"../x.php":   symbols.FromWorkingDir,
		"x.php":      symbols.FromIncludePath,
		".x.php":     symbols.FromIncludePath,
		`.\x.php`:    symbols.FromIncludePath,
		`C:\x.php`:   symbols.FromIncludePath,
		"":           symbols.FromIncludePath,
	} {
		if got := symbols.PathBaseOf(s); got != want {
			t.Errorf("%q: %s, want %s", s, got, want)
		}
	}
}
