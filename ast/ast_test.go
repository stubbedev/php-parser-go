package ast_test

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/offheap"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/parser"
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

func TestATreeUsedAfterCloseStopsWithAPanic(t *testing.T) {
	src := "<?php\n/** doc */\nf($a, $b);"
	file, err := parser.Parse(src, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	program := file.Program()
	call := treetest.As[ast.ExprStmt](t, program.Stmts().At(0)).Expr()
	args := treetest.As[ast.Call](t, call).Args().Args()
	docs := file.Docs()
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("closing twice: %v", err)
	}
	for name, use := range map[string]func(){
		"kind":      func() { call.Kind() },
		"span":      func() { call.Span() },
		"child":     func() { program.Stmts() },
		"list size": func() { args.Len() },
		"list item": func() { args.At(0) },
		"walk":      func() { ast.Walk(program, func(ast.Node) bool { return true }) },
		"node":      func() { file.Node(call.ID()) },
		"docs":      func() { _ = slices.Collect(docs) },
		"doc":       func() { file.DocBefore(0) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != "ast: syntax tree used after Close" {
					t.Errorf("got %v", r)
				}
			}()
			use()
		})
	}
	if (ast.Expr{}).Span() != (ast.Span{}) {
		t.Error("a nil view needs no tree")
	}
}

func TestTreesFromOneBuilderStayApart(t *testing.T) {
	b := ast.NewBuilder()
	build := func(span ast.Span) *ast.File {
		nop := b.AddNop(ast.NopData{Span: span}).Stmt()
		file, err := b.Finish(b.AddProgram(ast.ProgramData{Span: span, Stmts: ast.NodesOf(b, []ast.Stmt{nop})}))
		return treetest.Keep(t, file, err)
	}
	first := build(ast.Span{Start: 1, End: 2})
	second := build(ast.Span{Start: 3, End: 4})
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	if got := first.Program().Stmts().At(0).Span(); got != (ast.Span{Start: 1, End: 2}) {
		t.Errorf("the first tree changed when the builder made the next: %v", got)
	}
}

func TestUnreachableTreesAreFreed(t *testing.T) {
	before := offheap.Allocator.Stats().Live
	for range 100 {
		if _, err := parser.Parse("<?php echo 1;", token.Latest); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for offheap.Allocator.Stats().Live > before {
		if time.Now().After(deadline) {
			t.Fatalf("%d allocations are still live, %d were before", offheap.Allocator.Stats().Live, before)
		}
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
}
