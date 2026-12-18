package ast_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

func TestExprSpanning(t *testing.T) {
	src := "<?php\n$a = foo($b->c(), 1);\nfunction f() {}\n"
	file := mustParse(t, src, token.Latest)
	span := func(text string) ast.Span {
		start := uint32(strings.Index(src, text))
		return ast.Span{Start: start, End: start + uint32(len(text))}
	}
	for text, want := range map[string]ast.Kind{
		"foo($b->c(), 1)":      ast.KindCall,
		"$b->c()":              ast.KindMethodCall,
		"$b":                   ast.KindVariable,
		"$a = foo($b->c(), 1)": ast.KindAssign,
	} {
		got := ast.ExprSpanning(file.Program().Node(), span(text))
		if got.IsNil() || got.Span() != span(text) || got.Kind() != want {
			t.Errorf("%q: got %s", text, got.Kind())
		}
	}
	for _, text := range []string{"foo($b", "function f() {}", "b->c"} {
		if got := ast.ExprSpanning(file.Program().Node(), span(text)); !got.IsNil() {
			t.Errorf("%q: got %s", text, got.Kind())
		}
	}
}
