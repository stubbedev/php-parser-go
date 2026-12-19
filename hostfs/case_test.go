package hostfs

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	for _, pair := range [][2]string{{"ABC", "abc"}, {"Straße", "STRASSE"}, {"K", "\u212a"}, {"Ǆ", "ǆ"}} {
		if same := fold(pair[0]) == fold(pair[1]); same != strings.EqualFold(pair[0], pair[1]) {
			t.Errorf("fold(%q) and fold(%q) agree %t, EqualFold disagrees", pair[0], pair[1], same)
		}
	}
}

func TestWithin(t *testing.T) {
	dir := filepath.Join(string(filepath.Separator)+"srv", "App")
	file := filepath.Join(dir, "src", "A.php")
	for _, c := range []struct {
		dir, p, rel string
		ok          bool
	}{
		{dir, file, filepath.Join("src", "A.php"), true},
		{dir + string(filepath.Separator), file, filepath.Join("src", "A.php"), true},
		{dir, dir, "", false},
		{dir, dir + "x" + string(filepath.Separator) + "a.php", "", false},
		{strings.ToUpper(dir), file, filepath.Join("src", "A.php"), foldsCase},
	} {
		if rel, ok := Within(c.dir, c.p); ok != c.ok || (ok && rel != c.rel) {
			t.Errorf("Within(%q, %q) = %q %t, want %q %t", c.dir, c.p, rel, ok, c.rel, c.ok)
		}
	}
	if (Key("/A") == Key("/a")) != foldsCase || Same("/A", "/a") != foldsCase || HasSuffix("a.PHP", ".php") != foldsCase || !HasSuffix("a.php", ".php") || HasSuffix("p", ".php") {
		t.Errorf("Key and Same disagree with the host's case rule")
	}
}
