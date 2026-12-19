package hostfs

import "testing"

func TestNameAndAbs(t *testing.T) {
	for abs, name := range map[string]string{
		`C:\`:                  "C:",
		`C:\a`:                 "C:/a",
		`D:\a\b.php`:           "D:/a/b.php",
		`\\server\share`:       "UNC/server/share",
		`\\server\share\a.php`: "UNC/server/share/a.php",
	} {
		if got := Name(abs); got != name {
			t.Errorf("Name(%q) = %q, want %q", abs, got, name)
		}
		if got := Abs(name); got != abs {
			t.Errorf("Abs(%q) = %q, want %q", name, got, abs)
		}
	}
	if got := Name(`C:/a/b.php`); got != "C:/a/b.php" {
		t.Errorf("forward slashes: %q", got)
	}
}
