package names_test

import (
	"maps"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/edittest"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

func checkUpdate(t *testing.T, name string, d *parser.Document, prev *names.Table, src string) *names.Table {
	t.Helper()
	tree, err := d.Update(src)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	got := names.Update(prev, tree, src, d.Reused())
	want := names.Resolve(tree, src)
	if g, w := maps.Collect(got.All()), maps.Collect(want.All()); !maps.Equal(g, w) {
		t.Errorf("%s: updated names differ from resolving\n%s", name, src)
	}
	return got
}

func newDocument(t *testing.T, src string, version token.Version) *parser.Document {
	t.Helper()
	d, err := parser.NewDocument(src, version, lexer.ModeFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}

func TestUpdateMatchesResolve(t *testing.T) {
	cases := []struct{ name, before, after string }{
		{"edit a body", "<?php\nnamespace A;\nuse B\\C;\nfunction f() { return new C; }\nfunction g() { return D; }\n", "<?php\nnamespace A;\nuse B\\C;\nfunction f() { return new C; }\nfunction g() { return E; }\n"},
		{"change an import", "<?php\nnamespace A;\nuse B\\C;\nfunction f() { return new C; }\nfunction g() {}\n", "<?php\nnamespace A;\nuse B\\D as C;\nfunction f() { return new C; }\nfunction g() {}\n"},
		{"move an import", "<?php\nfunction f() { return new C; }\nuse B\\C;\nfunction g() { return new C; }\n", "<?php\nuse B\\C;\nfunction f() { return new C; }\nfunction g() { return new C; }\n"},
		{"rename the namespace", "<?php\nnamespace A;\nfunction f() { return g(); }\n", "<?php\nnamespace AB;\nfunction f() { return g(); }\n"},
	}
	for _, c := range cases {
		d := newDocument(t, c.before, token.Latest)
		prev := names.Resolve(d.File(), c.before)
		prev = checkUpdate(t, c.name, d, prev, c.after)
		checkUpdate(t, c.name+" and back", d, prev, c.before)
	}
}

func TestUpdateMatchesResolveOnEditedCorpus(t *testing.T) {
	edittest.Corpus(t, func(path string, versions []string) {
		d := newDocument(t, versions[0], token.PHP74)
		table := names.Resolve(d.File(), versions[0])
		for _, src := range versions[1:] {
			table = checkUpdate(t, path, d, table, src)
		}
	})
}
