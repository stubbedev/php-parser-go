package difftest_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/difftest"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	updateFlag      = "update"
	updateUsage     = "rewrite the golden file and the thresholds from the current output"
	reportEnvVar    = "PHPSTAN_REPORT"
	sampleDir       = "testdata/sample"
	sampleReport    = "testdata/sample.json"
	sampleGolden    = "testdata/sample.txt"
	pathsFile       = "testdata/paths.txt"
	thresholdsFile  = "testdata/thresholds.txt"
	thresholdMargin = 0.02
	unexpectedLimit = 200
	goldenMode      = 0o600
	sectionBreak    = "\n"
	msgNoReport     = "no PHPStan report to compare with (set " + reportEnvVar + " to the JSON PHPStan writes over the paths in " + pathsFile + ")"
	msgMetrics      = "the analyzer against PHPStan:\n%s"
	msgUnexpected   = "%d issues PHPStan does not report, the first %d:\n%s"
	msgUnmapped     = "PHPStan identifiers with no analyzer code:\n%s"
	errMismatch     = "output differs from %s:\n got:\n%s\nwant:\n%s"
	errOutside      = "%s is outside the corpus %s"
	phpstanPHP      = token.PHP84
)

var update = flag.Bool(updateFlag, false, updateUsage)

func TestSample(t *testing.T) {
	cb, files := codextest.Load(t, sampleDir)
	findings := readReport(t, sampleReport)
	issues := difftest.Analyze(analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel)), files)
	for i := range issues {
		issues[i].Path = filepath.ToSlash(issues[i].Path)
	}
	result := difftest.Compare(issues, findings)
	got := difftest.FormatMetrics(result.Metrics()) + sectionBreak +
		difftest.FormatIssues(result.Unexpected, unexpectedLimit) + sectionBreak +
		difftest.FormatUnmapped(result.Unmapped)
	if *update {
		writeFile(t, sampleGolden, got)
		return
	}
	if want := readFile(t, sampleGolden); got != want {
		t.Errorf(errMismatch, sampleGolden, got, want)
	}
	metrics := result.Metrics()
	thresholds, err := difftest.ParseThresholds(difftest.FormatThresholds(metrics, thresholdMargin))
	if err != nil {
		t.Fatal(err)
	}
	if err := thresholds.Check(metrics); err != nil {
		t.Error(err)
	}
}

func TestThresholdsFollowTheMapping(t *testing.T) {
	thresholds, err := difftest.ParseThresholds(readFile(t, thresholdsFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := thresholds.Check(difftest.Compare(nil, nil).Metrics()); err != nil {
		t.Error(err)
	}
}

func TestPHPStan(t *testing.T) {
	report := os.Getenv(reportEnvVar)
	if report == token.TextNone {
		t.Skip(msgNoReport)
	}
	root := phpref.CorpusDir()
	findings := readReport(t, report)
	for i := range findings {
		findings[i].Path = relative(t, root, findings[i].Path)
	}
	cb, files := codextest.LoadComposer(t, root, strings.Fields(readFile(t, pathsFile)), phpstanPHP)
	issues := difftest.Analyze(analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel)), files)
	for i := range issues {
		issues[i].Path = relative(t, root, issues[i].Path)
	}
	result := difftest.Compare(issues, findings)
	metrics := result.Metrics()
	t.Logf(msgMetrics, difftest.FormatMetrics(metrics))
	t.Logf(msgUnexpected, len(result.Unexpected), min(unexpectedLimit, len(result.Unexpected)), difftest.FormatIssues(result.Unexpected, unexpectedLimit))
	t.Logf(msgUnmapped, difftest.FormatUnmapped(result.Unmapped))
	if *update {
		writeFile(t, thresholdsFile, difftest.FormatThresholds(metrics, thresholdMargin))
		return
	}
	thresholds, err := difftest.ParseThresholds(readFile(t, thresholdsFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := thresholds.Check(metrics); err != nil {
		t.Error(err)
	}
}

func relative(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		t.Fatalf(errOutside, path, root)
	}
	return rel
}

func readReport(t *testing.T, path string) []difftest.Finding {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	findings, err := difftest.ParseReport(f)
	if err != nil {
		t.Fatal(err)
	}
	return findings
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), goldenMode); err != nil {
		t.Fatal(err)
	}
}
