package main

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	space        = string(rune(token.CharSpace))
	newline      = string(rune(token.CharNewline))
	indent       = space + space + space + space
	listSep      = string(rune(token.CharComma)) + space
	statementEnd = string(rune(token.CharSemicolon))
	emptyBody    = space + openBrace + closeBrace
	openBrace    = string(rune(token.CharLeftBrace))
	closeBrace   = string(rune(token.CharRightBrace))
	openParen    = string(rune(token.CharLeftParen))
	closeParen   = string(rune(token.CharRightParen))
	typeSep      = string(rune(token.CharColon)) + space
	assign       = space + string(rune(token.CharEquals)) + space
	nsSep        = string(rune(token.CharBackslash))
	variable     = string(rune(token.CharDollar))
	ampersand    = string(rune(token.CharAmpersand))
	docOpen      = token.TextDocCommentStart + newline
	docLine      = space + asterisk + space + string(rune(token.CharAt))
	asterisk     = string(rune(token.CharAsterisk))
	docClose     = space + token.TextBlockCommentEnd + newline
	fileStart    = token.TextOpenTag + newline
)

type role uint8

const (
	roleHead role = iota
	roleParam
	roleOut
	roleReturn
	roleTail
)

type tag struct {
	role    role
	index   int
	name    string
	text    string
	dropped bool
}

type param struct {
	name     string
	text     string
	variadic bool
}

type callable struct {
	name   string
	head   string
	params []param
	tail   string
	tags   []tag
	base   codex.Member
}

type member struct {
	kind symbols.MemberKind
	name string
	text string
	tags []tag
}

type class struct {
	header  string
	tags    []tag
	members []member
	methods []callable
}

type decl struct {
	namespace string
	uses      []string
	key       string
	group     string
	class     *class
	fn        *callable
	other     *member
}

func (t *tag) String() string { return t.name + space + t.text }

type tagSpan struct {
	start, end int
	tag        *tag
}

type printer struct {
	b     strings.Builder
	spans []tagSpan
}

func (p *printer) file(decls []*decl) {
	p.b.WriteString(fileStart)
	var prev *decl
	for _, d := range decls {
		if prev == nil || d.namespace != prev.namespace || !slices.Equal(d.uses, prev.uses) {
			if prev != nil {
				p.b.WriteString(closeBrace + newline)
			}
			p.open(d)
		}
		p.decl(d)
		prev = d
	}
	if prev != nil {
		p.b.WriteString(closeBrace + newline)
	}
}

func (p *printer) open(d *decl) {
	p.b.WriteString(newline + token.TextNamespace + space)
	if d.namespace != token.TextNone {
		p.b.WriteString(d.namespace + space)
	}
	p.b.WriteString(openBrace + newline)
	for _, u := range d.uses {
		p.b.WriteString(u + newline)
	}
}

func (p *printer) decl(d *decl) {
	p.b.WriteString(newline)
	switch {
	case d.class != nil:
		p.class(d.class)
	case d.fn != nil:
		p.callable(token.TextNone, d.fn)
	default:
		p.member(token.TextNone, d.other)
	}
}

func (p *printer) class(c *class) {
	p.docs(token.TextNone, c.tags, nil)
	p.b.WriteString(c.header + newline + openBrace + newline)
	for i := range c.members {
		p.member(indent, &c.members[i])
	}
	for i := range c.methods {
		p.callable(indent, &c.methods[i])
	}
	p.b.WriteString(closeBrace + newline)
}

func (p *printer) member(prefix string, m *member) {
	p.docs(prefix, m.tags, nil)
	p.b.WriteString(prefix + m.text + newline)
}

func (p *printer) callable(prefix string, c *callable) {
	p.docs(prefix, c.tags, c.params)
	p.b.WriteString(prefix + c.head + openParen)
	for i, param := range c.params {
		if i > 0 {
			p.b.WriteString(listSep)
		}
		p.b.WriteString(param.text)
	}
	p.b.WriteString(closeParen + c.tail + newline)
}

func (p *printer) docs(prefix string, tags []tag, params []param) {
	order := make([]*tag, 0, len(tags))
	for i := range tags {
		if !tags[i].dropped {
			order = append(order, &tags[i])
		}
	}
	if len(order) == 0 {
		return
	}
	slices.SortStableFunc(order, func(a, b *tag) int {
		return cmp.Or(cmp.Compare(a.role, b.role), cmp.Compare(a.index, b.index))
	})
	p.b.WriteString(prefix + docOpen)
	for _, t := range order {
		start := p.b.Len()
		p.b.WriteString(prefix + docLine + t.name)
		if t.text != token.TextNone {
			p.b.WriteString(space + t.text)
		}
		if t.role == roleParam || t.role == roleOut {
			p.b.WriteString(space + variable + params[t.index].name)
		}
		p.spans = append(p.spans, tagSpan{start: start, end: p.b.Len(), tag: t})
		p.b.WriteString(newline)
	}
	p.b.WriteString(prefix + docClose)
}

func (p *printer) tagAt(offset int) (*tag, bool) {
	i, found := slices.BinarySearchFunc(p.spans, offset, func(s tagSpan, at int) int {
		switch {
		case at < s.start:
			return 1
		case at >= s.end:
			return -1
		}
		return 0
	})
	if !found {
		return nil, false
	}
	return p.spans[i].tag, true
}
