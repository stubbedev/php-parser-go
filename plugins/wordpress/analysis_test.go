package wordpress_test

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/plugins/wordpress"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag    = "update"
	updateUsage   = "rewrite the golden files from the current output"
	testdata      = "testdata"
	goldenSuffix  = ".txt"
	pluginFixture = "plugin"
	coreFixture   = "core"
	pluginsDir    = "wp-content/plugins"
	newline       = "\n"
	lineType      = "%s:%d %s => %s"
	lineIssue     = "%s:%d:%d %s %s"
	errMismatch   = "output differs from %s:\n got:\n%s\nwant:\n%s"
	errStubIssue  = "%s: %s at %v"
	lineGlobal    = "$%s => %s %t"
	globalsInput  = "globals.in"
	globalsGolden = "globals.txt"
	benchPlain    = "plain"
	benchExtended = "extensions"
)

var update = flag.Bool(updateFlag, false, updateUsage)

type fixture struct {
	name     string
	analysed string
}

var fixtures = []fixture{
	{pluginFixture, token.TextNone},
	{coreFixture, pluginsDir},
}

type file struct {
	path  string
	src   string
	tree  *ast.File
	names *names.Table
	scan  *codex.File
}

type loaded struct {
	cb    *codex.Codebase
	files []file
	site  *wordpress.Site
}

func sources(tb testing.TB, root string) []string {
	tb.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, token.TextSourceExtension) {
			out = append(out, path)
		}
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	slices.Sort(out)
	return out
}

func parse(tb testing.TB, index *project.Index, cb *codex.Codebase, path, src string) file {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		tb.Fatal(err)
	}
	resolved := names.Resolve(tree, src)
	index.Set(path, symbols.Build(tree, src, resolved))
	scan := codex.Scan(tree, src, resolved)
	cb.Set(path, scan)
	return file{path: path, src: src, tree: tree, names: resolved, scan: scan}
}

func closeTree(tb testing.TB, tree *ast.File) {
	tb.Helper()
	if err := tree.Close(); err != nil {
		tb.Error(err)
	}
}

func load(tb testing.TB, fx fixture) loaded {
	tb.Helper()
	root, err := filepath.Abs(filepath.Join(testdata, fx.name))
	if err != nil {
		tb.Fatal(err)
	}
	paths := sources(tb, root)
	fsys := hostfs.OS()
	site, err := wordpress.Discover(fsys, paths)
	if err != nil {
		tb.Fatal(err)
	}
	stubs, err := site.Stubs(wordpress.Core)
	if err != nil {
		tb.Fatal(err)
	}
	index := project.New(nil, token.Latest)
	cb := codex.New(index, token.Latest)
	for _, s := range stubs {
		closeTree(tb, parse(tb, index, cb, s.Path, s.Source).tree)
	}
	analysed := filepath.Join(root, fx.analysed)
	l := loaded{cb: cb, site: site}
	for _, p := range paths {
		if slices.Contains(site.Excludes(), p) {
			continue
		}
		src, err := hostfs.ReadString(fsys, p)
		if err != nil {
			tb.Fatal(err)
		}
		f := parse(tb, index, cb, p, src)
		if !strings.HasPrefix(p, analysed) {
			closeTree(tb, f.tree)
			continue
		}
		tb.Cleanup(func() { closeTree(tb, f.tree) })
		f.path, err = filepath.Rel(root, p)
		if err != nil {
			tb.Fatal(err)
		}
		l.files = append(l.files, f)
	}
	return l
}

func (f file) input() analyzer.Input {
	return analyzer.Input{Tree: f.tree, Src: f.src, Names: f.names, Scan: f.scan}
}

func configured(l loaded) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = wordpress.Extensions(l.cb, l.site)
	return cfg
}

func TestExtensions(t *testing.T) {
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			l := load(t, fx)
			a := analyzer.New(l.cb, configured(l))
			var lines []string
			for _, f := range l.files {
				result := a.Inspect(f.input(), types.NewArena())
				positions := ast.NewLines(f.src)
				ast.Walk(f.tree.Program(), func(n ast.Node) bool {
					if n.Kind() == ast.KindAssign {
						line, _ := positions.Position(n.Span().Start)
						lines = append(lines, fmt.Sprintf(lineType, filepath.ToSlash(f.path), line+1, n.Span().Text(f.src), result.TypeOf(n.ID())))
					}
					return true
				})
				for _, issue := range result.Issues() {
					line, col := positions.Position(issue.Span.Start)
					lines = append(lines, fmt.Sprintf(lineIssue, filepath.ToSlash(f.path), line+1, col+1, issue.Code, issue.Message()))
				}
			}
			golden(t, filepath.Join(testdata, fx.name+goldenSuffix), strings.Join(lines, newline))
		})
	}
}

func TestGlobals(t *testing.T) {
	in, err := os.ReadFile(filepath.Join(testdata, globalsInput))
	if err != nil {
		t.Fatal(err)
	}
	arena := types.NewArena()
	var lines []string
	for name := range strings.Lines(string(in)) {
		name = strings.TrimSpace(name)
		typ, ok := wordpress.Global(arena, name)
		lines = append(lines, fmt.Sprintf(lineGlobal, name, typ, ok))
	}
	golden(t, filepath.Join(testdata, globalsGolden), strings.Join(lines, newline))
}

func TestStubsScanCleanly(t *testing.T) {
	site, err := wordpress.Discover(hostfs.OS(), nil)
	if err != nil {
		t.Fatal(err)
	}
	stubs, err := site.Stubs(wordpress.Core | wordpress.WooCommerce | wordpress.WPCLI)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range stubs {
		err := parser.Inspect(s.Source, token.Latest, func(tree *ast.File) {
			for _, e := range tree.Errors {
				t.Errorf(errStubIssue, s.Path, e.Message, e.Span)
			}
			for issue := range codex.Scan(tree, s.Source, names.Resolve(tree, s.Source)).Issues() {
				t.Errorf(errStubIssue, s.Path, issue.Message(), issue.Span())
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}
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
	for _, fx := range fixtures {
		l := load(b, fx)
		for _, c := range []struct {
			name string
			cfg  analyzer.Config
		}{
			{benchPlain, analyzer.Configure(analyzer.DefaultLevel)},
			{benchExtended, configured(l)},
		} {
			b.Run(fx.name+token.TextPathSeparator+c.name, func(b *testing.B) {
				a := analyzer.New(l.cb, c.cfg)
				b.ReportAllocs()
				for b.Loop() {
					for _, f := range l.files {
						a.File(f.input())
					}
				}
			})
		}
	}
}

func BenchmarkDiscover(b *testing.B) {
	for _, fx := range fixtures {
		root, err := filepath.Abs(filepath.Join(testdata, fx.name))
		if err != nil {
			b.Fatal(err)
		}
		paths := sources(b, root)
		b.Run(fx.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := wordpress.Discover(hostfs.OS(), paths); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkStubs(b *testing.B) {
	site, err := wordpress.Discover(hostfs.OS(), nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := site.Stubs(wordpress.Core); err != nil {
			b.Fatal(err)
		}
	}
}
