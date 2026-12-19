package parser

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/offheap"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const eof = token.Invalid

type parser struct {
	src       string
	version   token.Version
	b         *ast.Builder
	toks      []lexer.Token
	stmts     []ast.Stmt
	pos       int
	prevEnd   uint32
	emptyAt   uint32
	errors    []ast.Error
	warnings  []ast.Error
	truncated bool

	docAt       int
	depth       int
	closers     []int32
	classBodies int

	horizon    int
	peak       int
	errorCalls int
	trace      *trace
	from       *reuse
}

const (
	maxDepth   = 4096
	tokenSlack = 2
)

type lexFunc func(dst []lexer.Token, src string, version token.Version) []lexer.Token

var lexers = [...]lexFunc{
	lexer.ModeFile: lexer.AppendSyntax,
	lexer.ModeCode: lexer.AppendSyntaxCode,
}

type input struct {
	src     string
	version token.Version
	mode    lexer.Mode
}

func Parse(src string, version token.Version) (*ast.File, error) {
	return run(input{src, version, lexer.ModeFile})
}

func ParseCode(src string, version token.Version) (*ast.File, error) {
	return run(input{src, version, lexer.ModeCode})
}

type workspace struct {
	b      *ast.Builder
	tokens *tokenBuffer
	stmts  []ast.Stmt
	p      parser
}

type tokenBuffer struct {
	mem memory.Slice[lexer.Token]
}

var workspaces sync.Pool

func takeWorkspace() *workspace {
	if w, ok := workspaces.Get().(*workspace); ok {
		return w
	}
	w := &workspace{b: ast.NewBuilder(), tokens: &tokenBuffer{}}
	runtime.AddCleanup(w, freeUnusedTokens, w.tokens)
	return w
}

func (w *workspace) release(stmts []ast.Stmt) {
	clear(stmts)
	w.stmts = stmts[:0]
	w.p = parser{}
	workspaces.Put(w)
}

func (t *tokenBuffer) free() error {
	if err := memory.FreeSlice(&offheap.Allocator, t.mem); err != nil {
		return fmt.Errorf(errFreeingTokens, err)
	}
	t.mem = memory.Slice[lexer.Token]{}
	return nil
}

func freeUnusedTokens(t *tokenBuffer) {
	if err := t.free(); err != nil {
		panic(err)
	}
}

func (t *tokenBuffer) room(n int) ([]lexer.Token, error) {
	if t.mem.Len() >= n {
		return t.mem.Elems()[:0], nil
	}
	if err := t.free(); err != nil {
		return nil, err
	}
	mem, err := memory.MakeSliceUninit[lexer.Token](&offheap.Allocator, n)
	if err != nil {
		return nil, fmt.Errorf(errAllocatingToken, n, err)
	}
	t.mem = mem
	return mem.Elems()[:0], nil
}

func run(in input) (*ast.File, error) {
	w := takeWorkspace()
	buf, err := w.tokens.room(len(in.src) + tokenSlack)
	if err != nil {
		return nil, fmt.Errorf(errParsing, len(in.src), err)
	}
	all := lexers[in.mode](buf, in.src, in.version)
	return w.parse(in, all, all[:0], nil)
}

func (w *workspace) parse(in input, all, toks []lexer.Token, inc *increment) (*ast.File, error) {
	src, b := in.src, w.b
	shebang := shebangOf(src, all)
	w.p = parser{src: src, version: in.version, b: b, toks: toks, stmts: w.stmts}
	p := &w.p
	r := reader{p: p, shebang: shebang.End}
	if inc != nil && inc.from != nil {
		u := inc.from.unchanged
		r.read(all[:u.Head])
		inc.from.head = len(p.toks)
		r.read(all[u.Head : len(all)-u.Tail])
		inc.from.tail = len(p.toks)
		r.read(all[len(all)-u.Tail:])
		inc.from.tail = len(p.toks) - inc.from.tail
	} else {
		r.read(all)
	}
	p.attachDocs(r.pending, uint32(len(src)))
	if inc != nil {
		inc.begin(p)
	}
	p.guard(p.file)
	if inc != nil {
		inc.record.finish(p.toks)
	}
	slices.SortStableFunc(p.errors, func(a, b ast.Error) int { return cmp.Compare(a.Start, b.Start) })
	root := b.AddProgram(ast.ProgramData{Span: ast.Span{End: uint32(len(src))}, Stmts: ast.NodesOf(b, p.stmts)})
	file, err := b.Finish(root)
	defer w.release(p.stmts)
	if err != nil {
		return nil, fmt.Errorf(errParsing, len(src), err)
	}
	file.Version, file.Mode, file.Shebang, file.Errors, file.Warnings = in.version, in.mode, shebang, p.errors, p.warnings
	return file, nil
}

func (p *parser) file() {
	for k := p.peek(); k != eof; k = p.peek() {
		start, before := p.start(), p.pos
		if k == token.RightBrace {
			p.unexpected(msgExpected + descStatement)
			p.next()
			p.stmts = append(p.stmts, p.b.AddBadStmt(ast.BadStmtData{Span: p.span(start)}).Stmt())
			continue
		}
		if s := p.statement(); !s.IsNil() {
			p.stmts = append(p.stmts, s)
		}
		p.ensureProgress(before)
	}
}

func (p *parser) guard(run func()) {
	defer func() {
		if r := recover(); r != nil {
			at := p.start()
			p.errors = append(p.errors, ast.Error{Start: at, End: at, Message: fmt.Sprintf(msgInternalError, r)})
		}
	}()
	run()
}

func (p *parser) enter() bool {
	p.depth++
	p.peak = max(p.peak, p.depth)
	if p.depth <= maxDepth {
		return true
	}
	t := p.tok()
	p.unterminatedAt(ast.Span{Start: t.Start, End: t.End}, msgNestingTooDeep)
	p.pos = len(p.toks)
	return false
}

func noStop(token.Kind) bool { return false }
