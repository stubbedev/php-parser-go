package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

const (
	updateFlag      = "update"
	updateUsage     = "rewrite the golden files from the current output"
	testdata        = "testdata"
	stubInput       = "stub.php"
	stubsGolden     = "stubs.txt"
	overlayGolden   = "overlay.txt"
	globalsGolden   = "globals.txt"
	constantsGolden = "constants.txt"
	errMismatch     = "output differs from %s:\n got:\n%s\nwant:\n%s"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join(testdata, name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if want := read(t, name); got != want {
		t.Errorf(errMismatch, path, got, want)
	}
}

func TestReduce(t *testing.T) {
	r := newReducer()
	out, err := r.reduce(read(t, stubInput))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, stubsGolden, out.stubs)
	golden(t, overlayGolden, out.overlay)
	golden(t, globalsGolden, r.globalsSource())
}

func TestConstants(t *testing.T) {
	out, err := constantsSource(read(t, bootstrapFile), read(t, extensionConfig))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, constantsGolden, out)
}
