package symfony_test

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
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/plugins/symfony"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag     = "update"
	updateUsage    = "rewrite the golden files from the current output"
	fixture        = "testdata/app"
	containerXML   = "testdata/container.xml"
	analysedDir    = "src"
	compiledGolden = "testdata/compiled.txt"
	yamlGolden     = "testdata/yaml.txt"
	plainGolden    = "testdata/plain.txt"
	newline        = "\n"
	lineType       = "%s:%d %s => %s"
	lineIssue      = "%s:%d:%d %s %s"
	errMismatch    = "output differs from %s:\n got:\n%s\nwant:\n%s"
	benchPlain     = "plain"
	benchExtended  = "extensions"
	benchCompiled  = "compiled"
	benchYAML      = "yaml"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func noEnv(string) (string, bool) { return token.TextNone, false }

type fixtureApp struct {
	cb      *codex.Codebase
	files   []codextest.File
	project symfony.Project
}

func load(tb testing.TB) fixtureApp {
	tb.Helper()
	root, err := filepath.Abs(fixture)
	if err != nil {
		tb.Fatal(err)
	}
	cb, files := codextest.LoadComposer(tb, root, []string{analysedDir}, token.Latest)
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		tb.Fatal(err)
	}
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	return fixtureApp{cb, files, symfony.Project{FS: fsys, Autoload: autoload, Sources: sources}}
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

func input(f codextest.File) analyzer.Input {
	return analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}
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
			golden(t, c.golden, report(analyzer.New(fx.cb, c.cfg), fx.files))
		})
	}
}

func report(a *analyzer.Analyzer, files []codextest.File) string {
	var lines []string
	for _, f := range files {
		name := filepath.Base(f.Path)
		result := a.Inspect(input(f), types.NewArena())
		positions := ast.NewLines(f.Src)
		ast.Walk(f.Tree.Program(), func(n ast.Node) bool {
			if n.Kind() == ast.KindAssign {
				line, _ := positions.Position(n.Span().Start)
				lines = append(lines, fmt.Sprintf(lineType, name, line+1, n.Span().Text(f.Src), result.TypeOf(n.ID())))
			}
			return true
		})
		for _, issue := range result.Issues() {
			line, col := positions.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(lineIssue, name, line+1, col+1, issue.Code, issue.Message()))
		}
	}
	return strings.Join(lines, newline)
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
	fx := load(b)
	configs := []struct {
		name string
		cfg  analyzer.Config
	}{
		{benchPlain, analyzer.Configure(analyzer.DefaultLevel)},
		{benchExtended, configured(fx.cb, discover(b, compiled(b, fx.project)))},
	}
	for _, c := range configs {
		b.Run(c.name, func(b *testing.B) {
			a := analyzer.New(fx.cb, c.cfg)
			b.ReportAllocs()
			for b.Loop() {
				for _, f := range fx.files {
					a.File(input(f))
				}
			}
		})
	}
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
