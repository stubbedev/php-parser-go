package parser

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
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
		t.Fatalf("%s: %v", name, err)
	}
	src := d.in.src
	want, err := run(d.in)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer want.Close()
	if a, b := encode(t, got, src), encode(t, want, src); !bytes.Equal(a, b) {
		t.Errorf("%s: the updated tree differs from a fresh parse of\n%s", name, src)
	}
}

func TestUpdateMatchesFreshParse(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
	}{
		{"append a statement", "<?php\n$a = 1;\n$b = 2;\n", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n"},
		{"edit the middle", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n", "<?php\n$a = 1;\n$b = 22;\n$c = 3;\n"},
		{"open a block", "<?php\nif ($a) {\n$b = 2;\n}\n$c = 3;\n", "<?php\nif ($a) {\n$b = 2;\n\n$c = 3;\n"},
		{"edit a method", "<?php\nclass A {\npublic function f() { return 1; }\npublic function g() { return 2; }\n}\n", "<?php\nclass A {\npublic function f() { return 10; }\npublic function g() { return 2; }\n}\n"},
		{"retype a keyword", "<?php\nfoo::\nreturn 1;\n", "<?php\nfoo::\nreturn 2;\n"},
		{"doc comment", "<?php\n/** a */\nfunction f() {}\nfunction g() {}\n", "<?php\n/** ab */\nfunction f() {}\nfunction g() {}\n"},
		{"unterminated string", "<?php\n$a = 1;\n$b = 'x';\n$c = 3;\n", "<?php\n$a = 1;\n$b = 'x;\n$c = 3;\n"},
		{"to empty", "<?php\n$a = 1;\n", ""},
		{"destructure an array", "<?php\n[$a, [$b, $c]] + $d;\n", "<?php\n[$a, [$b, $c]] = $d;\n"},
		{"destructure a list", "<?php\nf($a, [$b]);\n", "<?php\nlist($a, [$b]) = $c;\n"},
		{"clone an argument", "<?php\ncloxe($a)->b;\n", "<?php\nclone($a)->b;\n"},
		{"edit one item", "<?php\nreturn ['a' => [1, 2], 'b' => f(3, 4), 'c' => 5];\n", "<?php\nreturn ['a' => [1, 2], 'b' => f(3, 4), 'c' => 6];\n"},
		{"after a shebang", "#!/usr/bin/env php\n<?php\n$a = 1;\n$b = 2;\n", "#!/usr/bin/env php\n<?php\n$a = 1;\n$b = 3;\n"},
		{"edit the shebang", "#!/usr/bin/env php\n<?php\n$a = 1;\n", "#!/usr/bin/php\n<?php\n$a = 1;\n"},
		{"from empty", "", "<?php\n$a = 1;\n"},
	}
	for _, c := range cases {
		for _, mode := range []lexer.Mode{lexer.ModeFile, lexer.ModeCode} {
			d := newDocument(t, c.before, token.Latest, mode)
			checkUpdate(t, c.name, d, c.after)
			checkUpdate(t, c.name+" and back", d, c.before)
		}
	}
}

const replaceMargin = 5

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
	const src = "<?php $a;"
	d := newDocument(t, src, token.Latest, lexer.ModeFile)
	for _, r := range [][2]int{{-1, 0}, {3, 2}, {0, len(src) + 1}} {
		if _, err := d.Replace(r[0], r[1], ""); err == nil {
			t.Errorf("replacing %v: got no error", r)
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
	for _, src := range programs {
		f.Add(src, uint16(len(src)/2), uint8(1), "x", uint16(len(src)/3), uint8(0), ";")
	}
	f.Fuzz(func(t *testing.T, src string, at uint16, cut uint8, insert string, at2 uint16, cut2 uint8, insert2 string) {
		d := newDocument(t, src, token.Latest, lexer.ModeFile)
		once := edittest.Clamped(src, at, cut, insert).Apply(src)
		checkUpdate(t, "first edit", d, once)
		checkUpdate(t, "second edit", d, edittest.Clamped(once, at2, cut2, insert2).Apply(once))
	})
}

const (
	classFileSize = 20000
	classMarker   = "\nclass "
	bodyReturn    = "        return "
	bodyIndent    = 8
	bodyInsert    = "$x = 1; "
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
	return src[:at] + " " + src[at:], true
}

func insertInMethod(src string) (string, bool) {
	if len(src) < classFileSize || !strings.Contains(src, classMarker) {
		return "", false
	}
	at := strings.Index(src[len(src)/2:], bodyReturn)
	if at < 0 {
		return "", false
	}
	at += len(src)/2 + bodyIndent
	return src[:at] + bodyInsert + src[at:], true
}

func BenchmarkUpdate(b *testing.B) {
	for _, c := range []struct {
		name string
		edit func(string) (string, bool)
	}{{"midway", insertMidway}, {"method", insertInMethod}} {
		edited := editedCorpus(b, c.edit)
		b.Run(c.name+"/parse", func(b *testing.B) {
			b.ReportAllocs()
			for i := range b.N {
				for _, e := range edited {
					tree, err := Parse(e.src[i%2], token.Latest)
					treetest.Close(b, tree, err)
				}
			}
		})
		b.Run(c.name+"/update", func(b *testing.B) {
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
