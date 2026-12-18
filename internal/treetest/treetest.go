package treetest

import (
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
)

const msgWrongKind = "got a %s node, want %T"

func Keep(tb testing.TB, tree *ast.File, err error) *ast.File {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		if err := tree.Close(); err != nil {
			tb.Error(err)
		}
	})
	return tree
}

func Close(tb testing.TB, tree *ast.File, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
	if err := tree.Close(); err != nil {
		tb.Fatal(err)
	}
}

func As[T ast.View[T], V ast.View[V]](tb testing.TB, n V) T {
	tb.Helper()
	v, ok := ast.As[T](n)
	if !ok {
		tb.Fatalf(msgWrongKind, n.Kind(), v)
	}
	return v
}
