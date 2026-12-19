package magento_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/plugins/magento"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag      = "update"
	updateUsage     = "rewrite the golden files from the current output"
	fixture         = "testdata/app"
	analysedDir     = "app/code/Vendor/Shop/Service"
	typesGolden     = "testdata/app.txt"
	generatedGolden = "testdata/generated.txt"
	newline         = "\n"
	lineType        = "%s:%d %s => %s"
	lineIssue       = "%s:%d:%d %s %s"
	lineSource      = "// %s\n%s"
	errMismatch     = "output differs from %s:\n got:\n%s\nwant:\n%s"
	benchPlain      = "plain"
	benchExtended   = "extensions"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func noEnv(string) (string, bool) { return token.TextNone, false }

type file struct {
	path  string
	src   string
	tree  *ast.File
	names *names.Table
	scan  *codex.File
}

type workspace struct {
	root      string
	autoload  *composer.Autoload
	sources   []string
	index     *project.Index
	cb        *codex.Codebase
	analysed  []file
	app       *magento.App
	generated []magento.Source
}

func load(tb testing.TB) *workspace {
	tb.Helper()
	root, err := filepath.Abs(fixture)
	if err != nil {
		tb.Fatal(err)
	}
	w := &workspace{root: root}
	fsys := hostfs.OS()
	if w.autoload, err = composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root); err != nil {
		tb.Fatal(err)
	}
	if w.sources, err = (project.Workspace{FS: fsys, Dir: root, Autoload: w.autoload}).Sources(); err != nil {
		tb.Fatal(err)
	}
	w.index = project.New(w.autoload, token.Latest)
	w.cb = codex.New(w.index, token.Latest)
	analysed := filepath.Join(root, filepath.FromSlash(analysedDir))
	for _, path := range w.sources {
		data, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		f := w.add(tb, path, string(data))
		if _, ok := hostfs.Within(analysed, path); ok {
			w.analysed = append(w.analysed, f)
		}
	}
	if w.app, err = magento.Discover(fsys, w.autoload); err != nil {
		tb.Fatal(err)
	}
	w.generated = w.app.Generate(w.index, w.app.Referenced(w.index, w.sources))
	for _, s := range w.generated {
		w.add(tb, s.Path, s.Src)
	}
	return w
}

func (w *workspace) add(tb testing.TB, path, src string) file {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		if err := tree.Close(); err != nil {
			tb.Error(err)
		}
	})
	resolved := names.Resolve(tree, src)
	w.index.Set(path, symbols.Build(tree, src, resolved))
	scan := codex.Scan(tree, src, resolved)
	w.cb.Set(path, scan)
	return file{path: path, src: src, tree: tree, names: resolved, scan: scan}
}

func input(f file) analyzer.Input {
	return analyzer.Input{Tree: f.tree, Src: f.src, Names: f.names, Scan: f.scan}
}

func configured(w *workspace) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = magento.Extensions(w.cb, w.app)
	return cfg
}

func TestExtensions(t *testing.T) {
	w := load(t)
	a := analyzer.New(w.cb, configured(w))
	var lines []string
	for _, f := range w.analysed {
		name := filepath.Base(f.path)
		result := a.Inspect(input(f), types.NewArena())
		positions := ast.NewLines(f.src)
		ast.Walk(f.tree.Program(), func(n ast.Node) bool {
			if n.Kind() == ast.KindAssign {
				line, _ := positions.Position(n.Span().Start)
				lines = append(lines, fmt.Sprintf(lineType, name, line+1, n.Span().Text(f.src), result.TypeOf(n.ID())))
			}
			return true
		})
		for _, issue := range result.Issues() {
			line, col := positions.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(lineIssue, name, line+1, col+1, issue.Code, issue.Message()))
		}
	}
	golden(t, typesGolden, strings.Join(lines, newline))
}

func TestGenerate(t *testing.T) {
	w := load(t)
	var out strings.Builder
	for _, s := range w.generated {
		rel, err := filepath.Rel(w.root, s.Path)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineSource, filepath.ToSlash(rel), s.Src)
	}
	golden(t, generatedGolden, out.String())
}

func golden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf(errMismatch, path, got, want)
	}
}

func BenchmarkAnalyze(b *testing.B) {
	w := load(b)
	configs := []struct {
		name string
		cfg  analyzer.Config
	}{
		{benchPlain, analyzer.Configure(analyzer.DefaultLevel)},
		{benchExtended, configured(w)},
	}
	for _, c := range configs {
		b.Run(c.name, func(b *testing.B) {
			a := analyzer.New(w.cb, c.cfg)
			b.ReportAllocs()
			for b.Loop() {
				for _, f := range w.analysed {
					a.File(input(f))
				}
			}
		})
	}
}

func BenchmarkDiscover(b *testing.B) {
	w := load(b)
	fsys := hostfs.OS()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := magento.Discover(fsys, w.autoload); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerate(b *testing.B) {
	w := load(b)
	index := project.New(w.autoload, token.Latest)
	if err := index.Parse(hostfs.OS(), w.sources); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		w.app.Generate(index, w.app.Referenced(index, w.sources))
	}
}
