package parser

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	recoveryClass = `<?php
class A {
    public function first() {
        $a = 1;
        return $a;
    }
    protected function second(): int {
        return 2;
    }
    private static function third() {}
}
`
	recoveryMark = "return $a;"

	recoveryEditCases = "recovery_edits.txt"
	errRecovery       = "%s: methods %v, want %v among them in\n%s"
)

func methodNames(tb testing.TB, src string) []string {
	tb.Helper()
	tree := mustParse(tb, src, token.Latest)
	var names []string
	for id := range tree.NumNodes() {
		if m, ok := ast.As[ast.Method](tree.Node(ast.NodeID(id))); ok {
			names = append(names, m.Name().Span().Text(src))
		}
	}
	return names
}

func containsInOrder(all, want []string) bool {
	for _, name := range all {
		if len(want) > 0 && name == want[0] {
			want = want[1:]
		}
	}
	return len(want) == 0
}

func TestRecoveryKeepsLaterMembers(t *testing.T) {
	want := methodNames(t, recoveryClass)
	at := strings.Index(recoveryClass, recoveryMark)
	for _, c := range casefile.Fixed(t, recoveryEditCases, 3) {
		name, old, replacement := c[0], c[1], c[2]
		src := recoveryClass[:at] + strings.Replace(recoveryClass[at:], old, replacement, 1)
		if got := methodNames(t, src); !containsInOrder(got, want) {
			t.Errorf(errRecovery, name, got, want, src)
		}
	}
}
