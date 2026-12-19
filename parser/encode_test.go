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

const (
	decodeSource         = "#!/usr/bin/env php\n<?php function f( { echo 1 }"
	otherSourceSuffix    = space
	otherLastByte        = string(rune(token.CharRightBracket))
	headerByte           = 60
	diagnosticsByte      = 100
	decodeOtherSource    = "other source"
	decodeSameLength     = "same length, other source"
	decodeOtherVersion   = "other version"
	decodeOtherMode      = "other mode"
	decodeEmpty          = "empty"
	decodeTruncated      = "truncated"
	decodeFlippedMagic   = "flipped magic"
	decodeFlippedHeader  = "flipped header"
	decodeFlippedDiag    = "flipped diagnostics"
	decodeFlippedTree    = "flipped tree"
	inspectShebangSource = "#!/usr/bin/env php\n<?php\n/** Doc. */\nfunction f() { return 1; }"
	inspectErrorSource   = "<?php echo ;"
	inspectHeredocSource = "<?php $a = <<<X\n  x\n X;\n"

	errDecodedEncoding = "%s: the decoded tree encodes differently"
	errDecodedDiags    = "%s: got diagnostics %v %v, want %v %v"
	errDecodedHeader   = "%s: got shebang %v, PHP %s, mode %d"
	errDecodeRefusal   = "%s: got %v, want %v"
	errLentEncoding    = "%.40q: the lent tree encodes differently"
	errLentDiags       = "%.40q: lent %v %v %v, want %v %v %v"
	errReadAfterClose  = "%.40q: reading the tree after Inspect returned: %v"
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
		t.Errorf(errDecodedEncoding, name)
	}
	if !reflect.DeepEqual(tree.Errors, decoded.Errors) || !reflect.DeepEqual(tree.Warnings, decoded.Warnings) {
		t.Errorf(errDecodedDiags, name, decoded.Errors, decoded.Warnings, tree.Errors, tree.Warnings)
	}
	if decoded.Shebang != tree.Shebang || decoded.Version != version || decoded.Mode != mode {
		t.Errorf(errDecodedHeader, name, decoded.Shebang, decoded.Version, decoded.Mode)
	}
}

func TestEncodedTreesDecodeToTheSameTree(t *testing.T) {
	for _, src := range programs(t) {
		for _, mode := range []lexer.Mode{lexer.ModeFile, lexer.ModeCode} {
			checkRoundTrip(t, src, src, token.Latest, mode)
		}
	}
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		checkRoundTrip(t, path, src, token.PHP74, lexer.ModeFile)
	}
}

func TestDecodeRefusesBytesWrittenForSomethingElse(t *testing.T) {
	src := decodeSource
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
		{decodeOtherSource, encoded, src + otherSourceSuffix, token.PHP84, lexer.ModeFile, ast.ErrStale},
		{decodeSameLength, encoded, src[:len(src)-1] + otherLastByte, token.PHP84, lexer.ModeFile, ast.ErrStale},
		{decodeOtherVersion, encoded, src, token.PHP85, lexer.ModeFile, ast.ErrStale},
		{decodeOtherMode, encoded, src, token.PHP84, lexer.ModeCode, ast.ErrStale},
		{decodeEmpty, nil, src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{decodeTruncated, encoded[:len(encoded)-1], src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{decodeFlippedMagic, flipped(0), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{decodeFlippedHeader, flipped(headerByte), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{decodeFlippedDiag, flipped(diagnosticsByte), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
		{decodeFlippedTree, flipped(len(encoded) - 1), src, token.PHP84, lexer.ModeFile, ast.ErrCorrupt},
	}
	for _, c := range cases {
		decoded, err := ast.Decode(bytes.NewReader(c.bytes), c.src, c.version, c.mode)
		if !errors.Is(err, c.want) || decoded != nil {
			t.Errorf(errDecodeRefusal, c.name, err, c.want)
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
	sources := []string{inspectShebangSource, inspectErrorSource, inspectHeredocSource}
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
				t.Errorf(errLentEncoding, src)
			}
			if !reflect.DeepEqual(f.Errors, tree.Errors) || !reflect.DeepEqual(f.Warnings, tree.Warnings) || f.Shebang != tree.Shebang {
				t.Errorf(errLentDiags, src, f.Errors, f.Warnings, f.Shebang, tree.Errors, tree.Warnings, tree.Shebang)
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		func() {
			defer func() {
				if r := recover(); r != ast.ClosedMessage {
					t.Errorf(errReadAfterClose, src, r)
				}
			}()
			lent.Program().Stmts()
		}()
	}
}
