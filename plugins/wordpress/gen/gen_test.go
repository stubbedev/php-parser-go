package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/golden"
)

const (
	testdata        = "testdata"
	stubInput       = "stub.php"
	stubsGolden     = "stubs.txt"
	overlayGolden   = "overlay.txt"
	globalsGolden   = "globals.txt"
	constantsGolden = "constants.txt"
)

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func check(t *testing.T, name, got string) {
	t.Helper()
	golden.Check(t, filepath.Join(testdata, name), got)
}

func TestReduce(t *testing.T) {
	r := newReducer()
	out, err := r.reduce(read(t, stubInput))
	if err != nil {
		t.Fatal(err)
	}
	check(t, stubsGolden, out.stubs)
	check(t, overlayGolden, out.overlay)
	check(t, globalsGolden, r.globalsSource())
}

func TestConstants(t *testing.T) {
	out, err := constantsSource(read(t, bootstrapFile), read(t, extensionConfig))
	if err != nil {
		t.Fatal(err)
	}
	check(t, constantsGolden, out)
}
