package lexer

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	benchFileCases     = "bench_files.txt"
	benchLexer         = "lexer"
	benchSyntax        = "syntax"
	benchEcho          = "echo"
	benchDenseThenHTML = "dense-then-html"
)

func benchCorpus(b *testing.B) []string {
	b.Helper()
	sources := phpref.ReadAll(b, phpref.Corpus(b))
	all := make([]string, 0, len(sources))
	for _, src := range sources {
		all = append(all, src)
	}
	return all
}

func BenchmarkLex(b *testing.B) {
	sources := benchCorpus(b)
	size := 0
	for _, src := range sources {
		size += len(src)
	}
	b.Run(benchLexer, func(b *testing.B) {
		b.SetBytes(int64(size))
		b.ReportAllocs()
		for b.Loop() {
			for _, src := range sources {
				Lex(src, token.Latest)
			}
		}
	})
	b.Run(benchSyntax, func(b *testing.B) {
		b.SetBytes(int64(size))
		b.ReportAllocs()
		var buf []Token
		for b.Loop() {
			for _, src := range sources {
				buf = AppendSyntax(buf[:0], src, token.Latest)
			}
		}
	})
}

func BenchmarkLexFile(b *testing.B) {
	for _, bc := range casefile.Fixed(b, benchFileCases, 2) {
		b.Run(bc[0], func(b *testing.B) {
			phpref.SkipWithoutCorpus(b)
			path := filepath.Join(phpref.VendorDir(), bc[1])
			src := phpref.ReadAll(b, []string{path})[path]
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				Lex(src, token.Latest)
			}
		})
	}
}

func BenchmarkLexSynthetic(b *testing.B) {
	for _, bc := range []struct{ name, src string }{
		{benchEcho, tinySource},
		{benchDenseThenHTML, denseThenHTML()},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.SetBytes(int64(len(bc.src)))
			b.ReportAllocs()
			for b.Loop() {
				Lex(bc.src, token.Latest)
			}
		})
	}
}
