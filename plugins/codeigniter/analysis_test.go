package codeigniter_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/codeigniter"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture     = "testdata/app"
	analysedDir = "app/Controllers"
	goldenFile  = "testdata/app.txt"
)

func discover(tb testing.TB) (*codex.Codebase, []codextest.File, *codeigniter.App) {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	cb, files := p.Load(tb, token.Latest, []string{analysedDir})
	app, err := codeigniter.Discover(p.FS, p.Sources)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, app
}

func configured(cb *codex.Codebase, app *codeigniter.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = codeigniter.Extensions(cb, app)
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files, app := discover(t)
	golden.Check(t, goldenFile, codextest.Report(analyzer.New(cb, configured(cb, app)), files, codextest.Base))
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files, app := discover(b)
	codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb, app))
}

func BenchmarkDiscover(b *testing.B) {
	p := codextest.Composer(b, fixture)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := codeigniter.Discover(p.FS, p.Sources); err != nil {
			b.Fatal(err)
		}
	}
}
