package parser

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

func encode(tb testing.TB, tree *ast.File, src string) []byte {
	tb.Helper()
	var buf bytes.Buffer
	if err := tree.Encode(&buf, src); err != nil {
		tb.Fatal(err)
	}
	return buf.Bytes()
}

func checkRoundTrip(t *testing.T, name, src string, version token.Version, mode lexer.Mode) {
	t.Helper()
	tree, err := run(input{src, version, mode})
	tree = treetest.Keep(t, tree, err)
	encoded := encode(t, tree, src)
	decoded, err := ast.Decode(bytes.NewReader(encoded), src, version, mode)
	decoded = treetest.Keep(t, decoded, err)
	if again := encode(t, decoded, src); !bytes.Equal(encoded, again) {
		t.Errorf("%s: the decoded tree encodes differently", name)
	}
	if !reflect.DeepEqual(tree.Errors, decoded.Errors) || !reflect.DeepEqual(tree.Warnings, decoded.Warnings) {
		t.Errorf("%s: got diagnostics %v %v, want %v %v", name, decoded.Errors, decoded.Warnings, tree.Errors, tree.Warnings)
	}
	if decoded.Shebang != tree.Shebang || decoded.Version != version || decoded.Mode != mode {
		t.Errorf("%s: got shebang %v, PHP %s, mode %d", name, decoded.Shebang, decoded.Version, decoded.Mode)
	}
}

func TestEncodedTreesDecodeToTheSameTree(t *testing.T) {
	for _, src := range programs {
		for _, mode := range []lexer.Mode{lexer.ModeFile, lexer.ModeCode} {
			checkRoundTrip(t, src, src, token.Latest, mode)
		}
	}
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		checkRoundTrip(t, path, src, token.PHP74, lexer.ModeFile)
	}
}

func TestDecodeRefusesBytesWrittenForSomethingElse(t *testing.T) {
	const src = "#!/usr/bin/env php\n<?php function f( { echo 1 }"
	tree := mustParse(t, src, token.PHP84)
	encoded := encode(t, tree, src)
	flipped := func(at int) []byte {
		b := bytes.Clone(encoded)
		b[at] ^= 1
		return b
	}
	cases := []struct {
		name    string
		bytes   []byte
		src     string
		version token.Version
		mode    lexer.Mode
		want    error
	}{
		{"other source", encoded, src + " ", token.PHP84, lexer.ModeFile, ast.ErrStale},
		{"same length, other source", encoded, src[:len(src)-1] + "]", token.PHP84, lexer.ModeFile, ast.ErrStale},
		{"other version", encoded, src, token.PHP85, lexer.ModeFile, ast.ErrStale},
		{"other mode", encoded, src, token.PHP84, lexer.ModeCode, ast.ErrStale},
		{"empty", nil, src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{"truncated", encoded[:len(encoded)-1], src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{"flipped magic", flipped(0), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{"flipped header", flipped(60), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{"flipped diagnostics", flipped(100), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{"flipped tree", flipped(len(encoded) - 1), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
	}
	for _, c := range cases {
		decoded, err := ast.Decode(bytes.NewReader(c.bytes), c.src, c.version, c.mode)
		if !errors.Is(err, c.want) || decoded != nil {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}

func BenchmarkDecode(b *testing.B) {
	type cached struct {
		src     string
		encoded []byte
	}
	var all []cached
	size := 0
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		tree := mustParse(b, src, token.Latest)
		all = append(all, cached{src, encode(b, tree, src)})
		size += len(src)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		for _, c := range all {
			tree, err := ast.Decode(bytes.NewReader(c.encoded), c.src, token.Latest, lexer.ModeFile)
			treetest.Close(b, tree, err)
		}
	}
}

func TestInspectLendsTheTreeParseReturns(t *testing.T) {
	sources := []string{"#!/usr/bin/env php\n<?php\n/** Doc. */\nfunction f() { return 1; }", "<?php echo ;", "<?php $a = <<<X\n  x\n X;\n"}
	for _, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		sources = append(sources, src)
	}
	for _, src := range sources {
		tree, err := Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		want := encode(t, tree, src)
		var lent *ast.File
		err = Inspect(src, token.Latest, func(f *ast.File) {
			lent = f
			if got := encode(t, f, src); !bytes.Equal(got, want) {
				t.Errorf("%.40q: the lent tree encodes differently", src)
			}
			if !reflect.DeepEqual(f.Errors, tree.Errors) || !reflect.DeepEqual(f.Warnings, tree.Warnings) || f.Shebang != tree.Shebang {
				t.Errorf("%.40q: lent %v %v %v, want %v %v %v", src, f.Errors, f.Warnings, f.Shebang, tree.Errors, tree.Warnings, tree.Shebang)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		func() {
			defer func() {
				if r := recover(); r != ast.ClosedMessage {
					t.Errorf("%.40q: reading the tree after Inspect returned: %v", src, r)
				}
			}()
			lent.Program().Stmts()
		}()
	}
}
