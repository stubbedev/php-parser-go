package builtins_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

func BenchmarkTable(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := symbols.Parse(builtins.Source(token.Latest), builtins.Syntax); err != nil {
			b.Fatal(err)
		}
	}
}
