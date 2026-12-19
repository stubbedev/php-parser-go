package drupal_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/plugins/drupal"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag    = "update"
	updateUsage   = "rewrite the golden files from the current output"
	fixture       = "testdata/site"
	analysisFile  = "testdata/analysis.txt"
	siteFile      = "testdata/site.txt"
	usageDir      = "web/modules/custom/mymod/src/Usage"
	hooksDir      = "web/core/modules/node/src/Hook"
	newline       = "\n"
	lineType      = "%s:%d %s => %s"
	lineIssue     = "%s:%d:%d %s %s"
	lineFiltered  = "%s:%d:%d filtered %s %s"
	lineRoot      = "root %s"
	lineExtension = "extension %s %s"
	lineFile      = "file %s"
	lineNamespace = "namespace %s %s"
	lineSource    = "source %s"
	errMismatch   = "output differs from %s:\n got:\n%s\nwant:\n%s"
	benchPlain    = "plain"
	benchExtended = "extensions"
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

func (f file) input() analyzer.Input {
	return analyzer.Input{Tree: f.tree, Src: f.src, Names: f.names, Scan: f.scan}
}

type loaded struct {
	root  string
	site  *drupal.Site
	cb    *codex.Codebase
	files []file
}

func fixtureRoot(tb testing.TB) string {
	tb.Helper()
	root, err := filepath.Abs(fixture)
	if err != nil {
		tb.Fatal(err)
	}
	return root
}

func discover(tb testing.TB, root string) (*composer.Autoload, *drupal.Site) {
	tb.Helper()
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		tb.Fatal(err)
	}
	site, err := drupal.Discover(fsys, autoload)
	if err != nil {
		tb.Fatal(err)
	}
	return autoload, site
}

func load(tb testing.TB) loaded {
	tb.Helper()
	root := fixtureRoot(tb)
	autoload, site := discover(tb, root)
	fsys := hostfs.OS()
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	extra, err := site.Sources(fsys)
	if err != nil {
		tb.Fatal(err)
	}
	sources = append(sources, extra...)
	slices.Sort(sources)
	sources = slices.Compact(sources)
	analysed := map[string]bool{}
	for _, p := range site.Files() {
		analysed[p] = true
	}
	for _, p := range sources {
		if strings.HasPrefix(p, filepath.Join(root, usageDir)) || strings.HasPrefix(p, filepath.Join(root, hooksDir)) {
			analysed[p] = true
		}
	}
	index := project.New(autoload, token.Latest)
	cb := codex.New(index, token.Latest)
	l := loaded{root: root, site: site, cb: cb}
	for _, path := range sources {
		data, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		src := string(data)
		tree, err := parser.Parse(src, token.Latest)
		if err != nil {
			tb.Fatal(err)
		}
		resolved := names.Resolve(tree, src)
		index.Set(path, symbols.Build(tree, src, resolved))
		scan := codex.Scan(tree, src, resolved)
		cb.Set(path, scan)
		if !analysed[path] {
			closeTree(tb, tree)
			continue
		}
		tb.Cleanup(func() { closeTree(tb, tree) })
		l.files = append(l.files, file{path: path, src: src, tree: tree, names: resolved, scan: scan})
	}
	return l
}

func closeTree(tb testing.TB, tree *ast.File) {
	tb.Helper()
	if err := tree.Close(); err != nil {
		tb.Error(err)
	}
}

func (l loaded) rel(tb testing.TB, path string) string {
	tb.Helper()
	rel, err := filepath.Rel(l.root, path)
	if err != nil {
		tb.Fatal(err)
	}
	return filepath.ToSlash(rel)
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
	a := analyzer.New(l.cb, configured(l.cb, l.site))
	var lines []string
	for _, f := range l.files {
		name := l.rel(t, f.path)
		result := a.Inspect(f.input(), types.NewArena())
		positions := ast.NewLines(f.src)
		ast.Walk(f.tree.Program(), func(n ast.Node) bool {
			if n.Kind() == ast.KindAssign {
				line, _ := positions.Position(n.Span().Start)
				lines = append(lines, fmt.Sprintf(lineType, name, line+1, n.Span().Text(f.src), result.TypeOf(n.ID())))
			}
			return true
		})
		kept := l.site.Filter(f.input(), result.Issues())
		for _, issue := range result.Issues() {
			format := lineIssue
			if !slices.Contains(kept, issue) {
				format = lineFiltered
			}
			line, col := positions.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(format, name, line+1, col+1, issue.Code, issue.Message()))
		}
	}
	golden(t, analysisFile, strings.Join(lines, newline))
}

func TestDiscover(t *testing.T) {
	l := loaded{root: fixtureRoot(t)}
	_, site := discover(t, l.root)
	lines := []string{fmt.Sprintf(lineRoot, l.rel(t, site.Root()))}
	for _, e := range site.Extensions() {
		lines = append(lines, fmt.Sprintf(lineExtension, e.Name, l.rel(t, e.Dir)))
	}
	for _, p := range site.Files() {
		lines = append(lines, fmt.Sprintf(lineFile, l.rel(t, p)))
	}
	for _, ns := range site.Namespaces() {
		lines = append(lines, fmt.Sprintf(lineNamespace, ns.Prefix, l.rel(t, ns.Dir)))
	}
	sources, err := site.Sources(hostfs.OS())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sources {
		lines = append(lines, fmt.Sprintf(lineSource, l.rel(t, p)))
	}
	golden(t, siteFile, strings.Join(lines, newline))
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
	l := load(b)
	configs := []struct {
		name string
		cfg  analyzer.Config
	}{
		{benchPlain, plain()},
		{benchExtended, configured(l.cb, l.site)},
	}
	for _, c := range configs {
		b.Run(c.name, func(b *testing.B) {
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

func BenchmarkDiscover(b *testing.B) {
	root := fixtureRoot(b)
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := drupal.Discover(fsys, autoload); err != nil {
			b.Fatal(err)
		}
	}
}
