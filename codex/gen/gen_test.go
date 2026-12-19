package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	generatedGlob = "*" + gzExtension
	errNoFiles    = "no generated stubs in %s"
	errAt         = "%s at %d: %s"
)

func TestGeneratedStubsParseAndScanCleanly(t *testing.T) {
	for _, dir := range [...]string{functionsDir, extensionsDir} {
		paths, err := filepath.Glob(filepath.Join(token.TextParentDir, defaultOut, dir, generatedGlob))
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) == 0 {
			t.Fatalf(errNoFiles, dir)
		}
		for _, path := range paths {
			t.Run(filepath.Join(dir, filepath.Base(path)), func(t *testing.T) {
				src := decompress(t, path)
				f, syntax, err := scan(src)
				if err != nil {
					t.Fatal(err)
				}
				for _, e := range syntax {
					t.Errorf(errAt, path, e.Start, e.Message)
				}
				for issue := range f.Issues() {
					t.Errorf(errAt, path, issue.Span().Start, issue.Message())
				}
			})
		}
	}
}

func decompress(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	src, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}
