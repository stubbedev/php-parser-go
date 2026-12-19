package parser

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	missingSemicolonCases    = "missing_semicolons.txt"
	keywordAfterArrowCases   = "keyword_after_arrow.txt"
	classAccessNextLineCases = "class_access_next_line.txt"
	keywordNamedMemberCases  = "keyword_named_members.txt"
	missingClassMemberCases  = "missing_class_members.txt"
	unclosedArgListCases     = "unclosed_arg_lists.txt"
	unclosedArrayCases       = "unclosed_arrays.txt"
	unclosedDimCases         = "unclosed_dims.txt"
	paramDocCases            = "param_docs.txt"
	memberDocCases           = "member_docs.txt"
	unterminatedStringCases  = "unterminated_strings.txt"
	versionedSyntaxCases     = "versioned_syntax.txt"
	removedSyntaxCases       = "removed_syntax.txt"
	namesOn74Cases           = "names_on_74.txt"
	nestedDestructuringCases = "nested_destructuring.txt"
	parenthesizedCases       = "parenthesized.txt"
	parenthesizedAssignCases = "parenthesized_assignments.txt"
	shebangCases             = "shebangs.txt"
	attributeTargetCases     = "attributes_without_target.txt"

	programNamePrefix = "p"
	syntaxFixture     = "../ast/testdata/syntax.php"
	space             = string(rune(token.CharSpace))
	leftParen         = string(rune(token.CharLeftParen))
	rightParen        = string(rune(token.CharRightParen))
	semicolon         = string(rune(token.CharSemicolon))

	bodyProgram    = "program"
	bodyMethod     = "method"
	classHeader    = "<?php\nclass C"
	subclassHeader = classHeader + " extends B"
	methodStart    = " {\n    public function m() {\n        "
	methodEnd      = "\n    }\n}\n"

	partialApplicationSource       = "<?php f(1, ...); f(?, a: ?); $o->m(?);"
	partialApplicationPlaceholders = 4
	partialApplicationError        = "partial function application requires PHP 8.6"
	unterminatedCommentSource      = "<?php\nif ($a) {\n/* never closed\nclass A {}"
	unterminatedCommentStart       = 16
	unterminatedCommentEnd         = 18
	unterminatedStringStart        = 11
	codeSource                     = "class A {}"
	anonymousClassSource           = "<?php new class(1) extends B {};"
	anonymousClassArgs             = "(1)"
	unterminatedLiteralSource      = "<?php\nconfig('database."
	unterminatedLiteralText        = "'database."
	missingMemberClass             = "Foo"

	docCommentSource = "<?php\n#[A]\n/** fn */\nfunction f(\n    /** Leading. */\n    string $a,\n    string $b = 'x' /** Trailing with a default. */,\n    int $c /** Trailing. */,\n    $d,\n    #[B] /** After attribute. */ $e\n) {}\nclass C {\n    /** Before attribute. */\n    #[Route('/c')]\n    public function index() {}\n    #[Route('/d')]\n    /** After attribute. */\n    public function show() {}\n    #[A] /** Prop. */ public int $p;\n}\n"
	functionDoc      = "/** fn */"

	statementDoc       = "/** @var Foo $x */"
	closureDoc         = "/** @param Bar $b */"
	trailingDoc        = "/** trailing */"
	twoDocsSource      = "<?php /** @var A $a */ /** @var B $b */ echo 1;"
	lastOfTwoDocs      = "/** @var B $b */"
	twoDocsBeforeToken = 2

	deepNesting        = 1_000_000
	realisticNesting   = 1000
	openTagSpace       = "<?php "
	assignStart        = "<?php $a = "
	deepOperand        = "1;"
	deepVariable       = "a;"
	realisticOperand   = "1"
	dollar             = string(rune(token.CharDollar))
	leftBrace          = string(rune(token.CharLeftBrace))
	leftBracket        = string(rune(token.CharLeftBracket))
	panicMessage       = "boom"
	panicKeptStatement = "Nop"

	nestedDepth          = 40
	parseLimit           = 10 * time.Second
	cloneOpen            = "clone("
	cloneOperand         = "$o"
	attributedClosure    = "#[A(static function () { "
	attributedClosureEnd = "})] function () {};"

	internalTokenPrefix  = "T_"
	emptyQuotes          = "''"
	missingVariableSrc   = "<?php function f(A) {}"
	missingVariableError = "syntax error, unexpected ')', expected a variable"

	namesOn74Source   = "<?php new \\ A \\ B; new namespace\\C; D\\E::f();"
	nameListSeparator = "|"

	concatenationSource = "<?php $a = 1 . 2 + 3 << 4;"
	concatenationOn74   = "((1 . 2) + 3) << 4"
	concatenationOn80   = "1 . ((2 + 3) << 4)"

	minNestedLists      = 2
	parenthesizedSource = "<?php $a = (1 ? 2 : 3) ? 4 : 5; $b = 1 ? 2 : 3 ? 4 : 5; $c = (($d)); $e = ($f)->g;"

	missingArgumentSource = "<?php f(/* none yet */, $b, c: $c);"
	missingArgumentCount  = 3
	secondArgument        = "$b"
	thirdArgument         = "c: $c"
	missingArgumentError  = "syntax error, unexpected ',', expected an expression"

	docBeforeCases         = "doc_before.txt"
	attributeSourceStart   = "<?php\n"
	errTreeProblem         = "%q on PHP %s: %s"
	errFileTreeProblem     = "%s on PHP %s: %s"
	errOutsideParent       = "%s [%d,%d) lies outside its parent [%d,%d)"
	errSpanProblem         = "%s [%d,%d) %q %s"
	errBeforeSibling       = "in %s, %s [%d,%d) starts before its previous sibling ends [%d,%d)"
	problemStart           = "doesn't start at a token"
	problemEnd             = "doesn't end at a token"
	problemCloses          = "closes a bracket it doesn't open"
	problemOpen            = "leaves a bracket open"
	errPartialOn86         = "8.6 parses partial application: %v"
	errPartialOn85         = "8.5 reports each placeholder: %v"
	errUnexpectedError     = "unexpected error %v"
	errGot                 = "got %v"
	errGotStmts            = "got %s, errors %v"
	errSourceGot           = "%q: got %v"
	errClassArgs           = "got New.Args %v, class args %v"
	errUnknownBody         = "%q: unknown statements to list %q"
	errExpectedError       = "%q: expected an error"
	errSourceKinds         = "%q: got %s, want %s (errors %v)"
	errClassMembers        = "the class keeps its method: %d members"
	errOneError            = "%q on PHP %s: want one error, got %v"
	errVersionKinds        = "%q on PHP %s: got %s, want %s (errors %v)"
	errErrorCount          = "%q: want %d errors, got %v"
	errVersionErrors       = "%q on PHP %s: errors %v"
	errVersionKind         = "%q on PHP %s: got %s, want %s"
	errArgument            = "argument = %s %q"
	errSourceText          = "%q: got %q"
	errUnclosedEnd         = "%q: unclosed %v, end %d; want %v, %d"
	errUnclosedArray       = "%q: unclosed %v, end %d"
	errUnclosed            = "%q: unclosed %v"
	errErrors              = "errors: %v"
	errFunctionDoc         = "function doc %q"
	errParamDoc            = "param %d doc %q, want %q"
	errMemberDoc           = "member %d doc %q, want %q"
	errStatementDoc        = "statement doc %q, %v"
	errClosureDoc          = "closure doc %q, %v"
	errNoDocBefore         = "%q has no doc right before it, got %q"
	errDocOffMidToken      = "an offset that isn't a token's start has no doc"
	errTrailingDoc         = "a doc comment at the end is kept, before the end: %q at %d"
	errBothDocs            = "both doc comments are kept before the same token: %v"
	errLastDoc             = "the statement's doc is the last one: %q"
	errDeepNesting         = "%.20q: got %v"
	errRealisticNesting    = "realistic nesting parses: %v"
	errPanicPartial        = "got %d statements, errors %v"
	errPanicKept           = "the file keeps the statement before the panic: %s"
	errProblem             = "got %q"
	errParseTimeout        = "%.40q did not parse within %s"
	errClosedErrors        = "closed=%v: errors %v"
	errNestedClones        = "closed=%v: %d nested clones around %s, want %d around a variable"
	errNestedClosures      = "%d nested attributed closures, want %d"
	errInternalToken       = "%q: %q names an internal token"
	errNames               = "got %q, want %q"
	errGrouping            = "PHP %s: got %s, want %s"
	errNestedArray         = "%q: a nested pattern stayed an array"
	errListCount           = "%q: %d lists"
	errParenthesized       = "parenthesized: got %q, want %q"
	errParsedWithoutError  = "%q parsed without an error"
	errShebang             = "%q: shebang %q, want %q"
	errInlineHTML          = "%q: inline HTML %q, want %q"
	errArgumentCount       = "got %d arguments, want %d"
	errFirstArgument       = "first argument = %s %q, want an empty bad expression"
	errSecondArgument      = "second argument = %q, want %s"
	errThirdArgument       = "third argument = %q, want %s"
	errOnlyMissingArgument = "errors = %v, want only the missing argument"
)

func TestParserAgreesWithPHPOnPrograms(t *testing.T) {
	programs := programs(t)
	sources := make(map[string]string, len(programs))
	for i, src := range programs {
		sources[programNamePrefix+strconv.Itoa(i)] = src
	}
	for v := token.PHP74; v <= token.Latest; v++ {
		for _, src := range programs {
			checkTree(t, src, v)
		}
	}
	for _, php := range phpref.Versions(t) {
		t.Run(php.Version.String(), func(t *testing.T) { compareWithPHP(t, php, sources) })
	}
}

func checkTree(t *testing.T, src string, version token.Version) {
	t.Helper()
	if problem := treeProblem(t, src, version); problem != token.TextNone {
		t.Fatalf(errTreeProblem, src, version, problem)
	}
}

func treeProblem(tb testing.TB, src string, version token.Version) string {
	tb.Helper()
	var toks []lexer.Token
	all := lexer.Lex(src, version)
	shebang := shebangOf(src, all)
	for _, tok := range all {
		tok, ok := afterShebang(tok, shebang.End)
		if ok && tok.Kind != token.Whitespace && tok.Kind != token.Comment && tok.Kind != token.DocComment {
			toks = append(toks, tok)
		}
	}
	file, err := Parse(src, version)
	if err != nil {
		return err.Error()
	}
	defer treetest.Close(tb, file, nil)
	return fileProblem(src, file, toks)
}

func fileProblem(src string, file *ast.File, toks []lexer.Token) string {
	for _, e := range file.Errors {
		if strings.HasPrefix(e.Message, internalErrorPrefix) {
			return e.Message
		}
	}
	clean := len(file.Errors) == 0
	var problem string
	var check func(parent ast.Span, n ast.Node)
	check = func(parent ast.Span, n ast.Node) {
		b := n.Span()
		if b.Start > b.End || b.Start < parent.Start || b.End > parent.End {
			problem = fmt.Sprintf(errOutsideParent, n.Kind(), b.Start, b.End, parent.Start, parent.End)
			return
		}
		if clean && n.Kind() != ast.KindProgram && b.Start < b.End {
			if p := spanProblem(toks, b); p != token.TextNone {
				problem = fmt.Sprintf(errSpanProblem, n.Kind(), b.Start, b.End, b.Text(src), p)
				return
			}
		}
		prev := ast.Span{Start: b.Start, End: b.Start}
		ast.Children(n, func(c ast.Node) {
			if problem != token.TextNone {
				return
			}
			cb := c.Span()
			if cb.Start < prev.End {
				problem = fmt.Sprintf(errBeforeSibling, n.Kind(), c.Kind(), cb.Start, cb.End, prev.Start, prev.End)
				return
			}
			prev = cb
			check(b, c)
		})
	}
	root := file.Program()
	check(root.Span(), root.Node())
	return problem
}

func spanProblem(toks []lexer.Token, span ast.Span) string {
	first, _ := slices.BinarySearchFunc(toks, span.Start, func(tok lexer.Token, at uint32) int { return cmp.Compare(tok.Start, at) })
	if first == len(toks) || toks[first].Start != span.Start {
		return problemStart
	}
	var open []token.Kind
	for _, tok := range toks[first:] {
		if tok.End > span.End {
			return problemEnd
		}
		switch tok.Kind {
		case token.LeftParen, token.LeftBracket, token.Attribute, token.LeftBrace, token.CurlyOpen, token.DollarOpenCurlyBraces:
			open = append(open, tok.Kind)
		case token.RightParen, token.RightBracket, token.RightBrace:
			if len(open) == 0 || closer(open[len(open)-1]) != tok.Kind {
				return problemCloses
			}
			open = open[:len(open)-1]
		}
		if tok.End == span.End {
			if len(open) > 0 {
				return problemOpen
			}
			return token.TextNone
		}
	}
	return problemEnd
}

func closer(open token.Kind) token.Kind {
	switch open {
	case token.LeftParen:
		return token.RightParen
	case token.LeftBracket, token.Attribute:
		return token.RightBracket
	}
	return token.RightBrace
}

func stmt(file *ast.File, i int) ast.Stmt {
	return file.Program().Stmts().At(i)
}

func exprStmt(tb testing.TB, file *ast.File, i int) ast.Expr {
	tb.Helper()
	return treetest.As[ast.ExprStmt](tb, stmt(file, i)).Expr()
}

func methodBody(tb testing.TB, file *ast.File) ast.Nodes[ast.Stmt] {
	tb.Helper()
	class := treetest.As[ast.ClassDecl](tb, stmt(file, 0))
	return treetest.As[ast.Method](tb, class.Members().At(0)).Body().Stmts()
}

func inMethod(header, body string) string {
	return header + methodStart + body + methodEnd
}

func findLast[T ast.View[T]](file *ast.File, keep func(T) bool) T {
	var found T
	ast.Walk(file.Program(), func(n ast.Node) bool {
		if v, ok := ast.As[T](n); ok && keep(v) {
			found = v
		}
		return true
	})
	return found
}

func anyNode[T ast.View[T]](T) bool { return true }

func TestPartialApplicationNeedsPHP86(t *testing.T) {
	if errs := mustParse(t, partialApplicationSource, token.PHP86).Errors; len(errs) != 0 {
		t.Fatalf(errPartialOn86, errs)
	}
	errs := mustParse(t, partialApplicationSource, token.PHP85).Errors
	if len(errs) != partialApplicationPlaceholders {
		t.Fatalf(errPartialOn85, errs)
	}
	for _, e := range errs {
		if e.Message != partialApplicationError {
			t.Errorf(errUnexpectedError, e)
		}
	}
}

func TestUnterminatedCommentIsAnError(t *testing.T) {
	errs := mustParse(t, unterminatedCommentSource, token.Latest).Errors
	if len(errs) != 1 || errs[0].Message != msgUnterminatedComment || errs[0].Start != unterminatedCommentStart || errs[0].End != unterminatedCommentEnd {
		t.Fatalf(errGot, errs)
	}
}

func TestParseCodeStartsInPHP(t *testing.T) {
	file, err := ParseCode(codeSource, token.Latest)
	file = treetest.Keep(t, file, err)
	if stmts := file.Program().Stmts(); len(file.Errors) != 0 || stmts.Len() != 1 || stmts.At(0).Kind() != ast.KindClassDecl {
		t.Fatalf(errGotStmts, stmtKinds(stmts), file.Errors)
	}
}

func TestUnterminatedStringPointsAtItsOpening(t *testing.T) {
	for _, src := range casefile.Strings(t, unterminatedStringCases) {
		errs := mustParse(t, src, token.Latest).Errors
		if len(errs) != 1 || errs[0].Message != msgUnterminatedString || errs[0].Start != unterminatedStringStart {
			t.Errorf(errSourceGot, src, errs)
		}
	}
}

func TestTreesAreWellFormedOnTheCorpus(t *testing.T) {
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		for _, v := range []token.Version{token.PHP74, token.Latest} {
			if problem := treeProblem(t, src, v); problem != token.TextNone {
				t.Errorf(errFileTreeProblem, path, v, problem)
			}
		}
	}
}

func TestTreeIsWellFormedOnTheSyntaxFixture(t *testing.T) {
	src, err := os.ReadFile(filepath.FromSlash(syntaxFixture))
	if err != nil {
		t.Fatal(err)
	}
	checkTree(t, string(src), token.Latest)
}

func TestAnonymousClassArgsBelongToTheClass(t *testing.T) {
	n := treetest.As[ast.New](t, exprStmt(t, mustParse(t, anonymousClassSource, token.Latest), 0))
	if args := n.Anonymous().Args(); !n.Args().IsNil() || args.IsNil() || args.Span().Text(anonymousClassSource) != anonymousClassArgs {
		t.Fatalf(errClassArgs, n.Args().Span(), args.Span())
	}
}

func stmtKinds(stmts ast.Nodes[ast.Stmt]) string {
	names := make([]string, stmts.Len())
	for i, s := range stmts.All() {
		names[i] = s.Kind().String()
	}
	return strings.Join(names, space)
}

func TestMissingSemicolonKeepsTheCodeAfterIt(t *testing.T) {
	bodies := map[string]func(testing.TB, *ast.File) ast.Nodes[ast.Stmt]{
		bodyProgram: func(_ testing.TB, f *ast.File) ast.Nodes[ast.Stmt] { return f.Program().Stmts() },
		bodyMethod:  methodBody,
	}
	cases := casefile.Fixed(t, missingSemicolonCases, 3)
	for _, c := range cases {
		src, want := c[0], c[2]
		body, ok := bodies[c[1]]
		if !ok {
			t.Fatalf(errUnknownBody, src, c[1])
		}
		file := mustParse(t, src, token.Latest)
		if len(file.Errors) == 0 {
			t.Errorf(errExpectedError, src)
		}
		if got := stmtKinds(body(t, file)); got != want {
			t.Errorf(errSourceKinds, src, got, want, file.Errors)
		}
	}
	file := mustParse(t, cases[0][0], token.Latest)
	if class := treetest.As[ast.ClassDecl](t, stmt(file, 1)); class.Members().Len() != 1 {
		t.Errorf(errClassMembers, class.Members().Len())
	}
}

func TestAKeywordAfterAnArrowOnTheNextLineStartsTheNextStatement(t *testing.T) {
	for _, c := range casefile.Fixed(t, keywordAfterArrowCases, 3) {
		src, version, want := inMethod(classHeader, c[0]), caseVersion(t, c[1]), c[2]
		file := mustParse(t, src, version)
		if len(file.Errors) != 1 {
			t.Errorf(errOneError, src, version, file.Errors)
		}
		if got := stmtKinds(methodBody(t, file)); got != want {
			t.Errorf(errVersionKinds, src, version, got, want, file.Errors)
		}
		checkTree(t, src, version)
	}
}

func TestAClassAccessOnTheNextLineContinuesTheExpressionWhenItIsFinished(t *testing.T) {
	for _, c := range casefile.Fixed(t, classAccessNextLineCases, 3) {
		body, errors, want := c[0], casefile.Int(t, c[1]), c[2]
		src := inMethod(subclassHeader, body)
		file := mustParse(t, src, token.Latest)
		if len(file.Errors) != errors {
			t.Errorf(errErrorCount, body, errors, file.Errors)
		}
		if got := stmtKinds(methodBody(t, file)); got != want {
			t.Errorf(errSourceKinds, body, got, want, file.Errors)
		}
		checkTree(t, src, token.Latest)
	}
}

func TestAKeywordNamedMemberOnTheNextLineStaysAMember(t *testing.T) {
	for _, c := range casefile.Fixed(t, keywordNamedMemberCases, 3) {
		src, version, want := c[0], caseVersion(t, c[1]), c[2]
		file := mustParse(t, src, version)
		if len(file.Errors) != 0 {
			t.Errorf(errVersionErrors, src, version, file.Errors)
			continue
		}
		if got := exprStmt(t, file, 0).Kind().String(); got != want {
			t.Errorf(errVersionKind, src, version, got, want)
		}
	}
}

func TestAnUnterminatedSingleQuotedStringIsALiteral(t *testing.T) {
	src := unterminatedLiteralSource
	call := treetest.As[ast.Call](t, exprStmt(t, mustParse(t, src, token.Latest), 0))
	arg := call.Args().Args().At(0).Value()
	if lit, ok := ast.As[ast.Literal](arg); !ok || lit.Token() != token.EncapsedAndWhitespace || lit.Span().Text(src) != unterminatedLiteralText {
		t.Fatalf(errArgument, arg.Kind(), arg.Span().Text(src))
	}
	checkTree(t, src, token.Latest)
}

func TestAMissingClassMemberKeepsTheClass(t *testing.T) {
	for _, src := range casefile.Strings(t, missingClassMemberCases) {
		file := mustParse(t, src, token.Latest)
		fetch := findLast(file, anyNode[ast.ClassConstFetch])
		if fetch.IsNil() || fetch.Class().Span().Text(src) != missingMemberClass || !ast.IsMissing(fetch.Name()) {
			t.Errorf(errSourceText, src, fetch.Span().Text(src))
		}
		if len(file.Errors) == 0 {
			t.Errorf(errExpectedError, src)
		}
		checkTree(t, src, token.Latest)
	}
}

func TestAnUnclosedListReachesTheTokenAfterIt(t *testing.T) {
	for _, c := range casefile.Fixed(t, unclosedArgListCases, 3) {
		src, unclosed, end := c[0], casefile.Bool(t, c[1]), c[2]
		args := findLast(mustParse(t, src, token.Latest), anyNode[ast.ArgList])
		if args.Unclosed() != unclosed || int(args.Span().End) != len(end) {
			t.Errorf(errUnclosedEnd, src, args.Unclosed(), args.Span().End, unclosed, len(end))
		}
	}
	for _, c := range casefile.Fixed(t, unclosedArrayCases, 2) {
		src, unclosed := c[0], casefile.Bool(t, c[1])
		assign := treetest.As[ast.Assign](t, exprStmt(t, mustParse(t, src, token.Latest), 0))
		array := treetest.As[ast.Array](t, assign.Value())
		if array.Unclosed() != unclosed || unclosed && int(array.Span().End) != len(src) {
			t.Errorf(errUnclosedArray, src, array.Unclosed(), array.Span().End)
		}
	}
	for _, c := range casefile.Fixed(t, unclosedDimCases, 2) {
		src, unclosed := c[0], casefile.Bool(t, c[1])
		dim := treetest.As[ast.ArrayDimFetch](t, exprStmt(t, mustParse(t, src, token.Latest), 0))
		if dim.Unclosed() != unclosed {
			t.Errorf(errUnclosed, src, dim.Unclosed())
		}
	}
}

func TestDocCommentsSurviveAttributesAndModifiers(t *testing.T) {
	src := docCommentSource
	file := mustParse(t, src, token.Latest)
	if len(file.Errors) != 0 {
		t.Fatalf(errErrors, file.Errors)
	}
	fn := treetest.As[ast.FunctionDecl](t, stmt(file, 0))
	text := func(s ast.Span) string { return s.Text(src) }
	if got := text(fn.Doc()); got != functionDoc {
		t.Errorf(errFunctionDoc, got)
	}
	want := casefile.Strings(t, paramDocCases)
	for i, p := range fn.Params().All() {
		if got := text(p.Doc()); got != want[i] {
			t.Errorf(errParamDoc, i, got, want[i])
		}
	}
	members := treetest.As[ast.ClassDecl](t, stmt(file, 1)).Members()
	for i, w := range casefile.Strings(t, memberDocCases) {
		var doc ast.Span
		if m, ok := ast.As[ast.Method](members.At(i)); ok {
			doc = m.Doc()
		}
		if p, ok := ast.As[ast.Property](members.At(i)); ok {
			doc = p.Doc()
		}
		if got := text(doc); got != w {
			t.Errorf(errMemberDoc, i, got, w)
		}
	}
}

func TestDocBeforeIsTheDocCommentRightBeforeAToken(t *testing.T) {
	src := casefile.Strings(t, docBeforeCases)[0]
	file := mustParse(t, src, token.Latest)
	first := stmt(file, 0)
	if doc, ok := file.DocBefore(first.Span().Start); !ok || doc.Text(src) != statementDoc {
		t.Errorf(errStatementDoc, doc.Text(src), ok)
	}
	call := treetest.As[ast.Call](t, treetest.As[ast.Assign](t, exprStmt(t, file, 0)).Value())
	closure := call.Args().Args().At(0).Value()
	if doc, ok := file.DocBefore(closure.Span().Start); !ok || doc.Text(src) != closureDoc {
		t.Errorf(errClosureDoc, doc.Text(src), ok)
	}
	for i, s := range file.Program().Stmts().All() {
		if i == 0 {
			continue
		}
		if doc, ok := file.DocBefore(s.Span().Start); ok {
			t.Errorf(errNoDocBefore, s.Span().Text(src), doc.Text(src))
		}
	}
	if _, ok := file.DocBefore(first.Span().Start + 1); ok {
		t.Error(errDocOffMidToken)
	}
	docs := slices.Collect(file.Docs())
	if last := docs[len(docs)-1]; last.Doc.Text(src) != trailingDoc || last.Next != uint32(len(src)) {
		t.Errorf(errTrailingDoc, last.Doc.Text(src), last.Next)
	}
	src = twoDocsSource
	file = mustParse(t, src, token.Latest)
	if docs := slices.Collect(file.Docs()); len(docs) != twoDocsBeforeToken || docs[0].Next != docs[1].Next {
		t.Fatalf(errBothDocs, docs)
	}
	if doc, ok := file.DocBefore(stmt(file, 0).Span().Start); !ok || doc.Text(src) != lastOfTwoDocs {
		t.Errorf(errLastDoc, doc.Text(src))
	}
}

func TestDeepNestingIsAnErrorNotACrash(t *testing.T) {
	for _, src := range []string{
		assignStart + strings.Repeat(leftParen, deepNesting) + deepOperand,
		openTagSpace + strings.Repeat(dollar, deepNesting) + deepVariable,
		openTagSpace + strings.Repeat(leftBrace, deepNesting),
		assignStart + strings.Repeat(leftBracket, deepNesting),
	} {
		errs := mustParse(t, src, token.Latest).Errors
		if len(errs) != 1 || errs[0].Message != msgNestingTooDeep {
			t.Errorf(errDeepNesting, src, errs)
		}
	}
	if errs := mustParse(t, assignStart+strings.Repeat(leftParen, realisticNesting)+realisticOperand+strings.Repeat(rightParen, realisticNesting)+semicolon, token.Latest).Errors; len(errs) != 0 {
		t.Errorf(errRealisticNesting, errs)
	}
}

func TestAPanicKeepsThePartialFileAndReportsIt(t *testing.T) {
	b := ast.NewBuilder()
	p := &parser{src: token.TextOpenTag, b: b}
	p.guard(func() {
		p.stmts = append(p.stmts, b.AddNop(ast.NopData{}).Stmt())
		ast.StartNodes[ast.Stmt](b)
		panic(panicMessage)
	})
	if len(p.stmts) != 1 || len(p.errors) != 1 || p.errors[0].Message != internalErrorPrefix+panicMessage {
		t.Fatalf(errPanicPartial, len(p.stmts), p.errors)
	}
	file, err := b.Finish(b.AddProgram(ast.ProgramData{Stmts: ast.NodesOf(b, p.stmts)}))
	file = treetest.Keep(t, file, err)
	if got := stmtKinds(file.Program().Stmts()); got != panicKeptStatement {
		t.Errorf(errPanicKept, got)
	}
}

func TestTreeProblemReportsAPanic(t *testing.T) {
	file := &ast.File{Errors: []ast.Error{{Message: internalErrorPrefix + panicMessage}}}
	if problem := fileProblem(token.TextOpenTag, file, nil); problem != internalErrorPrefix+panicMessage {
		t.Fatalf(errProblem, problem)
	}
}

func parseWithin(t *testing.T, src string, version token.Version, limit time.Duration) *ast.File {
	t.Helper()
	type parsed struct {
		file *ast.File
		err  error
	}
	done := make(chan parsed, 1)
	go func() {
		file, err := Parse(src, version)
		done <- parsed{file, err}
	}()
	select {
	case r := <-done:
		return treetest.Keep(t, r.file, r.err)
	case <-time.After(limit):
		t.Fatalf(errParseTimeout, src, limit)
		return nil
	}
}

func TestNestedCloneCallsParseInLinearTime(t *testing.T) {
	for _, closed := range []bool{true, false} {
		src := openTagSpace + strings.Repeat(cloneOpen, nestedDepth) + cloneOperand
		if closed {
			src += strings.Repeat(rightParen, nestedDepth) + semicolon
		}
		file := parseWithin(t, src, token.PHP85, parseLimit)
		if closed != (len(file.Errors) == 0) {
			t.Errorf(errClosedErrors, closed, file.Errors)
		}
		clones := 0
		operand := exprStmt(t, file, 0)
		for c, ok := ast.As[ast.Clone](operand); ok; c, ok = ast.As[ast.Clone](operand) {
			clones++
			operand = c.Operand()
		}
		if clones != nestedDepth || operand.Kind() != ast.KindVariable {
			t.Errorf(errNestedClones, closed, clones, operand.Kind(), nestedDepth)
		}
	}
}

func TestNestedAttributedClosuresParseInLinearTime(t *testing.T) {
	for _, closed := range []bool{true, false} {
		src := openTagSpace + strings.Repeat(attributedClosure, nestedDepth)
		if closed {
			src += strings.Repeat(attributedClosureEnd, nestedDepth)
		}
		file := parseWithin(t, src, token.PHP85, parseLimit)
		if closed != (len(file.Errors) == 0) {
			t.Errorf(errClosedErrors, closed, file.Errors)
		}
		if !closed {
			continue
		}
		levels := 0
		stmts := file.Program().Stmts()
		for stmts.Len() > 0 {
			stmt, ok := ast.As[ast.ExprStmt](stmts.At(0))
			if !ok {
				break
			}
			outer, ok := ast.As[ast.Closure](stmt.Expr())
			if !ok || outer.Attrs().Len() != 1 || outer.Attrs().At(0).Attrs().At(0).Args().IsNil() {
				break
			}
			inner, ok := ast.As[ast.Closure](outer.Attrs().At(0).Attrs().At(0).Args().Args().At(0).Value())
			if !ok || !inner.Static() {
				break
			}
			levels++
			stmts = inner.Body().Stmts()
		}
		if levels != nestedDepth {
			t.Errorf(errNestedClosures, levels, nestedDepth)
		}
	}
}

func TestErrorMessagesAreForPeople(t *testing.T) {
	for _, src := range programs(t) {
		for _, e := range mustParse(t, src, token.Latest).Errors {
			if strings.Contains(e.Message, internalTokenPrefix) || strings.Contains(e.Message, emptyQuotes) {
				t.Errorf(errInternalToken, src, e.Message)
			}
		}
	}
	errs := mustParse(t, missingVariableSrc, token.Latest).Errors
	if len(errs) != 1 || errs[0].Message != missingVariableError {
		t.Errorf(errGot, errs)
	}
}

func TestVersionedSyntaxMatchesPHP(t *testing.T) {
	for _, c := range casefile.Fixed(t, versionedSyntaxCases, 2) {
		src, okFrom := c[0], caseVersion(t, c[1])
		for v := token.PHP74; v <= token.Latest; v++ {
			errs := mustParse(t, src, v).Errors
			if ok := len(errs) == 0; ok != (v >= okFrom) {
				t.Errorf(errVersionErrors, src, v, errs)
			}
		}
	}
}

func TestRemovedSyntaxParsesUntilItsRemoval(t *testing.T) {
	for _, c := range casefile.Fixed(t, removedSyntaxCases, 3) {
		src, firstOK, lastOK := c[0], caseVersion(t, c[1]), caseVersion(t, c[2])
		for v := token.PHP74; v <= token.Latest; v++ {
			if errs := mustParse(t, src, v).Errors; (len(errs) == 0) != (firstOK <= v && v <= lastOK) {
				t.Errorf(errVersionErrors, src, v, errs)
			}
		}
	}
}

func TestNamesSpanTheirTokensOn74(t *testing.T) {
	src := namesOn74Source
	var got []string
	ast.Walk(mustParse(t, src, token.PHP74).Program(), func(n ast.Node) bool {
		if name, ok := ast.As[ast.Name](n); ok {
			got = append(got, name.Token().String()+space+name.Span().Text(src))
		}
		return true
	})
	want := casefile.Strings(t, namesOn74Cases)
	if strings.Join(got, nameListSeparator) != strings.Join(want, nameListSeparator) {
		t.Errorf(errNames, got, want)
	}
}

func TestConcatenationBindsLikeAdditionOn74(t *testing.T) {
	src := concatenationSource
	for v, want := range map[token.Version]string{token.PHP74: concatenationOn74, token.PHP80: concatenationOn80} {
		var root ast.Binary
		ast.Walk(mustParse(t, src, v).Program(), func(n ast.Node) bool {
			if b, ok := ast.As[ast.Binary](n); ok && root.IsNil() {
				root = b
			}
			return true
		})
		if got := grouping(src, root.Expr()); got != want {
			t.Errorf(errGrouping, v, got, want)
		}
	}
}

func grouping(src string, e ast.Expr) string {
	b, ok := ast.As[ast.Binary](e)
	if !ok {
		return e.Span().Text(src)
	}
	left, right := grouping(src, b.Left()), grouping(src, b.Right())
	if b.Left().Kind() == ast.KindBinary {
		left = leftParen + left + rightParen
	}
	if b.Right().Kind() == ast.KindBinary {
		right = leftParen + right + rightParen
	}
	return left + space + b.Op().Text() + space + right
}

func TestNestedDestructuringIsAList(t *testing.T) {
	for _, src := range casefile.Strings(t, nestedDestructuringCases) {
		lists := 0
		ast.Walk(mustParse(t, src, token.Latest).Program(), func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindList:
				lists++
			case ast.KindArray:
				t.Errorf(errNestedArray, src)
			}
			return true
		})
		if lists < minNestedLists {
			t.Errorf(errListCount, src, lists)
		}
	}
}

func TestParenthesizedExpressionsAreMarked(t *testing.T) {
	src := parenthesizedSource
	file := mustParse(t, src, token.PHP83)
	if len(file.Errors) > 0 {
		t.Fatalf(errErrors, file.Errors)
	}
	var marked []string
	ast.Walk(file.Program(), func(n ast.Node) bool {
		if e, ok := ast.As[ast.Expr](n); ok && e.Parenthesized() {
			marked = append(marked, e.Span().Text(src))
		}
		return true
	})
	want := casefile.Strings(t, parenthesizedCases)
	if !slices.Equal(marked, want) {
		t.Errorf(errParenthesized, marked, want)
	}
}

func TestAParenthesizedVariableIsNotAssignable(t *testing.T) {
	for _, src := range casefile.Strings(t, parenthesizedAssignCases) {
		if file := mustParse(t, src, token.PHP83); len(file.Errors) == 0 {
			t.Errorf(errParsedWithoutError, src)
		}
	}
}

func TestAShebangLineIsNotInlineHTML(t *testing.T) {
	for _, c := range casefile.Fixed(t, shebangCases, 3) {
		src, shebang, wantHTML := c[0], c[1], c[2]
		file := mustParse(t, src, token.PHP83)
		if got := file.Shebang.Text(src); got != shebang {
			t.Errorf(errShebang, src, got, shebang)
		}
		html := token.TextNone
		if file.Program().Stmts().Len() > 0 {
			if h, ok := ast.As[ast.InlineHTML](stmt(file, 0)); ok {
				html = h.Span().Text(src)
			}
		}
		if html != wantHTML {
			t.Errorf(errInlineHTML, src, html, wantHTML)
		}
	}
}

func TestAMissingArgumentKeepsTheArgumentsAfterIt(t *testing.T) {
	src := missingArgumentSource
	file := mustParse(t, src, token.Latest)
	args := treetest.As[ast.Call](t, exprStmt(t, file, 0)).Args().Args()
	if args.Len() != missingArgumentCount {
		t.Fatalf(errArgumentCount, args.Len(), missingArgumentCount)
	}
	if first := args.At(0).Value(); !ast.IsMissing(first) {
		t.Errorf(errFirstArgument, first.Kind(), first.Span().Text(src))
	}
	if got := args.At(1).Span().Text(src); got != secondArgument {
		t.Errorf(errSecondArgument, got, secondArgument)
	}
	if got := args.At(2).Span().Text(src); got != thirdArgument {
		t.Errorf(errThirdArgument, got, thirdArgument)
	}
	if len(file.Errors) != 1 || file.Errors[0].Message != missingArgumentError {
		t.Errorf(errOnlyMissingArgument, file.Errors)
	}
}

func TestAttributesWithoutATargetAreKept(t *testing.T) {
	for _, src := range casefile.Strings(t, attributeTargetCases) {
		file := mustParse(t, src, token.Latest)
		bad := findLast(file, func(b ast.BadExpr) bool { return b.Attrs().Len() > 0 })
		if bad.IsNil() || bad.Attrs().At(0).Span().Start != uint32(len(attributeSourceStart)) {
			t.Errorf(errSourceText, src, bad.Span().Text(src))
		}
		if len(file.Errors) == 0 {
			t.Errorf(errExpectedError, src)
		}
		checkTree(t, src, token.Latest)
	}
}
