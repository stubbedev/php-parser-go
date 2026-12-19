package project_test

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	errAutoloadedFile = "%s: %s, the autoloader loads %s"
	errFewAutoloaded  = "only %d of %d classes are autoloaded"
	logCorpus         = "%d files, %d classes, %d autoloaded"
)

func indexCorpus(tb testing.TB) *project.Index {
	tb.Helper()
	fsys := hostfs.OS()
	a, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, phpref.CorpusDir())
	if err != nil {
		tb.Fatal(err)
	}
	files, err := project.Workspace{FS: fsys, Dir: phpref.CorpusDir(), Autoload: a}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	x := project.New(a, token.Latest)
	if err := x.Parse(fsys, files); err != nil {
		tb.Fatal(err)
	}
	return x
}

func TestCorpusClassesResolveToTheAutoloadedFile(t *testing.T) {
	phpref.Corpus(t)
	x := indexCorpus(t)
	autoloaded, checked := 0, 0
	for _, path := range phpref.Corpus(t) {
		table, ok := x.Table(path)
		if !ok {
			continue
		}
		for c := range table.Classes() {
			checked++
			file, ok := x.AutoloadFile(c.Name())
			if !ok {
				continue
			}
			autoloaded++
			if slices.ContainsFunc(x.Classes(c.Name()), func(d project.Decl[symbols.ClassSymbol]) bool { return d.Path == builtins.Path }) {
				file = builtins.Path
			}
			if got, ok := x.Class(c.Name()); !ok || got.Path != file {
				t.Errorf(errAutoloadedFile, c.Name(), got.Path, file)
			}
		}
	}
	if autoloaded < checked/2 {
		t.Errorf(errFewAutoloaded, autoloaded, checked)
	}
	t.Logf(logCorpus, x.Len(), checked, autoloaded)
}

func BenchmarkLookupCorpus(b *testing.B) {
	phpref.SkipWithoutCorpus(b)
	x := indexCorpus(b)
	var classes, functions, constants []string
	for _, path := range phpref.Corpus(b) {
		table, ok := x.Table(path)
		if !ok {
			continue
		}
		for c := range table.Classes() {
			classes = append(classes, c.Name())
		}
		for f := range table.Functions() {
			functions = append(functions, f.Name())
		}
		for c := range table.Constants() {
			constants = append(constants, c.Name())
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, name := range classes {
			x.Class(name)
		}
		for _, name := range functions {
			x.Function(name)
		}
		for _, name := range constants {
			x.Constant(name)
		}
	}
}

func BenchmarkIndexCorpus(b *testing.B) {
	phpref.SkipWithoutCorpus(b)
	for b.Loop() {
		indexCorpus(b)
	}
}
