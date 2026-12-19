package lexer_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/lexer"
)

func TestIsNumeric(t *testing.T) {
	for s, want := range map[string]bool{
		"0": true, "12": true, "-1": true, "+1.5": true, ".5": true, "5.": true, "1e3": true, "1E-3": true,
		" 12": true, "12 ": true, "\t\n12\n": true, "": false, ".": false, "-": false, "1e": false, "0x1A": false,
		"1_000": false, "abc": false, "12abc": false, "1 2": false, "e3": false, "--1": false,
	} {
		if got := lexer.IsNumeric(s); got != want {
			t.Errorf("IsNumeric(%q) = %v, want %v", s, got, want)
		}
	}
}
