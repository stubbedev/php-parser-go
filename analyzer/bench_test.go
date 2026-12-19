package analyzer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	corpusBench = "corpus"
	corpusPaths = "../internal/difftest/testdata/paths.txt"
	msgNoCorpus = "the corpus is not installed (just corpus)"
)

type analysis func(a *analyzer.Analyzer, f codextest.File)

func analyzeFile(a *analyzer.Analyzer, f codextest.File) { a.File(input(f)) }

func inspectFile(a *analyzer.Analyzer, f codextest.File) { a.Inspect(input(f), types.NewArena()) }

func BenchmarkAnalyze(b *testing.B) { benchProjects(b, analyzeFile) }

func BenchmarkInspect(b *testing.B) { benchProjects(b, inspectFile) }

func benchProjects(b *testing.B, run analysis) {
	entries, err := os.ReadDir(testdata)
	if err != nil {
		b.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b.Run(e.Name(), func(b *testing.B) {
			cb, files := codextest.Load(b, filepath.Join(testdata, e.Name()))
			benchAnalyze(b, cb, files, run)
		})
	}
	b.Run(corpusBench, func(b *testing.B) {
		if _, err := os.Stat(phpref.VendorDir()); err != nil {
			b.Skip(msgNoCorpus)
		}
		paths, err := os.ReadFile(corpusPaths)
		if err != nil {
			b.Fatal(err)
		}
		cb, files := codextest.LoadComposer(b, phpref.CorpusDir(), strings.Fields(string(paths)), token.PHP84)
		benchAnalyze(b, cb, files, run)
	})
}

func benchAnalyze(b *testing.B, cb *codex.Codebase, files []codextest.File, run analysis) {
	a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
	size := 0
	for _, f := range files {
		size += len(f.Src)
		run(a, f)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		for _, f := range files {
			run(a, f)
		}
	}
}
