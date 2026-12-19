//go:build windows || darwin

package composer_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestClassesAtIgnoresCase(t *testing.T) {
	a := load(t, fstest.MapFS{"composer.json": file(manifest)}, nil)
	for _, path := range []string{
		strings.ToUpper(projectDir) + strings.TrimPrefix(abs("src/Http/Kernel.php"), projectDir),
		strings.TrimSuffix(abs("src/Http/Kernel.php"), ".php") + ".PHP",
	} {
		if got := a.ClassesAt(path); !slices.Equal(got, []string{`App\Http\Kernel`}) {
			t.Errorf("classes at %q: %q", path, got)
		}
	}
}
