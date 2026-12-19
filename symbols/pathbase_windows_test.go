package symbols_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/symbols"
)

func TestPathBaseOf(t *testing.T) {
	for s, want := range map[string]symbols.PathBase{
		`C:\x.php`:         symbols.Absolute,
		"C:/x.php":         symbols.Absolute,
		`\\server\s\x.php`: symbols.Absolute,
		"/etc/x.php":       symbols.Absolute,
		`\x.php`:           symbols.Absolute,
		`.\x.php`:          symbols.FromWorkingDir,
		`..\x.php`:         symbols.FromWorkingDir,
		"./x.php":          symbols.FromWorkingDir,
		`lib\x.php`:        symbols.FromIncludePath,
	} {
		if got := symbols.PathBaseOf(s); got != want {
			t.Errorf("%q: %s, want %s", s, got, want)
		}
	}
}
