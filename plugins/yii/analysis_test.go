package yii_test

import (
	"errors"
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
	"github.com/stubbedev/php-parser-go/plugins/yii"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag    = "update"
	updateUsage   = "rewrite the golden files from the current output"
	goldenSuffix  = ".txt"
	testdataDir   = "testdata"
	newline       = "\n"
	lineType      = "%s:%d %s => %s"
	lineIssue     = "%s:%d:%d %s %s"
	errMismatch   = "output differs from %s:\n got:\n%s\nwant:\n%s"
	benchPlain    = "plain"
	benchExtended = "extensions"
	yii2App       = "yii2"
	yii2Analysed  = "controllers"
	yii3App       = "yii3"
	yii3Analysed  = "src/Web"
	plainApp      = "plain"
	errNotYii     = "discovering an app without Yii: %v"
)

var update = flag.Bool(updateFlag, false, updateUsage)

var fixtures = [...]struct{ name, analysed string }{
	{yii2App, yii2Analysed},
	{yii3App, yii3Analysed},
}

func noEnv(string) (string, bool) { return token.TextNone, false }

func load(tb testing.TB, name string) (*composer.Autoload, []string) {
	tb.Helper()
	root, err := filepath.Abs(filepath.Join(testdataDir, name))
	if err != nil {
		tb.Fatal(err)
	}
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		tb.Fatal(err)
	}
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	return autoload, sources
}

func discover(tb testing.TB, name, analysed string) (*codex.Codebase, []codextest.File, *yii.App) {
	tb.Helper()
	autoload, sources := load(tb, name)
	cb, files := codextest.LoadComposer(tb, autoload.Dir(), []string{analysed}, token.Latest)
	app, err := yii.Discover(hostfs.OS(), autoload, sources)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, app
}

func input(f codextest.File) analyzer.Input {
	return analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}
}

func configured(cb *codex.Codebase, app *yii.App) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = yii.Extensions(cb, app)
	return cfg
}

func TestExtensions(t *testing.T) {
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			cb, files, app := discover(t, fixture.name, fixture.analysed)
			a := analyzer.New(cb, configured(cb, app))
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
			golden(t, filepath.Join(testdataDir, fixture.name+goldenSuffix), strings.Join(lines, newline))
		})
	}
}

func TestNotYii(t *testing.T) {
	autoload, sources := load(t, plainApp)
	if _, err := yii.Discover(hostfs.OS(), autoload, sources); !errors.Is(err, yii.ErrNotYii) {
		t.Fatalf(errNotYii, err)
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
	for _, fixture := range fixtures {
		cb, files, app := discover(b, fixture.name, fixture.analysed)
		configs := []struct {
			name string
			cfg  analyzer.Config
		}{
			{benchPlain, analyzer.Configure(analyzer.DefaultLevel)},
			{benchExtended, configured(cb, app)},
		}
		for _, c := range configs {
			b.Run(fixture.name+c.name, func(b *testing.B) {
				a := analyzer.New(cb, c.cfg)
				b.ReportAllocs()
				for b.Loop() {
					for _, f := range files {
						a.File(input(f))
					}
				}
			})
		}
	}
}

func BenchmarkDiscover(b *testing.B) {
	for _, fixture := range fixtures {
		autoload, sources := load(b, fixture.name)
		b.Run(fixture.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := yii.Discover(hostfs.OS(), autoload, sources); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
