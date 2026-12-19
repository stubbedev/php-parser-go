//go:build windows || darwin

package composer_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	ignoringCaseCases = "classes_ignoring_case.txt"
	errClassesAt      = "classes at %q: %q"
)

func TestClassesAtIgnoresCase(t *testing.T) {
	a := load(t, fstest.MapFS{composer.ManifestFile: file(fixture(t, manifestFixture))}, nil)
	for _, c := range casefile.Read(t, ignoringCaseCases) {
		for _, path := range []string{
			strings.ToUpper(projectDir) + strings.TrimPrefix(abs(c[0]), projectDir),
			strings.TrimSuffix(abs(c[0]), token.TextSourceExtension) + strings.ToUpper(token.TextSourceExtension),
		} {
			if got := a.ClassesAt(path); !slices.Equal(got, c[1:]) {
				t.Errorf(errClassesAt, path, got)
			}
		}
	}
}
