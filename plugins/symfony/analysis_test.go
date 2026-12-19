package symfony_test

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/symfony"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture        = "testdata/app"
	containerXML   = "testdata/container.xml"
	analysedDir    = "src"
	compiledGolden = "testdata/compiled.txt"
	yamlGolden     = "testdata/yaml.txt"
	plainGolden    = "testdata/plain.txt"
	benchCompiled  = "compiled"
	benchYAML      = "yaml"
)

type fixtureApp struct {
	cb      *codex.Codebase
	files   []codextest.File
	project symfony.Project
}

func load(tb testing.TB) fixtureApp {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	cb, files := p.Load(tb, token.Latest, []string{analysedDir})
	return fixtureApp{cb, files, symfony.Project{FS: p.FS, Autoload: p.Autoload, Sources: p.Sources}}
}

func compiled(tb testing.TB, p symfony.Project) symfony.Project {
	tb.Helper()
	path, err := filepath.Abs(containerXML)
	if err != nil {
		tb.Fatal(err)
	}
	p.Container = path
	return p
}

func discover(tb testing.TB, p symfony.Project) *symfony.App {
	tb.Helper()
	app, err := symfony.Discover(p)
	if err != nil {
		tb.Fatal(err)
	}
	return app
}

func configured(cb *codex.Codebase, app *symfony.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = symfony.Extensions(cb, app)
	return cfg
}

func TestExtensions(t *testing.T) {
	fx := load(t)
	cases := []struct {
		golden string
		cfg    analyzer.Config
	}{
		{compiledGolden, configured(fx.cb, discover(t, compiled(t, fx.project)))},
		{yamlGolden, configured(fx.cb, discover(t, fx.project))},
		{plainGolden, analyzer.Configure(analyzer.DefaultLevel)},
	}
	for _, c := range cases {
		t.Run(c.golden, func(t *testing.T) {
			golden.Check(t, c.golden, codextest.Report(analyzer.New(fx.cb, c.cfg), fx.files, codextest.Base))
		})
	}
}

func BenchmarkAnalyze(b *testing.B) {
	fx := load(b)
	codextest.BenchmarkAnalyze(b, fx.cb, fx.files, analyzer.Configure(analyzer.DefaultLevel), configured(fx.cb, discover(b, compiled(b, fx.project))))
}

func BenchmarkDiscover(b *testing.B) {
	fx := load(b)
	projects := []struct {
		name    string
		project symfony.Project
	}{
		{benchCompiled, compiled(b, fx.project)},
		{benchYAML, fx.project},
	}
	for _, p := range projects {
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := symfony.Discover(p.project); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
