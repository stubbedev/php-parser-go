package parser

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"strings"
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
	p := &parser{src: src, version: in.version, b: b, toks: toks, stmts: w.stmts}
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
	w.release(p.stmts)
	if err != nil {
		return nil, fmt.Errorf(errParsing, len(src), err)
	}
	file.Version, file.Mode, file.Shebang, file.Errors, file.Warnings = in.version, in.mode, shebang, p.errors, p.warnings
	return file, nil
}

func (p *parser) attachDocs(pending int, next uint32) int {
	docs := p.b.Docs()
	for ; pending < len(docs); pending++ {
		docs[pending].Next = next
	}
	return pending
}

type reader struct {
	p       *parser
	pending int
	shebang uint32
}

func (r *reader) read(toks []lexer.Token) {
	p := r.p
	for _, tok := range toks {
		tok, ok := afterShebang(tok, r.shebang)
		if !ok {
			continue
		}
		switch tok.Kind {
		case token.OpenTag:
		case token.Comment:
			p.unterminated(tok)
		case token.DocComment:
			p.unterminated(tok)
			p.b.AddDoc(ast.DocComment{Doc: ast.Span{Start: tok.Start, End: tok.End}})
		default:
			r.pending = p.attachDocs(r.pending, tok.Start)
			p.toks = append(p.toks, tok)
		}
	}
}

func afterShebang(tok lexer.Token, shebangEnd uint32) (lexer.Token, bool) {
	if tok.Start >= shebangEnd {
		return tok, true
	}
	tok.Start = shebangEnd
	return tok, tok.End > shebangEnd
}

func shebangOf(src string, toks []lexer.Token) ast.Span {
	if len(toks) == 0 || toks[0].Kind != token.InlineHTML || !strings.HasPrefix(src, token.TextShebang) {
		return ast.Span{}
	}
	end := toks[0].End
	if newline := strings.IndexByte(src[:end], token.CharNewline); newline >= 0 {
		end = uint32(newline + 1)
	}
	return ast.Span{End: end}
}

func (p *parser) file() {
	for k := p.peek(); k != eof; k = p.peek() {
		start, before := p.start(), p.pos
		if k == token.RightBrace {
			p.unexpected(expected(descStatement))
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

func (p *parser) unterminated(comment lexer.Token) {
	text := comment.Text(p.src)
	if !strings.HasPrefix(text, token.TextBlockCommentStart) || len(text) >= len(token.TextBlockCommentStart)+len(token.TextBlockCommentEnd) && strings.HasSuffix(text, token.TextBlockCommentEnd) {
		return
	}
	start := ast.Span{Start: comment.Start, End: comment.Start + uint32(len(token.TextBlockCommentStart))}
	if p.version < token.PHP80 {
		p.warnings = append(p.warnings, ast.Error{Span: start, Message: msgUnterminatedComment})
		return
	}
	p.unterminatedAt(start, msgUnterminatedComment)
}

func (p *parser) unterminatedAt(span ast.Span, message string) {
	p.errorAt(span, message)
	p.truncated = true
}

func (p *parser) peek() token.Kind {
	return p.peekAt(0)
}

func (p *parser) see(i int) {
	if i > p.horizon {
		p.horizon = i
	}
}

func (p *parser) peekAt(n int) token.Kind {
	p.see(p.pos + n)
	if p.pos+n >= len(p.toks) {
		return eof
	}
	return p.toks[p.pos+n].Kind
}

func (p *parser) tok() lexer.Token {
	if p.pos >= len(p.toks) {
		end := uint32(len(p.src))
		return lexer.Token{Kind: eof, Start: end, End: end}
	}
	return p.toks[p.pos]
}

func (p *parser) start() uint32 {
	return p.tok().Start
}

func (p *parser) doc() ast.Span {
	return p.docSince(p.pos)
}

func (p *parser) docSince(from int) ast.Span {
	if from >= len(p.toks) {
		return ast.Span{}
	}
	docs, at := p.b.Docs(), p.tok().Start
	i := p.docAt
	for i < len(docs) && docs[i].Next <= at {
		i++
	}
	for i > 0 && docs[i-1].Next > at {
		i--
	}
	p.docAt = i
	if i == 0 || docs[i-1].Next < p.toks[from].Start {
		return ast.Span{}
	}
	return docs[i-1].Doc
}

func (p *parser) next() lexer.Token {
	t := p.tok()
	if p.pos < len(p.toks) {
		p.pos++
		p.prevEnd = t.End
	}
	return t
}

func (p *parser) span(start uint32) ast.Span {
	if start > p.prevEnd {
		p.emptyAt = max(p.emptyAt, start)
		return ast.Span{Start: start, End: start}
	}
	end := max(p.emptyAt, p.prevEnd)
	return ast.Span{Start: start, End: end}
}

func (p *parser) accept(k token.Kind) bool {
	if next := p.peek(); next != k && (k != token.Semicolon || next != token.CloseTag) {
		return false
	}
	p.next()
	return true
}

func (p *parser) expect(k token.Kind) bool {
	if p.accept(k) {
		return true
	}
	p.unexpected(expectedKind(k))
	return false
}

func (p *parser) close(k token.Kind) bool {
	if p.expect(k) {
		return true
	}
	p.emptyAt = max(p.emptyAt, p.start())
	return false
}

func kindName(k token.Kind) string {
	switch k {
	case token.Variable:
		return descVariable
	case token.Identifier:
		return descIdentifier
	case token.NumString:
		return descNumber
	case token.EndHeredoc:
		return descEndOfHeredoc
	}
	return quoted(k.Text())
}

func quoted(text string) string {
	return string(token.CharSingleQuote) + text + string(token.CharSingleQuote)
}

func expected(what string) string { return fmt.Sprintf(msgExpected, what) }

func expectedKind(k token.Kind) string { return expected(kindName(k)) }

func (p *parser) unexpected(message string) {
	t := p.tok()
	found := msgEndOfFile
	if t.Kind != eof {
		found = quoted(t.Text(p.src))
	}
	if message != "" {
		message = msgDetailSeparator + message
	}
	p.errorAt(ast.Span{Start: t.Start, End: t.End}, fmt.Sprintf(msgSyntaxError, found)+message)
}

func (p *parser) errorAt(span ast.Span, message string) {
	p.errorCalls++
	if n := len(p.errors); n > 0 && p.errors[n-1].Start == span.Start || p.truncated && span.Start == uint32(len(p.src)) {
		return
	}
	p.errors = append(p.errors, ast.Error{Span: span, Message: message})
}

func (p *parser) requires(v token.Version, start uint32, feature string) {
	if p.version < v {
		p.errorAt(p.span(start), fmt.Sprintf(msgRequiresVersion, feature, v))
	}
}

func (p *parser) trailingComma(feature string) bool {
	commaStart := p.start()
	if !p.accept(token.Comma) {
		return false
	}
	if p.peek() == token.RightParen {
		p.requires(token.PHP80, commaStart, feature)
	}
	return true
}

func (p *parser) ensureProgress(before int) {
	if p.pos == before {
		p.unexpected("")
		p.next()
	}
}

func (p *parser) skipTo(stop func(token.Kind) bool) {
	depth := 0
	for k := p.peek(); k != eof; k = p.peek() {
		if depth == 0 && (stop(k) || p.atStatementStart()) {
			return
		}
		switch k {
		case token.LeftBrace, token.CurlyOpen, token.DollarOpenCurlyBraces:
			depth++
		case token.RightBrace:
			if depth == 0 {
				return
			}
			depth--
		}
		p.next()
	}
}

func (p *parser) atStatementStart() bool {
	if p.pos > 0 {
		switch p.toks[p.pos-1].Kind {
		case token.New:
			return false
		case token.DoubleColon:
			if !p.onLaterLine() {
				return false
			}
		}
	}
	return p.startsStatement(p.peek())
}

func (p *parser) onLaterLine() bool {
	return p.pos > 0 && p.pos < len(p.toks) && strings.IndexByte(p.src[p.toks[p.pos-1].End:p.toks[p.pos].Start], token.CharNewline) >= 0
}

func (p *parser) closingParen(open int) int {
	if p.closers == nil {
		p.closers = matchingParens(p.toks)
	}
	closer := int(p.closers[open])
	if closer < 0 {
		p.see(len(p.toks))
	} else {
		p.see(closer)
	}
	return closer
}

func matchingParens(toks []lexer.Token) []int32 {
	closers := make([]int32, len(toks))
	var open []int32
	for i, t := range toks {
		closers[i] = -1
		switch t.Kind {
		case token.LeftParen:
			open = append(open, int32(i))
		case token.RightParen:
			if n := len(open); n > 0 {
				closers[open[n-1]] = int32(i)
				open = open[:n-1]
			}
		}
	}
	return closers
}

func (p *parser) startsStatement(k token.Kind) bool {
	switch k {
	case token.If, token.ElseIf, token.Else, token.EndIf, token.While, token.EndWhile, token.Do, token.For, token.EndFor,
		token.Foreach, token.EndForeach, token.Switch, token.Case, token.Default, token.EndSwitch, token.Break, token.Continue,
		token.Return, token.Global, token.Echo, token.Unset, token.Try, token.Catch, token.Finally, token.Goto,
		token.Declare, token.EndDeclare, token.HaltCompiler, token.Use, token.Const, token.Class,
		token.Interface, token.Trait, token.Enum, token.Abstract, token.Final, token.Public, token.Protected, token.Private,
		token.Var, token.InlineHTML, token.OpenTagWithEcho:
		return true
	case token.Function:
		return p.isFunctionDecl()
	case token.Namespace:
		return p.nameTokens() == 0
	case token.Readonly:
		return p.peekAt(1) != token.LeftParen
	}
	return false
}

func (p *parser) identifier() ast.Identifier {
	if !isIdentifier(p.peek()) {
		p.unexpected(expectedKind(token.Identifier))
		return ast.Identifier{}
	}
	return p.identifierToken()
}

func (p *parser) identifierToken() ast.Identifier {
	t := p.next()
	return p.b.AddIdentifier(ast.IdentifierData{Span: ast.Span{Start: t.Start, End: t.End}})
}

func (p *parser) memberName() ast.Identifier {
	if !p.peek().IsSemiReserved() {
		p.unexpected(expected(descName))
		return ast.Identifier{}
	}
	return p.identifierToken()
}

func (p *parser) name() ast.Name {
	n := p.nameTokens()
	if n == 0 {
		p.unexpected(expected(descName))
		return ast.Name{}
	}
	return p.takeName(n)
}

func (p *parser) takeName(n int) ast.Name {
	start, kind := p.start(), p.nameKind(n)
	for range n {
		p.next()
	}
	return p.b.AddName(ast.NameData{Span: p.span(start), Token: kind})
}

func (p *parser) constFetch(start uint32) ast.Expr {
	name := p.takeName(p.nameTokens())
	return p.b.AddConstFetch(ast.ConstFetchData{Name: name, Span: p.span(start)}).Expr()
}

func (p *parser) keywordFetch(start uint32, kind token.Kind) ast.Expr {
	name := p.b.AddName(ast.NameData{Span: p.span(start), Token: kind})
	return p.b.AddConstFetch(ast.ConstFetchData{Name: name, Span: p.span(start)}).Expr()
}

func (p *parser) nameOf(allowed func(token.Kind) bool) ast.Name {
	if n := p.nameTokens(); n > 0 && !allowed(p.nameKind(n)) {
		p.unexpected(expected(descName))
	}
	return p.name()
}

func isDeclarableName(k token.Kind) bool {
	return k == token.Identifier || k == token.NameQualified
}

func isImportableName(k token.Kind) bool {
	return k != token.NameRelative
}

func (p *parser) nameKind(n int) token.Kind {
	if p.version < token.PHP80 {
		return separateNameKind(p.peek(), n)
	}
	return p.peek()
}

func (p *parser) nameTokens() int {
	k := p.peek()
	if p.version >= token.PHP80 {
		if isName(k) {
			return 1
		}
		return 0
	}
	n := 0
	switch {
	case k == token.Identifier:
		n = 1
	case k == token.NamespaceSeparator && p.peekAt(1) == token.Identifier:
		n = 2
	case k == token.Namespace && p.peekAt(1) == token.NamespaceSeparator && p.peekAt(2) == token.Identifier:
		n = 3
	default:
		return 0
	}
	for p.peekAt(n) == token.NamespaceSeparator && p.peekAt(n+1) == token.Identifier {
		n += 2
	}
	return n
}

func separateNameKind(first token.Kind, n int) token.Kind {
	switch {
	case first == token.NamespaceSeparator:
		return token.NameFullyQualified
	case first == token.Namespace:
		return token.NameRelative
	case n > 1:
		return token.NameQualified
	}
	return token.Identifier
}

func isIdentifier(k token.Kind) bool {
	return k == token.Identifier
}

func isName(k token.Kind) bool {
	switch k {
	case token.Identifier, token.NameQualified, token.NameFullyQualified, token.NameRelative:
		return true
	}
	return false
}
