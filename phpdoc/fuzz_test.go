package phpdoc_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/phpdoc"
)

const (
	fuzzSeedCases    = "fuzz_seeds.txt"
	errTagPastSource = "tag %v outside %d bytes"
)

func FuzzParse(f *testing.F) {
	for _, seed := range casefile.Strings(f, fuzzSeedCases) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		var d phpdoc.Doc
		d.Parse(src, ast.Span{End: uint32(len(src))})
		for _, tag := range d.Tags {
			if tag.Span.End > uint32(len(src)) || tag.Description.End > uint32(len(src)) {
				t.Fatalf(errTagPastSource, tag.Span, len(src))
			}
			_ = tag.Type.String()
		}
		for name := range d.Names() {
			_ = name.Text()
		}
	})
}
