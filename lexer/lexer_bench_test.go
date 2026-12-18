package lexer_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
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
	b.Run("lexer", func(b *testing.B) {
		b.SetBytes(int64(size))
		b.ReportAllocs()
		for b.Loop() {
			for _, src := range sources {
				lexer.Lex(src, token.Latest)
			}
		}
	})
	b.Run("syntax", func(b *testing.B) {
		b.SetBytes(int64(size))
		b.ReportAllocs()
		var buf []lexer.Token
		for b.Loop() {
			for _, src := range sources {
				buf = lexer.AppendSyntax(buf[:0], src, token.Latest)
			}
		}
	})
}

func BenchmarkLexFile(b *testing.B) {
	for _, bc := range []struct{ name, path string }{
		{"eloquent-builder", "laravel/framework/src/Illuminate/Database/Eloquent/Builder.php"},
		{"unicode-string", "symfony/string/AbstractUnicodeString.php"},
		{"php-parser-tables", "nikic/php-parser/lib/PhpParser/Parser/Php8.php"},
	} {
		b.Run(bc.name, func(b *testing.B) {
			phpref.SkipWithoutCorpus(b)
			path := filepath.Join(phpref.VendorDir(), bc.path)
			src := phpref.ReadAll(b, []string{path})[path]
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				lexer.Lex(src, token.Latest)
			}
		})
	}
}

func BenchmarkLexSynthetic(b *testing.B) {
	for _, bc := range []struct{ name, src string }{
		{"echo", "<?php echo 1;"},
		{"dense-then-html", "<?php " + strings.Repeat(";", 400000) + "?>" + strings.Repeat("<p>html</p>\n", 133000)},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.SetBytes(int64(len(bc.src)))
			b.ReportAllocs()
			for b.Loop() {
				lexer.Lex(bc.src, token.Latest)
			}
		})
	}
}
