package codex_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	sourceSuffix      = " "
	scribble          = 'x'
	caseOtherSource   = "other source"
	caseOtherVersion  = "other version"
	caseOtherMode     = "other mode"
	caseFlippedByte   = "flipped byte"
	caseTruncated     = "truncated"
	caseEmpty         = "empty"
	errDecodedDiffers = "%s: decoded file differs:\n%s"
	errDecodeRejects  = "%s: %v, want %v"
	errPath           = "%s: %v"
	errSourceChanged  = "%s: the file changed with its source:\n%s"
)

func scanSources(tb testing.TB) map[string]string {
	tb.Helper()
	paths, err := filepath.Glob(filepath.Join(scanDir, sourceGlob))
	if err != nil || len(paths) == 0 {
		tb.Fatalf(errGlob, scanDir)
	}
	sources := map[string]string{}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		sources[path] = string(src)
	}
	return sources
}

func encode(tb testing.TB, f *codex.File, src string) []byte {
	tb.Helper()
	var buf bytes.Buffer
	if err := f.Encode(&buf, src); err != nil {
		tb.Fatal(err)
	}
	return buf.Bytes()
}

func TestEncodeRoundTrips(t *testing.T) {
	for path, src := range scanSources(t) {
		f := scan(t, src)
		decoded, err := codex.Decode(bytes.NewReader(encode(t, f, src)), src, token.Latest, lexer.ModeFile)
		if err != nil {
			t.Fatalf(errPath, path, err)
		}
		got, want := describe(decoded, src), describe(f, src)
		if !slices.Equal(got, want) {
			t.Errorf(errDecodedDiffers, path, diff(strings.Join(got, newline), strings.Join(want, newline)))
		}
		if again := encode(t, decoded, src); !bytes.Equal(again, encode(t, f, src)) {
			t.Errorf(errDecodedDiffers, path, again)
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	for path, src := range scanSources(t) {
		encoded := encode(t, scan(t, src), src)
		flipped := slices.Clone(encoded)
		flipped[len(flipped)-1] ^= 1
		for _, c := range []struct {
			name    string
			data    []byte
			src     string
			version token.Version
			mode    lexer.Mode
			want    error
		}{
			{caseOtherSource, encoded, src + sourceSuffix, token.Latest, lexer.ModeFile, codex.ErrStale},
			{caseOtherVersion, encoded, src, token.PHP80, lexer.ModeFile, codex.ErrStale},
			{caseOtherMode, encoded, src, token.Latest, lexer.ModeFile + 1, codex.ErrStale},
			{caseFlippedByte, flipped, src, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
			{caseTruncated, encoded[:len(encoded)-1], src, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
			{caseEmpty, nil, src, token.Latest, lexer.ModeFile, codex.ErrCorrupt},
		} {
			if _, err := codex.Decode(bytes.NewReader(c.data), c.src, c.version, c.mode); !errors.Is(err, c.want) {
				t.Errorf(errDecodeRejects, path+sourceSuffix+c.name, err, c.want)
			}
		}
	}
}

func TestScanKeepsNoPartOfTheSource(t *testing.T) {
	for path, src := range scanSources(t) {
		buf := []byte(src)
		f := scan(t, unsafe.String(unsafe.SliceData(buf), len(buf)))
		for i := range buf {
			buf[i] = scribble
		}
		if got, want := describe(f, src), describe(scan(t, src), src); !slices.Equal(got, want) {
			t.Errorf(errSourceChanged, path, diff(strings.Join(got, newline), strings.Join(want, newline)))
		}
	}
}
