package ast_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

func TestWalkReachesEveryNodeKind(t *testing.T) {
	src, err := os.ReadFile("testdata/syntax.php")
	if err != nil {
		t.Fatal(err)
	}
	good := mustParse(t, string(src), token.Latest)
	if len(good.Errors) > 0 {
		t.Fatalf("the fixture must parse cleanly: %v", good.Errors)
	}
	bad := mustParse(t, "<?php class C { 1 } $x = ; }", token.Latest)
	seen := map[ast.Kind]bool{}
	for _, file := range []*ast.File{good, bad} {
		ast.Walk(file.Program(), func(n ast.Node) bool {
			seen[n.Kind()] = true
			return true
		})
	}
	for k := ast.KindInvalid + 1; k < ast.NumKinds; k++ {
		if !seen[k] {
			t.Errorf("no node of kind %s in the fixtures", k)
		}
	}
	visited := 0
	ast.Walk(good.Program(), func(ast.Node) bool { visited++; return false })
	if visited != 1 {
		t.Errorf("returning false stops the walk below a node: visited %d", visited)
	}
	if text := good.Program().Stmts().At(0).Span().Text(string(src)); text != "<p>inline</p>\n" {
		t.Errorf("a span's text is its source: %q", text)
	}
}

func TestFileIsCleanWithoutErrorsOrWarnings(t *testing.T) {
	for _, tc := range []struct {
		src   string
		clean bool
	}{
		{"<?php echo 1;", true},
		{"<?php echo ;", false},
		{"<?php /* never closed", false},
	} {
		if got := mustParse(t, tc.src, token.PHP74).Clean(); got != tc.clean {
			t.Errorf("Clean() of %q = %v, want %v", tc.src, got, tc.clean)
		}
	}
}

func TestDocBeforeFindsTheCommentOfTheNextToken(t *testing.T) {
	src := "<?php\n/** first */\n/** second */\n$a = 1;\n$b = 2;\n/** trailing */"
	file := mustParse(t, src, token.Latest)
	text := func(off int) string {
		span, ok := file.DocBefore(uint32(off))
		if !ok {
			return ""
		}
		return src[span.Start:span.End]
	}
	for _, c := range []struct {
		at   string
		want string
	}{
		{"$a", "/** second */"},
		{"$b", ""},
		{"<?php", ""},
	} {
		if got := text(strings.Index(src, c.at)); got != c.want {
			t.Errorf("DocBefore(%s) = %q, want %q", c.at, got, c.want)
		}
	}
	if got := text(len(src)); got != "/** trailing */" {
		t.Errorf("DocBefore(end) = %q, want the trailing doc comment", got)
	}
}
