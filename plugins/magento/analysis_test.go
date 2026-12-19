package magento_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/magento"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture         = "testdata/app"
	analysedDir     = "app/code/Vendor/Shop/Service"
	typesGolden     = "testdata/app.txt"
	generatedGolden = "testdata/generated.txt"
	lineSource      = "// %s\n%s"
)

type workspace struct {
	project   codextest.Project
	builder   *codextest.Builder
	analysed  []codextest.File
	app       *magento.App
	generated []magento.Source
}

func load(tb testing.TB) *workspace {
	tb.Helper()
	p := codextest.Composer(tb, fixture)
	w := &workspace{project: p, builder: codextest.NewBuilder(tb, p.Autoload, token.Latest)}
	analysed := filepath.Join(p.Root, filepath.FromSlash(analysedDir))
	w.analysed = w.builder.Read(p.Sources, func(path string) bool {
		_, ok := hostfs.Within(analysed, path)
		return ok
	})
	app, err := magento.Discover(p.FS, p.Autoload)
	if err != nil {
		tb.Fatal(err)
	}
	w.app = app
	w.generated = app.Generate(w.builder.Index, app.Referenced(w.builder.Index, p.Sources))
	for _, s := range w.generated {
		w.builder.Declare(s.Path, s.Src)
	}
	return w
}

func configured(w *workspace) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = magento.Extensions(w.builder.Codebase, w.app)
	return cfg
}

func TestExtensions(t *testing.T) {
	w := load(t)
	golden.Check(t, typesGolden, codextest.Report(analyzer.New(w.builder.Codebase, configured(w)), w.analysed, codextest.Base))
}

func TestGenerate(t *testing.T) {
	w := load(t)
	var out strings.Builder
	for _, s := range w.generated {
		rel, err := filepath.Rel(w.project.Root, s.Path)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineSource, filepath.ToSlash(rel), s.Src)
	}
	golden.Check(t, generatedGolden, out.String())
}

func BenchmarkAnalyze(b *testing.B) {
	w := load(b)
	codextest.BenchmarkAnalyze(b, w.builder.Codebase, w.analysed, analyzer.Configure(analyzer.DefaultLevel), configured(w))
}

func BenchmarkDiscover(b *testing.B) {
	p := codextest.Composer(b, fixture)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := magento.Discover(p.FS, p.Autoload); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerate(b *testing.B) {
	w := load(b)
	index := project.New(w.project.Autoload, token.Latest)
	if err := index.Parse(w.project.FS, w.project.Sources); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		w.app.Generate(index, w.app.Referenced(index, w.project.Sources))
	}
}
