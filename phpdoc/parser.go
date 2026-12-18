package phpdoc

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
)

type parser struct {
	d      *Doc
	toks   []tok
	pos    int
	failed bool
	stack  []TypeID
	lower  []byte
}

func lookupTag(name string) (tagName, Prefix) {
	for prefix := Psalm; prefix < numPrefixes; prefix++ {
		if rest, ok := strings.CutPrefix(name, prefixTexts[prefix]); ok {
			if tn, ok := tagNames[rest]; ok {
				return tn, prefix
			}
		}
	}
	return tagNames[name], NoPrefix
}

func (p *parser) tag(t *Tag) {
	s := scanner{src: p.d.src, at: int(t.Span.Start) + 1, end: int(t.Span.End)}
	s.ident()
	t.Name = ast.Span{Start: t.Span.Start + 1, End: uint32(s.at)}
	var name tagName
	name, t.Prefix = lookupTag(t.Name.Text(p.d.src))
	t.Kind, t.Variance = name.kind, name.variance
	p.toks, p.pos, p.failed, p.stack = p.toks[:0], 0, false, p.stack[:0]
	for {
		next := s.next()
		p.toks = append(p.toks, next)
		if next.kind == tokEnd {
			break
		}
	}
	tagSpecs[t.Kind].grammar(p, t)
	if rest := p.cur(); rest.kind != tokEnd {
		t.Description = ast.Span{Start: rest.span.Start, End: t.Span.End}
	}
}

func (p *parser) cur() tok { return p.toks[p.pos] }

func (p *parser) peekAt(n int) tok { return p.toks[min(p.pos+n, len(p.toks)-1)] }

func (p *parser) at(k tokKind) bool { return p.cur().kind == k }

func (p *parser) attached(k tokKind) bool {
	c := p.cur()
	return c.kind == k && !c.space
}

func (p *parser) advance() tok {
	t := p.cur()
	if t.kind != tokEnd {
		p.pos++
	}
	return t
}

func (p *parser) accept(k tokKind) bool {
	if !p.at(k) {
		return false
	}
	p.advance()
	return true
}

func (p *parser) word(w string) bool {
	c := p.cur()
	return c.kind == tokIdent && strings.EqualFold(c.span.Text(p.d.src), w)
}

func (p *parser) expect(k tokKind) bool {
	if p.accept(k) {
		return true
	}
	p.fail(strconv.Quote(tokTexts[k]))
	return false
}

func (p *parser) fail(expected string) {
	found := msgEndOfTag
	if c := p.cur(); c.kind != tokEnd {
		found = strconv.Quote(c.span.Text(p.d.src))
	}
	p.report(fmt.Sprintf(msgExpected, expected, found))
}

func (p *parser) report(message string) {
	if p.failed {
		return
	}
	p.failed = true
	p.d.Errors = append(p.d.Errors, ast.Error{Span: p.cur().span, Message: message})
}

func (p *parser) end() uint32 { return p.toks[max(p.pos-1, 0)].span.End }

func (p *parser) spanFrom(start uint32) ast.Span { return ast.Span{Start: start, End: p.end()} }

func (p *parser) add(n node) TypeID {
	p.d.nodes = append(p.d.nodes, n)
	return TypeID(len(p.d.nodes) - 1)
}

func (p *parser) leaf(kind TypeKind, t tok) TypeID { return p.add(node{kind: kind, span: t.span}) }

func (p *parser) withList(n node, mark int) TypeID {
	items := p.stack[mark:]
	n.list, n.count = uint32(len(p.d.lists)), uint32(len(items))
	p.d.lists = append(p.d.lists, items...)
	p.stack = p.stack[:mark]
	return p.add(n)
}

func (p *parser) start(id TypeID) uint32 { return p.d.nodes[id].span.Start }

func (p *parser) typeOf(id TypeID) Type { return Type{p.d, id} }

func (p *parser) typ() TypeID {
	t := p.union()
	if p.failed || !p.exactly(wordIs) {
		return t
	}
	pos, nodes, lists, errs := p.pos, len(p.d.nodes), len(p.d.lists), len(p.d.Errors)
	if c := p.conditional(t); !p.failed {
		return c
	}
	p.pos, p.d.nodes, p.d.lists, p.d.Errors, p.failed = pos, p.d.nodes[:nodes], p.d.lists[:lists], p.d.Errors[:errs], false
	return t
}

func (p *parser) exactly(w string) bool {
	c := p.cur()
	return c.kind == tokIdent && c.span.Text(p.d.src) == w
}

func (p *parser) conditional(subject TypeID) TypeID {
	p.advance()
	var flags flag
	if p.exactly(wordNot) {
		p.advance()
		flags = flagNegated
	}
	target := p.union()
	if p.failed || !p.expect(tokQuestion) {
		return 0
	}
	then := p.typ()
	if p.failed || !p.expect(tokColon) {
		return 0
	}
	els := p.typ()
	if p.failed {
		return 0
	}
	mark := len(p.stack)
	p.stack = append(p.stack, subject, target, then, els)
	return p.withList(node{kind: KindConditional, flags: flags, span: p.spanFrom(p.start(subject))}, mark)
}

func (p *parser) byRefFollows() bool {
	next := p.peekAt(1).kind
	return p.at(tokAmp) && (next == tokVariable || next == tokEllipsis)
}

func (p *parser) union() TypeID {
	first := p.postfixed()
	op := p.cur().kind
	if p.failed || op != tokPipe && op != tokAmp || p.byRefFollows() {
		return first
	}
	kind := KindUnion
	if op == tokAmp {
		kind = KindIntersection
	}
	mark := len(p.stack)
	p.stack = append(p.stack, first)
	for p.at(op) && !p.byRefFollows() {
		p.advance()
		next := p.postfixed()
		if p.failed {
			p.stack = p.stack[:mark]
			return 0
		}
		p.stack = append(p.stack, next)
	}
	if (p.at(tokPipe) || p.at(tokAmp)) && !p.byRefFollows() {
		p.stack = p.stack[:mark]
		p.report(msgMixedOperators)
		return 0
	}
	return p.withList(node{kind: kind, span: p.spanFrom(p.start(first))}, mark)
}

func (p *parser) postfixed() TypeID {
	t := p.atomic()
	for !p.failed && p.attached(tokLeftBracket) {
		p.advance()
		if p.accept(tokRightBracket) {
			t = p.add(node{kind: KindArray, a: t, span: p.spanFrom(p.start(t))})
			continue
		}
		key := p.typ()
		if p.failed || !p.expect(tokRightBracket) {
			return 0
		}
		t = p.add(node{kind: KindOffset, a: t, b: key, span: p.spanFrom(p.start(t))})
	}
	return t
}

var literalKinds = [...]TypeKind{tokVariable: KindVariable, tokInt: KindInt, tokFloat: KindFloat, tokString: KindString, tokStar: KindWildcard}

func (p *parser) atomic() TypeID {
	c := p.cur()
	switch c.kind {
	case tokQuestion:
		p.advance()
		inner := p.postfixed()
		if p.failed {
			return 0
		}
		return p.add(node{kind: KindNullable, a: inner, span: p.spanFrom(c.span.Start)})
	case tokLeftParen:
		p.advance()
		inner := p.typ()
		if p.failed || !p.expect(tokRightParen) {
			return 0
		}
		return inner
	case tokVariable, tokInt, tokFloat, tokString, tokStar:
		p.advance()
		return p.leaf(literalKinds[c.kind], c)
	case tokIdent:
		return p.named()
	}
	p.fail(descType)
	return 0
}

func (p *parser) isKeyword(words map[string]struct{}, t tok) bool {
	return isWordIn(words, t.span.Text(p.d.src), &p.lower)
}

func (p *parser) nameKind(t tok) TypeKind {
	if p.isKeyword(keywords, t) {
		return KindKeyword
	}
	return KindName
}

func (p *parser) named() TypeID {
	c := p.advance()
	if p.attached(tokDoubleColon) {
		return p.constFetch(c)
	}
	if p.attached(tokStar) {
		p.advance()
		name := p.add(node{kind: KindConstName, span: p.spanFrom(c.span.Start)})
		return p.add(node{kind: KindConstFetch, b: name, span: p.spanFrom(c.span.Start)})
	}
	base := p.leaf(p.nameKind(c), c)
	switch {
	case p.attached(tokLess):
		return p.generic(base)
	case p.attached(tokLeftBrace) && p.isKeyword(shapeKeywords, c):
		return p.shape(base)
	case p.attached(tokLeftParen) && p.isKeyword(callableKeywords, c):
		return p.callable(base)
	}
	return base
}

func (p *parser) list(end tokKind, item func(*parser) TypeID) bool {
	mark := len(p.stack)
	for !p.at(end) && !p.at(tokEnd) {
		id := item(p)
		if p.failed {
			p.stack = p.stack[:mark]
			return false
		}
		p.stack = append(p.stack, id)
		if !p.accept(tokComma) {
			break
		}
	}
	if !p.expect(end) {
		p.stack = p.stack[:mark]
		return false
	}
	return true
}

func (p *parser) generic(base TypeID) TypeID {
	p.advance()
	mark := len(p.stack)
	if !p.list(tokGreater, (*parser).genericArg) {
		return 0
	}
	return p.withList(node{kind: KindGeneric, a: base, span: p.spanFrom(p.start(base))}, mark)
}

func (p *parser) genericArg() TypeID {
	c, next := p.cur(), p.peekAt(1)
	variance := Invariant
	switch {
	case next.kind == tokComma || next.kind == tokGreater || !next.space:
	case p.word(wordCovariant):
		variance = Covariant
	case p.word(wordContravariant):
		variance = Contravariant
	}
	if variance == Invariant {
		return p.typ()
	}
	p.advance()
	inner := p.typ()
	if p.failed {
		return 0
	}
	return p.add(node{kind: KindVariance, variance: variance, a: inner, span: p.spanFrom(c.span.Start)})
}

func (p *parser) shape(base TypeID) TypeID {
	p.advance()
	mark := len(p.stack)
	if !p.list(tokRightBrace, (*parser).shapeItem) {
		return 0
	}
	var flags flag
	if n := len(p.stack); n > mark && p.d.nodes[p.stack[n-1]].kind == KindShapeRest {
		flags = flagUnsealed
	}
	return p.withList(node{kind: KindShape, flags: flags, a: base, span: p.spanFrom(p.start(base))}, mark)
}

var keyKindsByTok = [...]TypeKind{tokIdent: KindKey, tokInt: KindInt, tokString: KindString}

func (p *parser) shapeItem() TypeID {
	c := p.cur()
	if c.kind == tokEllipsis {
		return p.shapeRest()
	}
	var n node
	if c.kind == tokIdent || c.kind == tokInt || c.kind == tokString {
		next := p.peekAt(1).kind
		if next == tokColon || next == tokQuestion && p.peekAt(2).kind == tokColon {
			p.advance()
			n.a = p.leaf(keyKindsByTok[c.kind], c)
			if p.accept(tokQuestion) {
				n.flags = flagOptional
			}
			p.advance()
		}
	}
	n.b = p.typ()
	if p.failed {
		return 0
	}
	n.kind, n.span = KindShapeItem, p.spanFrom(c.span.Start)
	return p.add(n)
}

func (p *parser) shapeRest() TypeID {
	start := p.advance().span.Start
	mark := len(p.stack)
	if p.attached(tokLess) {
		p.advance()
		if !p.list(tokGreater, (*parser).typ) {
			return 0
		}
	}
	return p.withList(node{kind: KindShapeRest, span: p.spanFrom(start)}, mark)
}

func (p *parser) callable(base TypeID) TypeID {
	p.advance()
	mark := len(p.stack)
	if !p.list(tokRightParen, (*parser).param) {
		return 0
	}
	var ret TypeID
	if p.accept(tokColon) {
		if ret = p.postfixed(); p.failed {
			p.stack = p.stack[:mark]
			return 0
		}
	}
	return p.withList(node{kind: KindCallable, a: base, b: ret, span: p.spanFrom(p.start(base))}, mark)
}

func (p *parser) param() TypeID {
	start := p.cur().span.Start
	var n node
	if p.at(tokEllipsis) && p.peekAt(1).kind != tokVariable {
		p.advance()
		n.flags |= flagVariadic
	}
	if !p.at(tokAmp) && !p.at(tokEllipsis) && !p.at(tokVariable) {
		if n.a = p.typ(); p.failed {
			return 0
		}
	}
	if p.accept(tokAmp) {
		n.flags |= flagByRef
	}
	if p.accept(tokEllipsis) {
		n.flags |= flagVariadic
	}
	if p.at(tokVariable) {
		n.b = p.leaf(KindVariable, p.advance())
	}
	if p.accept(tokEquals) {
		n.flags |= flagOptional
	}
	n.kind, n.span = KindParam, p.spanFrom(start)
	return p.add(n)
}

func (p *parser) constFetch(class tok) TypeID {
	classID := p.leaf(p.nameKind(class), class)
	p.advance()
	start := p.cur().span.Start
	switch {
	case p.at(tokIdent):
		p.advance()
		if p.attached(tokStar) {
			p.advance()
		}
	case p.at(tokStar):
		p.advance()
	default:
		p.fail(descConstant)
		return 0
	}
	name := p.add(node{kind: KindConstName, span: p.spanFrom(start)})
	return p.add(node{kind: KindConstFetch, a: classID, b: name, span: p.spanFrom(class.span.Start)})
}
