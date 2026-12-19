package difftest_test

import (
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/difftest"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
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
)

var update = flag.Bool(updateFlag, false, updateUsage)

func TestSample(t *testing.T) {
	cb, files := codextest.Load(t, sampleDir)
	findings := readReport(t, sampleReport)
	issues := difftest.Analyze(analyzer.New(cb), files)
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
	cb, files := loadCorpus(t, root, strings.Fields(readFile(t, pathsFile)))
	issues := difftest.Analyze(analyzer.New(cb), files)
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

func loadCorpus(t *testing.T, root string, dirs []string) (*codex.Codebase, []codextest.File) {
	t.Helper()
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		t.Fatal(err)
	}
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	analysed := map[string]bool{}
	for _, dir := range dirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, token.TextSourceExtension) {
				analysed[path] = true
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for path := range analysed {
		sources = append(sources, path)
	}
	slices.Sort(sources)
	sources = slices.Compact(sources)
	index := project.New(autoload, token.Latest)
	cb := codex.New(index, token.Latest)
	files := make([]codextest.File, 0, len(analysed))
	for _, path := range sources {
		src := readFile(t, path)
		tree, err := parser.Parse(src, token.Latest)
		if err != nil {
			t.Fatal(err)
		}
		resolved := names.Resolve(tree, src)
		index.Set(path, symbols.Build(tree, src, resolved))
		scan := codex.Scan(tree, src, resolved)
		cb.Set(path, scan)
		if !analysed[path] {
			closeTree(t, tree.Close)
			continue
		}
		t.Cleanup(func() { closeTree(t, tree.Close) })
		files = append(files, codextest.File{Path: path, Src: src, Tree: tree, Names: resolved, Scan: scan})
	}
	return cb, files
}

func closeTree(t *testing.T, close func() error) {
	t.Helper()
	if err := close(); err != nil {
		t.Error(err)
	}
}

func noEnv(string) (string, bool) { return token.TextNone, false }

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
