package golden

import (
	"flag"
	"os"
	"testing"
)

const (
	updateFlag  = "update"
	updateUsage = "rewrite the golden files from the current output"
	fileMode    = 0o600
	errMismatch = "output differs from %s:\n got:\n%s\nwant:\n%s"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func Check(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), fileMode); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf(errMismatch, path, got, want)
	}
}
