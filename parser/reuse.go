package parser

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type call uint8

const (
	callStatement call = iota
	callMember
	callArrayItem
	callArg
)

const minGraftedTokens = 32

func (c call) worthGrafting(tokens int) bool {
	return c <= callMember || tokens >= minGraftedTokens
}

type parsed struct {
	first   int32
	end     int32
	horizon int32
	depth   int32
	next    int32
	start   ast.Mark
	finish  ast.Mark
	root    ast.NodeID
	emptyAt uint32
	rewrite [2]int32
	lead    token.Kind
	call    call
}

func (e parsed) recorded() bool { return e.end > e.first }

func byCall(a, b parsed) int {
	return cmp.Or(cmp.Compare(a.first, b.first), cmp.Compare(a.call, b.call))
}

type rewrite struct {
	at       int32
	from, to token.Kind
}

type trace struct {
	tokens   []lexer.Token
	parsed   []parsed
	rewrites []rewrite
	kept     []int32
}

func (t *trace) start() *trace {
	t.parsed, t.rewrites = t.parsed[:0], t.rewrites[:0]
	return t
}

func (t *trace) finish(toks []lexer.Token) {
	for _, r := range slices.Backward(t.rewrites) {
		toks[r.at].Kind = r.from
	}
	t.tokens = toks
	t.kept = slices.Grow(t.kept[:0], len(t.parsed)+1)[:len(t.parsed)+1]
	n := 0
	for i, e := range t.parsed {
		t.kept[i] = int32(n)
		if !e.recorded() || n > 0 && byCall(t.parsed[n-1], e) == 0 {
			continue
		}
		t.parsed[n] = e
		n++
	}
	t.kept[len(t.parsed)] = int32(n)
	t.parsed = t.parsed[:n]
	for i := range t.parsed {
		t.parsed[i].next = t.kept[t.parsed[i].next]
	}
}

type match struct {
	index  int
	tokens int32
	shift  int32
}

func (t *trace) adopt(old *trace, m match, moved ast.Relocation, rewrites int) {
	from := old.parsed[m.index]
	base, rewritten := int32(len(t.parsed)), int32(rewrites)-from.rewrite[0]
	for _, e := range old.parsed[m.index:from.next] {
		e.first, e.end, e.horizon = e.first+m.tokens, e.end+m.tokens, e.horizon+m.tokens
		e.next += base - int32(m.index)
		e.start, e.finish, e.root = moved.Mark(e.start), moved.Mark(e.finish), moved.ID(e.root)
		if e.emptyAt != 0 {
			e.emptyAt = uint32(int64(e.emptyAt) + int64(m.shift))
		}
		e.rewrite = [2]int32{e.rewrite[0] + rewritten, e.rewrite[1] + rewritten}
		t.parsed = append(t.parsed, e)
	}
}

func (p *parser) destructure(e ast.Expr) ast.Expr {
	p.forgetFrom(e.Span().Start)
	return p.b.Destructure(e)
}

func (p *parser) forgetFrom(offset uint32) {
	if p.trace == nil {
		return
	}
	all := p.trace.parsed
	for i := len(all) - 1; i >= 0; i-- {
		e := all[i]
		if !e.recorded() {
			continue
		}
		if p.toks[e.first].Start < offset {
			return
		}
		all[i] = parsed{next: e.next}
	}
}

func (p *parser) rewrite(at int, to token.Kind) {
	if p.trace != nil {
		p.trace.rewrites = append(p.trace.rewrites, rewrite{at: int32(at), from: p.toks[at].Kind, to: to})
	}
	p.toks[at].Kind = to
}

type increment struct {
	from   *reuse
	record *trace
}

func (inc *increment) begin(p *parser) {
	if inc.from != nil {
		p.from = inc.from.against(p.toks)
	}
	p.trace = inc.record.start()
}

type reuse struct {
	file *ast.File
	old  *trace
	edit lexer.Edit

	unchanged lexer.Unchanged
	head      int
	tail      int

	prefix    int
	suffixOld int
	suffixNew int
	next      int
	reused    []ast.Relocation
}

func (r *reuse) against(toks []lexer.Token) *reuse {
	old, shift := r.old.tokens, r.edit.Shift()
	r.prefix, r.next = r.head, 0
	for r.prefix < len(old) && r.prefix < len(toks) && old[r.prefix] == toks[r.prefix] && int(toks[r.prefix].End) <= r.edit.Start {
		r.prefix++
	}
	tail := r.tail
	for tail < len(old)-r.prefix && tail < len(toks)-r.prefix {
		o, n := old[len(old)-1-tail], toks[len(toks)-1-tail]
		if o.Kind != n.Kind || o.End-o.Start != n.End-n.Start || int(o.Start) < r.edit.OldEnd || int(n.Start) != int(o.Start)+shift {
			break
		}
		tail++
	}
	r.suffixOld, r.suffixNew = len(old)-tail, len(toks)-tail
	return r
}

func (r *reuse) seek(key parsed) (int, bool) {
	all := r.old.parsed
	lo, step := r.next, 1
	for lo+step < len(all) && byCall(all[lo+step], key) < 0 {
		lo += step
		step *= 2
	}
	hi := min(lo+step+1, len(all))
	i, found := slices.BinarySearchFunc(all[lo:hi], key, byCall)
	r.next = lo + i
	return r.next, found
}

func (r *reuse) find(at int, lead token.Kind, c call, depth int) (match, bool) {
	var m match
	switch {
	case at < r.prefix:
	case at > r.suffixNew:
		m.tokens, m.shift = int32(r.suffixNew-r.suffixOld), int32(r.edit.Shift())
	default:
		return match{}, false
	}
	i, found := r.seek(parsed{first: int32(at) - m.tokens, call: c})
	if !found {
		return match{}, false
	}
	e := r.old.parsed[i]
	if e.lead != lead || at < r.prefix && int(e.horizon) >= r.prefix || depth+int(e.depth) > maxDepth {
		return match{}, false
	}
	m.index = i
	return m, true
}

func (p *parser) incremental() bool { return p.from != nil || p.trace != nil }

func traced[T ast.View[T]](p *parser, c call, parse func(*parser) T) T {
	if p.from != nil {
		if m, ok := p.from.find(p.pos, p.peek(), c, p.depth); ok {
			return graft[T](p, m)
		}
	}
	if p.trace == nil {
		return parse(p)
	}
	at := len(p.trace.parsed)
	p.trace.parsed = append(p.trace.parsed, parsed{})
	first, lead, start, depth, rewrites := p.pos, p.peek(), p.b.Mark(), p.depth, len(p.trace.rewrites)
	horizon, peak, calls := p.horizon, p.peak, p.errorCalls
	p.horizon, p.peak = p.pos, p.depth
	n := parse(p)
	p.see(p.pos)
	e := parsed{next: int32(len(p.trace.parsed))}
	if p.errorCalls == calls && p.pos > first && c.worthGrafting(p.pos-first) {
		e = parsed{
			call:    c,
			lead:    lead,
			first:   int32(first),
			end:     int32(p.pos),
			horizon: int32(p.horizon),
			depth:   int32(p.peak - depth),
			next:    e.next,
			start:   start,
			finish:  p.b.Mark(),
			root:    n.ID(),
			emptyAt: p.raisedEmptyAt(first),
			rewrite: [2]int32{int32(rewrites), int32(len(p.trace.rewrites))},
		}
	}
	p.trace.parsed[at] = e
	p.horizon, p.peak = max(horizon, p.horizon), max(peak, p.peak)
	return n
}

func (p *parser) raisedEmptyAt(first int) uint32 {
	if p.emptyAt < p.toks[first].Start {
		return 0
	}
	return p.emptyAt
}

func graft[T ast.View[T]](p *parser, m match) T {
	e := p.from.old.parsed[m.index]
	n, moved := ast.Graft[T](p.b, ast.Subtree{From: p.from.file, Start: e.start, End: e.finish, Root: e.root, Shift: m.shift})
	rewrites := 0
	if p.trace != nil {
		rewrites = len(p.trace.rewrites)
	}
	for _, r := range p.from.old.rewrites[e.rewrite[0]:e.rewrite[1]] {
		p.rewrite(int(r.at+m.tokens), r.to)
	}
	p.pos = int(e.end + m.tokens)
	p.prevEnd = p.toks[p.pos-1].End
	if e.emptyAt != 0 {
		p.emptyAt = max(p.emptyAt, uint32(int64(e.emptyAt)+int64(m.shift)))
	}
	p.see(int(e.horizon + m.tokens))
	p.peak = max(p.peak, p.depth+int(e.depth))
	p.from.next = int(e.next)
	p.from.reused = append(p.from.reused, moved)
	if p.trace != nil {
		p.trace.adopt(p.from.old, m, moved, rewrites)
	}
	return n
}

type Document struct {
	in                  input
	file                *ast.File
	syntax, spareSyntax lexer.Syntax
	trace, spare        trace
	reused              []ast.Relocation
}

func NewDocument(src string, version token.Version, mode lexer.Mode) (*Document, error) {
	d := &Document{in: input{src, version, mode}}
	d.syntax = lexer.Syntax{}.Lex(src, version, mode)
	toks := make([]lexer.Token, 0, len(d.syntax.Tokens))
	file, err := takeWorkspace().parse(d.in, d.syntax.Tokens, toks, &increment{record: &d.trace})
	if err != nil {
		return nil, err
	}
	d.file = file
	return d, nil
}

func (d *Document) File() *ast.File { return d.file }

func (d *Document) Reused() []ast.Relocation { return d.reused }

func (d *Document) Update(src string) (*ast.File, error) {
	return d.apply(src, lexer.Diff(d.in.src, src))
}

func (d *Document) Replace(start, end int, text string) (*ast.File, error) {
	old := d.in.src
	if start < 0 || start > end || end > len(old) {
		return nil, fmt.Errorf(errReplaceOutside, start, end, len(old))
	}
	return d.apply(old[:start]+text+old[end:], lexer.Edit{Start: start, OldEnd: end, NewEnd: start + len(text)})
}

func (d *Document) apply(src string, edit lexer.Edit) (*ast.File, error) {
	in := input{src, d.in.version, d.in.mode}
	syntax, unchanged := d.spareSyntax.Relex(d.syntax, edit, src, in.version, in.mode)
	from := &reuse{file: d.file, old: &d.trace, edit: edit, unchanged: unchanged, reused: d.reused[:0]}
	inc := &increment{from: from, record: &d.spare}
	file, err := takeWorkspace().parse(in, syntax.Tokens, d.spare.tokens[:0], inc)
	if err != nil {
		return nil, err
	}
	previous := d.file
	d.in, d.file, d.reused = in, file, inc.from.reused
	d.syntax, d.spareSyntax = syntax, d.syntax
	d.trace, d.spare = d.spare, d.trace
	if err := previous.Close(); err != nil {
		return nil, fmt.Errorf(errUpdating, len(src), err)
	}
	return file, nil
}

func (d *Document) Close() error { return d.file.Close() }
