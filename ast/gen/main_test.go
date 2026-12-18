package main

import (
	"bytes"
	"os"
	"testing"
)

func TestNodesAreGeneratedFromTheSchema(t *testing.T) {
	want, err := Generate("schema.go")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../nodes_generated.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("nodes_generated.go is out of date: run go generate ./ast")
	}
}
