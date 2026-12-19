package token

import "testing"

func TestLineBreak(t *testing.T) {
	for _, c := range []struct {
		s        string
		at, next int
	}{
		{"", -1, -1},
		{"abc", -1, -1},
		{"a\nb", 1, 2},
		{"a\r\nb", 1, 3},
		{"a\rb", 1, 2},
		{"a\r", 1, 2},
		{"a\n\rb", 1, 2},
	} {
		if at, next := LineBreak(c.s); at != c.at || next != c.next {
			t.Errorf("%q: %d %d, want %d %d", c.s, at, next, c.at, c.next)
		}
	}
}
