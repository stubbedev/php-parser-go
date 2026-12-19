package parser

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/edittest"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

func newDocument(tb testing.TB, src string, version token.Version, mode lexer.Mode) *Document {
	tb.Helper()
	d, err := NewDocument(src, version, mode)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		if err := d.Close(); err != nil {
			tb.Error(err)
		}
	})
	return d
}

func checkUpdate(t *testing.T, name string, d *Document, src string) {
	t.Helper()
	got, err := d.Update(src)
	checkMatchesParse(t, name, d, got, err)
}

func checkMatchesParse(t *testing.T, name string, d *Document, got *ast.File, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf(errNamed, name, err)
	}
	src := d.in.src
	want, err := run(d.in)
	if err != nil {
		t.Fatalf(errNamed, name, err)
	}
	defer want.Close()
	if a, b := encode(t, got, src), encode(t, want, src); !bytes.Equal(a, b) {
		t.Errorf(errUpdatedTree, name, src)
	}
}

func TestUpdateMatchesFreshParse(t *testing.T) {
	for _, c := range casefile.Fixed(t, documentUpdateCases, 3) {
		name, before, after := c[0], c[1], c[2]
		for _, mode := range []lexer.Mode{lexer.ModeFile, lexer.ModeCode} {
			d := newDocument(t, before, token.Latest, mode)
			checkUpdate(t, name, d, after)
			checkUpdate(t, name+andBack, d, before)
		}
	}
}

func TestReplaceMatchesFreshParse(t *testing.T) {
	edittest.Corpus(t, func(path string, versions []string) {
		d := newDocument(t, versions[0], token.PHP74, lexer.ModeFile)
		for i, after := range versions[1:] {
			e := lexer.Diff(versions[i], after)
			start, tail := max(e.Start-replaceMargin, 0), min(len(after)-e.NewEnd, replaceMargin)
			got, err := d.Replace(start, e.OldEnd+tail, after[start:e.NewEnd+tail])
			checkMatchesParse(t, path, d, got, err)
		}
	})
}

func TestReplaceRefusesRangesOutside(t *testing.T) {
	d := newDocument(t, replaceSource, token.Latest, lexer.ModeFile)
	for _, r := range [][2]int{{-1, 0}, {3, 2}, {0, len(replaceSource) + 1}} {
		if _, err := d.Replace(r[0], r[1], token.TextNone); err == nil {
			t.Errorf(errReplaceAccepted, r)
		}
	}
}

func TestUpdateMatchesFreshParseOnEditedCorpus(t *testing.T) {
	edittest.Corpus(t, func(path string, versions []string) {
		d := newDocument(t, versions[0], token.PHP74, lexer.ModeFile)
		for _, src := range versions[1:] {
			checkUpdate(t, path, d, src)
		}
	})
}

func FuzzUpdate(f *testing.F) {
	for _, src := range programs(f) {
		f.Add(src, uint16(len(src)/2), uint8(1), fuzzInsert, uint16(len(src)/3), uint8(0), semicolon)
	}
	f.Fuzz(func(t *testing.T, src string, at uint16, cut uint8, insert string, at2 uint16, cut2 uint8, insert2 string) {
		d := newDocument(t, src, token.Latest, lexer.ModeFile)
		once := edittest.Clamped(src, at, cut, insert).Apply(src)
		checkUpdate(t, firstEdit, d, once)
		checkUpdate(t, secondEdit, d, edittest.Clamped(once, at2, cut2, insert2).Apply(once))
	})
}

const (
	documentUpdateCases = "document_updates.txt"
	andBack             = " and back"
	replaceMargin       = 5
	replaceSource       = "<?php $a;"
	fuzzInsert          = "x"
	firstEdit           = "first edit"
	secondEdit          = "second edit"
	benchMidway         = "midway"
	benchMethod         = "method"
	benchParse          = "/parse"
	benchUpdate         = "/update"
	errNamed            = "%s: %v"
	errUpdatedTree      = "%s: the updated tree differs from a fresh parse of\n%s"
	errReplaceAccepted  = "replacing %v: got no error"
	classFileSize       = 20000
	classMarker         = "\nclass "
	bodyReturn          = "        return "
	bodyIndent          = 8
	bodyInsert          = "$x = 1; "
)

type editedSource struct {
	d   *Document
	src [2]string
}

func editedCorpus(b *testing.B, edit func(src string) (string, bool)) []editedSource {
	b.Helper()
	sources := phpref.ReadAll(b, phpref.Corpus(b))
	edited := make([]editedSource, 0, len(sources))
	for _, path := range slices.Sorted(maps.Keys(sources)) {
		src := sources[path]
		if after, ok := edit(src); ok {
			edited = append(edited, editedSource{d: newDocument(b, src, token.Latest, lexer.ModeFile), src: [2]string{after, src}})
		}
	}
	return edited
}

func insertMidway(src string) (string, bool) {
	at := len(src) / 2
	return src[:at] + space + src[at:], true
}

func insertInMethod(src string) (string, bool) {
	if len(src) < classFileSize || !strings.Contains(src, classMarker) {
		return token.TextNone, false
	}
	at := strings.Index(src[len(src)/2:], bodyReturn)
	if at < 0 {
		return token.TextNone, false
	}
	at += len(src)/2 + bodyIndent
	return src[:at] + bodyInsert + src[at:], true
}

func BenchmarkUpdate(b *testing.B) {
	for _, c := range []struct {
		name string
		edit func(string) (string, bool)
	}{{benchMidway, insertMidway}, {benchMethod, insertInMethod}} {
		edited := editedCorpus(b, c.edit)
		b.Run(c.name+benchParse, func(b *testing.B) {
			b.ReportAllocs()
			for i := range b.N {
				for _, e := range edited {
					tree, err := Parse(e.src[i%2], token.Latest)
					treetest.Close(b, tree, err)
				}
			}
		})
		b.Run(c.name+benchUpdate, func(b *testing.B) {
			b.ReportAllocs()
			for i := range b.N {
				for _, e := range edited {
					if _, err := e.d.Update(e.src[i%2]); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
