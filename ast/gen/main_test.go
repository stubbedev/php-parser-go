package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestNodesAreGeneratedFromTheSchema(t *testing.T) {
	want, err := Generate(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(parentDir, outputPath))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error(errOutOfDate)
	}
}
