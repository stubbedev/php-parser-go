package doctrine_test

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
	"github.com/stubbedev/php-parser-go/plugins/doctrine"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag    = "update"
	updateUsage   = "rewrite the golden files from the current output"
	fixture       = "testdata/app"
	repoDir       = "src/Repository"
	serviceDir    = "src/Service"
	xmlMappings   = "config/doctrine/*.xml"
	goldenFile    = "testdata/app.txt"
	newline       = "\n"
	lineType      = "%s:%d %s => %s"
	lineIssue     = "%s:%d:%d %s %s"
	errMismatch   = "output differs from %s:\n got:\n%s\nwant:\n%s"
	benchPlain    = "plain"
	benchExtended = "extensions"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func noEnv(string) (string, bool) { return token.TextNone, false }

func sources(tb testing.TB) (string, []string) {
	tb.Helper()
	root, err := filepath.Abs(fixture)
	if err != nil {
		tb.Fatal(err)
	}
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		tb.Fatal(err)
	}
	paths, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	mappings, err := filepath.Glob(filepath.Join(root, xmlMappings))
	if err != nil {
		tb.Fatal(err)
	}
	return root, append(paths, mappings...)
}

func discover(tb testing.TB) (*codex.Codebase, []codextest.File, *doctrine.Mapping) {
	tb.Helper()
	root, paths := sources(tb)
	cb, files := codextest.LoadComposer(tb, root, []string{repoDir, serviceDir}, token.Latest)
	mapping, err := doctrine.Discover(hostfs.OS(), paths)
	if err != nil {
		tb.Fatal(err)
	}
	return cb, files, mapping
}

func input(f codextest.File) analyzer.Input {
	return analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}
}

func configured(cb *codex.Codebase, mapping *doctrine.Mapping) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = doctrine.Extensions(cb, mapping)
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files, mapping := discover(t)
	a := analyzer.New(cb, configured(cb, mapping))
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
	golden(t, strings.Join(lines, newline))
}

func golden(t *testing.T, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(goldenFile, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf(errMismatch, goldenFile, got, want)
	}
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files, mapping := discover(b)
	configs := []struct {
		name string
		cfg  analyzer.Config
	}{
		{benchPlain, analyzer.Configure(analyzer.DefaultLevel)},
		{benchExtended, configured(cb, mapping)},
	}
	for _, c := range configs {
		b.Run(c.name, func(b *testing.B) {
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

func BenchmarkDiscover(b *testing.B) {
	_, paths := sources(b)
	fsys := hostfs.OS()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := doctrine.Discover(fsys, paths); err != nil {
			b.Fatal(err)
		}
	}
}
