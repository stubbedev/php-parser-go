package phpdoc_test

import (
	"fmt"
	"strings"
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

var quotedLineBreaks = strings.NewReplacer(`\r\n`, `\n`, `\r`, `\n`)

func reading(d *phpdoc.Doc, src string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q %q\n", d.Prose(d.Summary), d.Prose(d.Description))
	for i := range d.Tags {
		fmt.Fprintf(&b, "%s %q\n", quotedLineBreaks.Replace(describe(d, src, &d.Tags[i])), d.Prose(d.Tags[i].Description))
	}
	for _, e := range d.Errors {
		fmt.Fprintf(&b, "%s\n", e.Message)
	}
	return b.String()
}

func TestCorpusDocsReadTheSameWithEveryLineBreak(t *testing.T) {
	var d phpdoc.Doc
	docs := 0
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for doc := range tree.Docs() {
			lf := strings.ReplaceAll(doc.Doc.Text(src), "\r\n", "\n")
			d.Parse(lf, ast.Span{End: uint32(len(lf))})
			want := reading(&d, lf)
			for _, brk := range []string{"\r\n", "\r"} {
				variant := strings.ReplaceAll(lf, "\n", brk)
				d.Parse(variant, ast.Span{End: uint32(len(variant))})
				if got := reading(&d, variant); got != want {
					t.Errorf("%s: with %q line breaks\n%s\nreads as\n%s", path, brk, got, want)
				}
			}
			docs++
		}
	}
	t.Logf("%d docs", docs)
}
