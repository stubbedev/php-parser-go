package hostfs

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	foldCases    = "fold.txt"
	srvDir       = "srv"
	appDir       = "App"
	srcDir       = "src"
	classFile    = "A.php"
	otherDir     = "x"
	lowerFile    = "a.php"
	upperExtFile = "a.PHP"
	shortName    = "p"
	upperRoot    = "/A"
	lowerRoot    = "/a"
	errFold      = "fold(%q) and fold(%q) agree %t, EqualFold disagrees"
	errWithin    = "Within(%q, %q) = %q %t, want %q %t"
	errCaseRule  = "Key and Same disagree with the host's case rule"
)

func TestFold(t *testing.T) {
	for _, pair := range casefile.Fixed(t, foldCases, 2) {
		if same := fold(pair[0]) == fold(pair[1]); same != strings.EqualFold(pair[0], pair[1]) {
			t.Errorf(errFold, pair[0], pair[1], same)
		}
	}
}

func TestWithin(t *testing.T) {
	dir := filepath.Join(string(filepath.Separator)+srvDir, appDir)
	file := filepath.Join(dir, srcDir, classFile)
	for _, c := range []struct {
		dir, p, rel string
		ok          bool
	}{
		{dir, file, filepath.Join(srcDir, classFile), true},
		{dir + string(filepath.Separator), file, filepath.Join(srcDir, classFile), true},
		{dir, dir, token.TextNone, false},
		{dir, dir + otherDir + string(filepath.Separator) + lowerFile, token.TextNone, false},
		{strings.ToUpper(dir), file, filepath.Join(srcDir, classFile), foldsCase},
	} {
		if rel, ok := Within(c.dir, c.p); ok != c.ok || (ok && rel != c.rel) {
			t.Errorf(errWithin, c.dir, c.p, rel, ok, c.rel, c.ok)
		}
	}
	if (Key(upperRoot) == Key(lowerRoot)) != foldsCase || Same(upperRoot, lowerRoot) != foldsCase || HasSuffix(upperExtFile, token.TextSourceExtension) != foldsCase || !HasSuffix(lowerFile, token.TextSourceExtension) || HasSuffix(shortName, token.TextSourceExtension) {
		t.Error(errCaseRule)
	}
}
