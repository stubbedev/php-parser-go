package laminas_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/laminas"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture     = "testdata/app"
	analysedDir = "src/Checks"
	goldenFile  = "testdata/app.txt"
)

func discover(tb testing.TB) (*codex.Codebase, []codextest.File, *laminas.App) {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	cb, files := p.Load(tb, token.Latest, []string{analysedDir})
	app, err := laminas.Discover(p.FS, p.Autoload)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, app
}

func configured(cb *codex.Codebase, app *laminas.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = laminas.Extensions(cb, app)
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
		if _, err := laminas.Discover(p.FS, p.Autoload); err != nil {
			b.Fatal(err)
		}
	}
}
