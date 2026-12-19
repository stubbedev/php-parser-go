package doctrine_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/doctrine"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture     = "testdata/app"
	repoDir     = "src/Repository"
	serviceDir  = "src/Service"
	xmlMappings = "config/doctrine/*.xml"
	goldenFile  = "testdata/app.txt"
)

func sources(tb testing.TB) (codextest.Project, []string) {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	mappings, err := filepath.Glob(filepath.Join(p.Root, xmlMappings))
	if err != nil {
		tb.Fatal(err)
	}
	return p, append(slices.Clip(p.Sources), mappings...)
}

func discover(tb testing.TB) (*codex.Codebase, []codextest.File, *doctrine.Mapping) {
	tb.Helper()
	p, paths := sources(tb)
	cb, files := p.Load(tb, token.Latest, []string{repoDir, serviceDir})
	mapping, err := doctrine.Discover(p.FS, paths)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, mapping
}

func configured(cb *codex.Codebase, mapping *doctrine.Mapping) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = doctrine.Extensions(cb, mapping)
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files, mapping := discover(t)
	golden.Check(t, goldenFile, codextest.Report(analyzer.New(cb, configured(cb, mapping)), files, codextest.Base))
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files, mapping := discover(b)
	codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb, mapping))
}

func BenchmarkDiscover(b *testing.B) {
	p, paths := sources(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := doctrine.Discover(p.FS, paths); err != nil {
			b.Fatal(err)
		}
	}
}
