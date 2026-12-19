package ast_test

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/offheap"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	syntaxFixture       = "testdata/syntax.php"
	cleanFileCases      = "clean_files.txt"
	docBeforeCases      = "doc_before.txt"
	badSource           = "<?php class C { 1 } $x = ; }"
	inlineHTML          = "<p>inline</p>\n"
	docBeforeSource     = "<?php\n/** first */\n/** second */\n$a = 1;\n$b = 2;\n" + trailingDoc
	trailingDoc         = "/** trailing */"
	closedTreeSource    = "<?php\n/** doc */\nf($a, $b);"
	tinySource          = "<?php echo 1;"
	useKind             = "kind"
	useSpan             = "span"
	useChild            = "child"
	useListSize         = "list size"
	useListItem         = "list item"
	useWalk             = "walk"
	useNode             = "node"
	useDocs             = "docs"
	useDoc              = "doc"
	errFixtureErrors    = "the fixture must parse cleanly: %v"
	errKindMissing      = "no node of kind %s in the fixtures"
	errWalkNotStopped   = "returning false stops the walk below a node: visited %d"
	errWalkOrder        = "Walk visits %d nodes in a different order than Children gives them, %d"
	errSpanText         = "a span's text is its source: %q"
	errClean            = "Clean() of %q = %v, want %v"
	errDocBefore        = "DocBefore(%s) = %q, want %q"
	errTrailingDoc      = "DocBefore(end) = %q, want the trailing doc comment"
	errCloseTwice       = "closing twice: %v"
	errRecovered        = "got %v"
	errNilViewNeedsTree = "a nil view needs no tree"
	errTreeChanged      = "the first tree changed when the builder made the next: %v"
	errStillLive        = "%d allocations are still live, %d were before"
)

func preorder(n ast.Node, skip func(ast.Node) bool, dst []ast.NodeID) []ast.NodeID {
	dst = append(dst, n.ID())
	if skip(n) {
		return dst
	}
	ast.Children(n, func(c ast.Node) { dst = preorder(c, skip, dst) })
	return dst
}

func TestWalkVisitsNodesInChildrenOrder(t *testing.T) {
	src, err := os.ReadFile(syntaxFixture)
	if err != nil {
		t.Fatal(err)
	}
	skipFunctions := func(n ast.Node) bool { return n.Kind() == ast.KindFunctionDecl }
	for _, file := range []*ast.File{mustParse(t, string(src), token.Latest), mustParse(t, badSource, token.Latest)} {
		for _, skip := range []func(ast.Node) bool{func(ast.Node) bool { return false }, skipFunctions} {
			var got []ast.NodeID
			ast.Walk(file.Program(), func(n ast.Node) bool {
				got = append(got, n.ID())
				return !skip(n)
			})
			if want := preorder(file.Program().Node(), skip, nil); !slices.Equal(got, want) {
				t.Errorf(errWalkOrder, len(got), len(want))
			}
		}
	}
}

func TestWalkReachesEveryNodeKind(t *testing.T) {
	src, err := os.ReadFile(syntaxFixture)
	if err != nil {
		t.Fatal(err)
	}
	good := mustParse(t, string(src), token.Latest)
	if len(good.Errors) > 0 {
		t.Fatalf(errFixtureErrors, good.Errors)
	}
	bad := mustParse(t, badSource, token.Latest)
	seen := map[ast.Kind]bool{}
	for _, file := range []*ast.File{good, bad} {
		ast.Walk(file.Program(), func(n ast.Node) bool {
			seen[n.Kind()] = true
			return true
		})
	}
	for k := ast.KindInvalid + 1; k < ast.NumKinds; k++ {
		if !seen[k] {
			t.Errorf(errKindMissing, k)
		}
	}
	visited := 0
	ast.Walk(good.Program(), func(ast.Node) bool { visited++; return false })
	if visited != 1 {
		t.Errorf(errWalkNotStopped, visited)
	}
	if text := good.Program().Stmts().At(0).Span().Text(string(src)); text != inlineHTML {
		t.Errorf(errSpanText, text)
	}
}

func TestFileIsCleanWithoutErrorsOrWarnings(t *testing.T) {
	for _, c := range casefile.Fixed(t, cleanFileCases, 2) {
		src, clean := c[0], casefile.Bool(t, c[1])
		if got := mustParse(t, src, token.PHP74).Clean(); got != clean {
			t.Errorf(errClean, src, got, clean)
		}
	}
}

func TestDocBeforeFindsTheCommentOfTheNextToken(t *testing.T) {
	src := docBeforeSource
	file := mustParse(t, src, token.Latest)
	text := func(off int) string {
		span, ok := file.DocBefore(uint32(off))
		if !ok {
			return token.TextNone
		}
		return src[span.Start:span.End]
	}
	for _, c := range casefile.Fixed(t, docBeforeCases, 2) {
		at, want := c[0], c[1]
		if got := text(strings.Index(src, at)); got != want {
			t.Errorf(errDocBefore, at, got, want)
		}
	}
	if got := text(len(src)); got != trailingDoc {
		t.Errorf(errTrailingDoc, got)
	}
}

func TestATreeUsedAfterCloseStopsWithAPanic(t *testing.T) {
	src := closedTreeSource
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
		t.Fatalf(errCloseTwice, err)
	}
	for name, use := range map[string]func(){
		useKind:     func() { call.Kind() },
		useSpan:     func() { call.Span() },
		useChild:    func() { program.Stmts() },
		useListSize: func() { args.Len() },
		useListItem: func() { args.At(0) },
		useWalk:     func() { ast.Walk(program, func(ast.Node) bool { return true }) },
		useNode:     func() { file.Node(call.ID()) },
		useDocs:     func() { _ = slices.Collect(docs) },
		useDoc:      func() { file.DocBefore(0) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != ast.ClosedMessage {
					t.Errorf(errRecovered, r)
				}
			}()
			use()
		})
	}
	if (ast.Expr{}).Span() != (ast.Span{}) {
		t.Error(errNilViewNeedsTree)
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
		t.Errorf(errTreeChanged, got)
	}
}

func TestUnreachableTreesAreFreed(t *testing.T) {
	before := offheap.Allocator.Stats().Live
	for range 100 {
		if _, err := parser.Parse(tinySource, token.Latest); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for offheap.Allocator.Stats().Live > before {
		if time.Now().After(deadline) {
			t.Fatalf(errStillLive, offheap.Allocator.Stats().Live, before)
		}
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
}
