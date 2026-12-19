package codex_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

func BenchmarkScanBuiltins(b *testing.B) {
	src := builtins.Source(token.Latest)
	tree, err := parser.Parse(src, token.Latest)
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
	tree, err := parser.Parse(src, token.Latest)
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
