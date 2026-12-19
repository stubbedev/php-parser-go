package prophecy_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/plugins/prophecy"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	fixture     = "testdata/project"
	analysedDir = "tests"
	goldenFile  = "testdata/project.txt"
)

func load(tb testing.TB) (*codex.Codebase, []codextest.File) {
	tb.Helper()
	return codextest.Composer(tb, fixture).Load(tb, token.Latest, []string{analysedDir})
}

func configured(cb *codex.Codebase) analyzer.Config {
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Extensions = prophecy.Extensions(cb)
	return cfg
}

func TestExtensions(t *testing.T) {
	cb, files := load(t)
	golden.Check(t, goldenFile, codextest.Report(analyzer.New(cb, configured(cb)), files, codextest.Base))
}

func BenchmarkAnalyze(b *testing.B) {
	cb, files := load(b)
	codextest.BenchmarkAnalyze(b, cb, files, analyzer.Configure(analyzer.DefaultLevel), configured(cb))
}
