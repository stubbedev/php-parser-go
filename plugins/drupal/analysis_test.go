package drupal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/drupal"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture       = "testdata/site"
	analysisFile  = "testdata/analysis.txt"
	siteFile      = "testdata/site.txt"
	usageDir      = "web/modules/custom/mymod/src/Usage"
	hooksDir      = "web/core/modules/node/src/Hook"
	lineRoot      = "root %s"
	lineExtension = "extension %s %s"
	lineFile      = "file %s"
	lineNamespace = "namespace %s %s"
	lineSource    = "source %s"
)

func discover(tb testing.TB) (codextest.Project, *drupal.Site) {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	site, err := drupal.Discover(p.FS, p.Autoload)
	if err != nil {
		tb.Fatal(err)
	}
	return p, site
}

type loaded struct {
	root  string
	site  *drupal.Site
	cb    *codex.Codebase
	files []codextest.File
}

func load(tb testing.TB) loaded {
	tb.Helper()
	p, site := discover(tb)
	extra, err := site.Sources(p.FS)
	if err != nil {
		tb.Fatal(err)
	}
	p.Sources = append(p.Sources, extra...)
	cb, files := p.Load(tb, token.Latest, []string{usageDir, hooksDir}, site.Files()...)
	return loaded{root: p.Root, site: site, cb: cb, files: files}
}

func plain() analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Severities[analyzer.UnusedParameter] = analyzer.Error
	return cfg
}

func configured(cb *codex.Codebase, site *drupal.Site) analyzer.Config {
	cfg := plain()
	cfg.Extensions = drupal.Extensions(cb, site)
	return cfg
}

func TestExtensions(t *testing.T) {
	l := load(t)
	filter := func(f codextest.File, issues []analyzer.Issue) []analyzer.Issue {
		return l.site.Filter(f.Input(), issues)
	}
	report := codextest.ReportFiltered(analyzer.New(l.cb, configured(l.cb, l.site)), l.files, codextest.Relative(t, l.root), filter)
	golden.Check(t, analysisFile, report)
}

func TestDiscover(t *testing.T) {
	p, site := discover(t)
	path := func(abs string) string { return codextest.Rel(t, p.Root, abs) }
	lines := []string{fmt.Sprintf(lineRoot, path(site.Root()))}
	for _, e := range site.Extensions() {
		lines = append(lines, fmt.Sprintf(lineExtension, e.Name, path(e.Dir)))
	}
	for _, f := range site.Files() {
		lines = append(lines, fmt.Sprintf(lineFile, path(f)))
	}
	for _, ns := range site.Namespaces() {
		lines = append(lines, fmt.Sprintf(lineNamespace, ns.Prefix, path(ns.Dir)))
	}
	sources, err := site.Sources(p.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sources {
		lines = append(lines, fmt.Sprintf(lineSource, path(s)))
	}
	golden.Check(t, siteFile, strings.Join(lines, token.TextNewline))
}

func BenchmarkAnalyze(b *testing.B) {
	l := load(b)
	codextest.BenchmarkAnalyze(b, l.cb, l.files, plain(), configured(l.cb, l.site))
}

func BenchmarkDiscover(b *testing.B) {
	p := codextest.Composer(b, fixture)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := drupal.Discover(p.FS, p.Autoload); err != nil {
			b.Fatal(err)
		}
	}
}
