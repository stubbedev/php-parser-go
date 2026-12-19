package phpdoc

import "github.com/stubbedev/php-parser-go/token"

func (p *parser) noGrammar(*Tag) {}

func (p *parser) required() Type { return p.typeOf(p.typ()) }

func (p *parser) typeTag(t *Tag) { t.Type = p.required() }

func (p *parser) variable(t *Tag) {
	if !p.failed && p.at(tokVariable) {
		t.Variable = p.advance().span
	}
}

func (p *parser) varTag(t *Tag) {
	t.Type = p.required()
	p.variable(t)
}

func (p *parser) paramTag(t *Tag) {
	if !p.at(tokVariable) && !p.at(tokAmp) && !p.at(tokEllipsis) {
		if t.Type = p.required(); p.failed {
			return
		}
	}
	if p.accept(tokAmp) {
		t.Flags |= TagByRef
	}
	if p.accept(tokEllipsis) {
		t.Flags |= TagVariadic
	}
	p.variable(t)
}

func (p *parser) ident(t *Tag) bool {
	if !p.at(tokIdent) {
		p.fail(descName)
		return false
	}
	t.Ident = p.advance().span
	return true
}

func (p *parser) templateTag(t *Tag) {
	if !p.ident(t) {
		return
	}
	if p.word(wordOf) || p.word(token.TextAs) {
		p.advance()
		if t.Bound = p.required(); p.failed {
			return
		}
	}
	if p.accept(tokEquals) {
		t.Default = p.required()
	}
}

func (p *parser) typeAliasTag(t *Tag) {
	if !p.ident(t) {
		return
	}
	p.accept(tokEquals)
	t.Type = p.required()
}

func (p *parser) importTypeTag(t *Tag) {
	if !p.ident(t) {
		return
	}
	if !p.word(token.TextFrom) {
		p.fail(token.TextFrom)
		return
	}
	p.advance()
	if t.From = p.required(); p.failed || !p.word(token.TextAs) {
		return
	}
	p.advance()
	if p.at(tokIdent) {
		t.Alias = p.advance().span
	}
}

func (p *parser) assertTag(t *Tag) {
	if p.accept(tokBang) {
		t.Flags |= TagNegated
	}
	if p.accept(tokEquals) {
		t.Flags |= TagEquality
	}
	if t.Type = p.required(); p.failed || !p.at(tokVariable) {
		return
	}
	t.Variable = p.advance().span
	for c := p.cur(); c.kind != tokEnd && !c.space; c = p.cur() {
		t.Variable.End = p.advance().span.End
	}
}

func (p *parser) methodTag(t *Tag) {
	var static tok
	if next := p.peekAt(1); p.word(token.TextStatic) && (next.kind != tokLeftParen || next.space) {
		static = p.advance()
		t.Flags |= TagStatic
	}
	ret := p.typ()
	if p.failed {
		return
	}
	switch kind := p.d.nodes[ret].kind; {
	case p.at(tokIdent):
		t.Ident = p.advance().span
	case kind == KindName || kind == KindKeyword:
		t.Ident, ret = p.d.nodes[ret].span, 0
		if t.Flags&TagStatic != 0 {
			ret = p.leaf(KindKeyword, static)
			t.Flags &^= TagStatic
		}
	default:
		p.fail(descMethodName)
		return
	}
	if p.attached(tokLess) {
		p.skipBalanced(tokLess, tokGreater)
	}
	if !p.expect(tokLeftParen) {
		return
	}
	mark := len(p.stack)
	if !p.list(tokRightParen, (*parser).methodParam) {
		return
	}
	t.Type = p.typeOf(p.withList(node{kind: KindCallable, b: ret, span: p.spanFrom(t.Ident.Start)}, mark))
}

func (p *parser) methodParam() TypeID {
	id := p.param()
	if p.failed || p.d.nodes[id].flags&flagOptional == 0 {
		return id
	}
	depth := 0
	for c := p.cur(); c.kind != tokEnd; c = p.cur() {
		switch c.kind {
		case tokLeftParen, tokLeftBracket, tokLeftBrace:
			depth++
		case tokRightParen, tokRightBracket, tokRightBrace:
			if depth == 0 {
				return id
			}
			depth--
		case tokComma:
			if depth == 0 {
				return id
			}
		}
		p.advance()
	}
	return id
}

func (p *parser) skipBalanced(open, close tokKind) {
	depth := 0
	for c := p.cur(); c.kind != tokEnd; c = p.cur() {
		p.advance()
		switch c.kind {
		case open:
			depth++
		case close:
			if depth--; depth == 0 {
				return
			}
		}
	}
}
