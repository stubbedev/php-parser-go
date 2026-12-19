package lexer

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	lastSegmentCases = "last_segments.txt"
	isLabelCases     = "is_label.txt"
	errLastSegment   = "LastSegment(%q) = %q, want %q"
	errIsLabel       = "IsLabel(%q) = %t, want %t"
)

func TestLastSegment(t *testing.T) {
	for _, c := range casefile.Fixed(t, lastSegmentCases, 2) {
		name, want := c[0], c[1]
		if got := LastSegment(name); got != want {
			t.Errorf(errLastSegment, name, got, want)
		}
	}
}

func TestIsLabel(t *testing.T) {
	for _, c := range casefile.Fixed(t, isLabelCases, 2) {
		s, want := c[0], casefile.Bool(t, c[1])
		if got := IsLabel(s); got != want {
			t.Errorf(errIsLabel, s, got, want)
		}
	}
}
