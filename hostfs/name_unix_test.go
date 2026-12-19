//go:build !windows

package hostfs

import "testing"

func TestNameAndAbs(t *testing.T) {
	for abs, name := range map[string]string{"/": ".", "/a": "a", "/a/b.php": "a/b.php"} {
		if got := Name(abs); got != name {
			t.Errorf("Name(%q) = %q, want %q", abs, got, name)
		}
		if got := Abs(name); got != abs {
			t.Errorf("Abs(%q) = %q, want %q", name, got, abs)
		}
	}
}
