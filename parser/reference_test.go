package parser

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	parseScript = `    try {
        token_get_all($source, TOKEN_PARSE);
        echo $path, "\tok\n";
    } catch (CompileError $e) {
        echo $path, "\t", $e->getLine(), ": ", str_replace("\n", " ", $e->getMessage()), "\n";
    }`
	phpParsesClean     = "ok"
	lineMessage        = "%d: %s"
	newline            = string(rune(token.CharNewline))
	carriageReturn     = string(rune(token.CharCarriageReturn))
	mismatchShown      = 15
	errMismatch        = "%s\n    PHP: %s\n    us:  %s"
	errDisagreeWithPHP = "%d of %d sources disagree with PHP %s on syntax errors, first: \n%s"
)

func lineOf(src string, offset uint32) int {
	return strings.Count(src[:offset], newline) + 1
}

func describe(src string, errs []ast.Error) string {
	if len(errs) == 0 {
		return phpParsesClean
	}
	return fmt.Sprintf(lineMessage, lineOf(src, errs[0].Start), errs[0].Message)
}

func compareWithPHP(t *testing.T, php phpref.PHP, sources map[string]string) {
	t.Helper()
	want := php.Run(t, parseScript, sources)
	var mismatches []string
	for name, src := range sources {
		got := mustParse(t, src, php.Version).Errors
		phpOK := want[name] == phpParsesClean
		if phpOK != (len(got) == 0) {
			mismatches = append(mismatches, fmt.Sprintf(errMismatch, name, want[name], describe(src, got)))
		}
	}
	sort.Strings(mismatches)
	if len(mismatches) > 0 {
		t.Errorf(errDisagreeWithPHP, len(mismatches), len(sources), php.Version, strings.Join(mismatches[:min(mismatchShown, len(mismatches))], newline))
	}
}

// The corpus comparisons are the package's slowest tests, each version a PHP
// process and a parse of the whole corpus, so they run in parallel with each
// other and with TestOperatorTreesMatchPHPParser.
func TestParserAgreesWithPHPOnTheCorpus(t *testing.T) {
	t.Parallel()
	refs := phpref.Versions(t)
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	for _, php := range refs {
		t.Run(php.Version.String(), func(t *testing.T) {
			t.Parallel()
			compareWithPHP(t, php, sources)
		})
	}
}
