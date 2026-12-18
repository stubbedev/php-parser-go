package phpdoc_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

func TestCorpusDocsReparseAsPrinted(t *testing.T) {
	var d phpdoc.Doc
	docs, tags, failed := 0, 0, 0
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for doc := range tree.Docs() {
			d.Parse(src, doc.Doc)
			docs++
			tags += len(d.Tags)
			failed += len(d.Errors)
			for _, e := range d.Errors {
				if testing.Verbose() {
					t.Logf("%s: %s in %q", path, e.Message, src[e.Start:min(e.End+20, doc.Doc.End)])
				}
			}
			for _, tag := range d.Tags {
				if tag.Span.Start < doc.Doc.Start || tag.Span.End > doc.Doc.End {
					t.Errorf("%s: tag %v outside %v", path, tag.Span, doc.Doc)
				}
				for _, typ := range []phpdoc.Type{tag.Type, tag.Bound, tag.Default, tag.From} {
					if typ.IsNil() || tag.Kind == phpdoc.TagMethod {
						continue
					}
					printed := typ.String()
					if again := returnType(t, printed).String(); again != printed {
						t.Errorf("%s: %q prints as %q, which prints as %q", path, typ.Text(), printed, again)
					}
				}
			}
		}
	}
	t.Logf("%d docs, %d tags, %d errors", docs, tags, failed)
}

func BenchmarkParse(b *testing.B) {
	type comment struct {
		src  string
		span ast.Span
	}
	var all []comment
	size := 0
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(b, tree, err)
		for doc := range tree.Docs() {
			all = append(all, comment{src, doc.Doc})
			size += int(doc.Doc.End - doc.Doc.Start)
		}
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	var d phpdoc.Doc
	for b.Loop() {
		for _, c := range all {
			d.Parse(c.src, c.span)
		}
	}
}
