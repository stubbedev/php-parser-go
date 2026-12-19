package codex_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

func BenchmarkScanBuiltins(b *testing.B) {
	src := builtins.Source(token.Latest)
	tree, err := parser.Parse(src, builtins.Syntax)
	if err != nil {
		b.Fatal(err)
	}
	defer tree.Close()
	resolved := names.Resolve(tree, src)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		codex.Scan(tree, src, resolved)
	}
}

func BenchmarkSymbolsBuiltins(b *testing.B) {
	src := builtins.Source(token.Latest)
	tree, err := parser.Parse(src, builtins.Syntax)
	if err != nil {
		b.Fatal(err)
	}
	defer tree.Close()
	resolved := names.Resolve(tree, src)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		symbols.Build(tree, src, resolved)
	}
}

const retainedMetric = "retained-B"

func populateAll(b *testing.B, index *project.Index, files []codextest.File, paths, classes []string) *codex.Codebase {
	b.Helper()
	cb := codex.New(index, token.Latest)
	for i, f := range files {
		cb.Set(paths[i], f.Scan)
	}
	for _, name := range classes {
		if _, ok := cb.Class(name); !ok {
			b.Fatalf(errNoClass, name)
		}
	}
	return cb
}

var kept any

func retained(use func() any) uint64 {
	var before, after runtime.MemStats
	kept = nil
	runtime.GC()
	runtime.ReadMemStats(&before)
	kept = use()
	runtime.GC()
	runtime.ReadMemStats(&after)
	return after.HeapAlloc - before.HeapAlloc
}

func BenchmarkPopulate(b *testing.B) {
	_, files := codextest.Load(b, projectDir)
	index := project.New(nil, token.Latest)
	paths := make([]string, len(files))
	classes := builtinClasses()
	for i, f := range files {
		abs, err := filepath.Abs(f.Path)
		if err != nil {
			b.Fatal(err)
		}
		paths[i] = abs
		index.Set(abs, symbols.Build(f.Tree, f.Src, f.Names))
		for c := range f.Scan.Classes() {
			classes = append(classes, c.Name())
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		populateAll(b, index, files, paths, classes)
	}
	b.ReportMetric(float64(retained(func() any { return populateAll(b, index, files, paths, classes) })), retainedMetric)
}

func BenchmarkLookupType(b *testing.B) {
	cb, files := codextest.Load(b, projectDir)
	classes := builtinClasses()
	for _, f := range files {
		for c := range f.Scan.Classes() {
			classes = append(classes, c.Name())
		}
	}
	var lookups []codex.Lookup
	for _, name := range classes {
		k, ok := cb.Class(name)
		if !ok {
			b.Fatalf(errNoClass, name)
		}
		for l := range k.Members() {
			lookups = append(lookups, l)
		}
	}
	a := types.NewArena()
	b.ReportAllocs()
	for b.Loop() {
		for _, l := range lookups {
			l.Type(a)
		}
		a.Reset()
	}
}
