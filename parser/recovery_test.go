package parser

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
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
	for _, c := range []struct{ name, old, new string }{
		{"missing semicolon", recoveryMark, "return $a"},
		{"half property fetch", recoveryMark, "$this->"},
		{"unclosed call", recoveryMark, "$this->f("},
		{"unclosed if", recoveryMark, "if ($a) {"},
		{"unclosed while", recoveryMark, "while ($a) { foreach ($a as $b) {"},
		{"half assignment", recoveryMark, "$b = "},
		{"missing method brace", recoveryMark + "\n    }", recoveryMark},
		{"if missing paren", recoveryMark, "if ($a {"},
		{"unclosed array", recoveryMark, "$b = [1, 2"},
		{"unclosed match", recoveryMark, "$b = match ($a) {"},
		{"unclosed closure", recoveryMark, "$f = function () {"},
		{"unclosed arrow fn", recoveryMark, "$f = fn ($x) => "},
		{"half foreach", recoveryMark, "foreach ($a as"},
		{"half new", recoveryMark, "$b = new "},
		{"half static", recoveryMark, "$b = self::"},
		{"half member", "    protected function second", "    public function\n    protected function second"},
		{"half signature", "    protected function second", "    public function x(\n    protected function second"},
		{"half property", "    protected function second", "    private $\n    protected function second"},
	} {
		src := recoveryClass[:at] + strings.Replace(recoveryClass[at:], c.old, c.new, 1)
		if got := methodNames(t, src); !containsInOrder(got, want) {
			t.Errorf("%s: methods %v, want %v among them in\n%s", c.name, got, want, src)
		}
	}
}
