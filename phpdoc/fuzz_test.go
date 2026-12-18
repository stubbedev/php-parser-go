package phpdoc_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/phpdoc"
)

func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"/** @param array{a: int, ...<string>} $x */",
		"/** @return ($x is int ? A : B) */",
		"/** @method static Foo bar(int $a = [1, 2]) */",
		"/**\n * Summary.\n *\n * @template T of object = Foo\n */",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		var d phpdoc.Doc
		d.Parse(src, ast.Span{End: uint32(len(src))})
		for _, tag := range d.Tags {
			if tag.Span.End > uint32(len(src)) || tag.Description.End > uint32(len(src)) {
				t.Fatalf("tag %v outside %d bytes", tag.Span, len(src))
			}
			_ = tag.Type.String()
		}
		for name := range d.Names() {
			_ = name.Text()
		}
	})
}
