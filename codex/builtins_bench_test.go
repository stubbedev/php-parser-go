package codex

import (
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const fileBytesMetric = "file-B"

func BenchmarkBuiltins(b *testing.B) {
	b.ReportAllocs()
	var f *File
	for b.Loop() {
		f = scanBuiltins(token.Latest)
	}
	b.ReportMetric(float64(len(f.body)), fileBytesMetric)
}
