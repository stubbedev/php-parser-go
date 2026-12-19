package composer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	missingClassCases = "missing_classes.txt"
	errNotGenerated   = "read the %s, want the generated maps"
	errMismatch       = "%s: %q, Composer finds %q"
	errFoundFew       = "Composer finds only %d of %d classes"
	logSummary        = "%d classes, %d found, %d mismatches"
)

const findFile = `    static $loader;
    if (!$loader) { $loader = require $argv[1]; }
    $file = $loader->findFile($path);
    echo $path, "\t", $file === false ? '' : realpath($file), "\n";`

func TestCandidatesMatchComposer(t *testing.T) {
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	php := phpref.LocalPHP(t, token.PHP83)
	root, err := filepath.EvalSymlinks(phpref.CorpusDir())
	if err != nil {
		t.Fatal(err)
	}
	a, err := composer.Load(composer.Host{FS: hostfs.OS(), LookupEnv: func(string) (string, bool) { return token.TextNone, false }}, root)
	if err != nil {
		t.Fatal(err)
	}
	if a.Source() != composer.Generated {
		t.Fatalf(errNotGenerated, a.Source())
	}
	classes := map[string]string{}
	for _, class := range casefile.Strings(t, missingClassCases) {
		classes[class] = token.TextNone
	}
	for _, src := range sources {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for c := range symbols.Build(tree, src, names.Resolve(tree, src)).Classes() {
			classes[c.Name()] = token.TextNone
		}
	}
	want := php.Run(t, findFile, classes, phpref.Autoload())
	mismatches, found := 0, 0
	for class := range classes {
		if want[class] != token.TextNone {
			found++
		}
		got := token.TextNone
		for c := range a.Candidates(class) {
			if _, err := os.Stat(c); err == nil {
				got = c
				break
			}
		}
		if got != want[class] {
			mismatches++
			if mismatches <= 10 {
				t.Errorf(errMismatch, class, got, want[class])
			}
		}
	}
	if found < len(classes)/2 {
		t.Errorf(errFoundFew, found, len(classes))
	}
	t.Logf(logSummary, len(classes), found, mismatches)
}
