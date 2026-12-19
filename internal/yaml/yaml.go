package yaml

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	comment        = '#'
	seqMark        = '-'
	keyEnd         = ':'
	singleQuote    = '\''
	doubleQuote    = '"'
	flowSeqOpen    = '['
	flowSeqClose   = ']'
	flowMapOpen    = '{'
	flowMapClose   = '}'
	flowSep        = ','
	escape         = '\\'
	tagMark        = '!'
	literal        = "|"
	folded         = ">"
	nullMark       = "~"
	docStart       = "---"
	space          = " "
	blank          = " \t"
	carriageReturn = "\r"
	escapedQuote   = "''"
	quoteText      = "'"
)

type Kind uint8

const (
	Null Kind = iota
	Plain
	Quoted
	Map
	Seq
	Opaque
)

type Node struct {
	Kind  Kind
	Text  string
	Items []Item
}

type Item struct {
	Key   string
	Value Node
}

func (n Node) Get(key string) (Node, bool) {
	for _, it := range n.Items {
		if it.Key == key {
			return it.Value, true
		}
	}
	return Node{}, false
}

type textLine struct {
	indent int
	text   string
}

type parser struct {
	lines []textLine
	at    int
}

func Parse(src string) Node {
	p := parser{lines: make([]textLine, 0, strings.Count(src, token.TextNewline)+1)}
	for raw := range strings.SplitSeq(src, token.TextNewline) {
		raw = strings.TrimRight(raw, carriageReturn)
		text := strings.TrimLeft(raw, space)
		if text == token.TextNone || text[0] == comment || text == docStart {
			continue
		}
		p.lines = append(p.lines, textLine{len(raw) - len(text), raw[len(raw)-len(text):]})
	}
	if len(p.lines) == 0 {
		return Node{}
	}
	return p.block(p.lines[0].indent)
}

func (p *parser) block(indent int) Node {
	if p.at < len(p.lines) && isSeqItem(p.lines[p.at].text) {
		return p.sequence(indent)
	}
	return p.mapping(indent)
}

func isSeqItem(text string) bool {
	return text[0] == seqMark && (len(text) == 1 || text[1] == space[0])
}

func (p *parser) sequence(indent int) Node {
	size := p.siblings(indent)
	n := Node{Kind: Seq, Items: make([]Item, 0, size)}
	for p.at < len(p.lines) && p.lines[p.at].indent == indent && isSeqItem(p.lines[p.at].text) {
		line := p.lines[p.at]
		rest := strings.TrimLeft(line.text[1:], blank)
		if rest == token.TextNone {
			p.at++
			n.Items = append(n.Items, Item{Value: p.child(indent)})
			continue
		}
		if _, _, keyed := splitKey(rest); !keyed && !isSeqItem(rest) {
			p.at++
			n.Items = append(n.Items, Item{Value: p.inline(stripComment(rest), indent)})
			continue
		}
		p.lines[p.at] = textLine{indent + len(line.text) - len(rest), rest}
		n.Items = append(n.Items, Item{Value: p.block(p.lines[p.at].indent)})
	}
	return n
}

func (p *parser) mapping(indent int) Node {
	size := p.siblings(indent)
	n := Node{Kind: Map, Items: make([]Item, 0, size)}
	for p.at < len(p.lines) && p.lines[p.at].indent == indent {
		key, value, ok := splitKey(p.lines[p.at].text)
		if !ok {
			p.at++
			p.skipDeeper(indent)
			continue
		}
		p.at++
		switch {
		case value == token.TextNone:
			n.Items = append(n.Items, Item{Key: key, Value: p.child(indent)})
		case value == literal || value == folded || strings.HasPrefix(value, literal) || strings.HasPrefix(value, folded):
			p.skipDeeper(indent)
			n.Items = append(n.Items, Item{Key: key, Value: Node{Kind: Quoted}})
		default:
			n.Items = append(n.Items, Item{Key: key, Value: p.inline(value, indent)})
		}
	}
	return n
}

func (p *parser) siblings(indent int) int {
	n := 0
	for _, l := range p.lines[p.at:] {
		if l.indent < indent {
			break
		}
		if l.indent == indent {
			n++
		}
	}
	return n
}

func (p *parser) child(indent int) Node {
	if p.at >= len(p.lines) {
		return Node{}
	}
	next := p.lines[p.at]
	if next.indent > indent || next.indent == indent && isSeqItem(next.text) {
		return p.block(next.indent)
	}
	return Node{}
}

func (p *parser) skipDeeper(indent int) {
	for p.at < len(p.lines) && p.lines[p.at].indent > indent {
		p.at++
	}
}

func (p *parser) inline(value string, indent int) Node {
	if value[0] == flowSeqOpen || value[0] == flowMapOpen {
		for !balanced(value) && p.at < len(p.lines) && p.lines[p.at].indent > indent {
			value += space + p.lines[p.at].text
			p.at++
		}
		n, _ := flow(value)
		return n
	}
	p.skipDeeper(indent)
	return scalarNode(value)
}

func balanced(s string) bool {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case flowSeqOpen, flowMapOpen:
			depth++
		case flowSeqClose, flowMapClose:
			depth--
		case singleQuote, doubleQuote:
			i += quotedEnd(s[i:])
		}
	}
	return depth <= 0
}

func quotedEnd(s string) int {
	quote := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case quote == doubleQuote && s[i] == escape:
			i++
		case s[i] == quote && quote == singleQuote && i+1 < len(s) && s[i+1] == singleQuote:
			i++
		case s[i] == quote:
			return i
		}
	}
	return len(s) - 1
}

func flow(s string) (Node, string) {
	s = strings.TrimLeft(s, blank)
	if s == token.TextNone {
		return Node{}, s
	}
	open := s[0]
	if open != flowSeqOpen && open != flowMapOpen {
		end := flowScalarEnd(s)
		return scalarNode(strings.TrimSpace(s[:end])), s[end:]
	}
	n := Node{Kind: Seq}
	if open == flowMapOpen {
		n.Kind = Map
	}
	rest := s[1:]
	for {
		rest = strings.TrimLeft(rest, blank)
		if rest == token.TextNone {
			return n, rest
		}
		if rest[0] == flowSeqClose || rest[0] == flowMapClose {
			return n, rest[1:]
		}
		if rest[0] == flowSep {
			rest = rest[1:]
			continue
		}
		var item Item
		if n.Kind == Map {
			colon := flowScalarEnd(rest)
			if colon >= len(rest) || rest[colon] != keyEnd {
				return Node{Kind: Opaque}, token.TextNone
			}
			item.Key = unquote(strings.TrimSpace(rest[:colon]))
			rest = rest[colon+1:]
		}
		item.Value, rest = flow(rest)
		n.Items = append(n.Items, item)
	}
}

func flowScalarEnd(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case singleQuote, doubleQuote:
			i += quotedEnd(s[i:])
		case flowSep, flowSeqClose, flowMapClose:
			return i
		case keyEnd:
			if i+1 == len(s) || strings.IndexByte(blank, s[i+1]) >= 0 {
				return i
			}
		}
	}
	return len(s)
}

func splitKey(text string) (string, string, bool) {
	at := 0
	if text[0] == flowSeqOpen || text[0] == flowMapOpen {
		return token.TextNone, token.TextNone, false
	}
	if text[0] == singleQuote || text[0] == doubleQuote {
		at = quotedEnd(text) + 1
	}
	for i := at; i < len(text); i++ {
		if text[i] != keyEnd || i+1 < len(text) && strings.IndexByte(blank, text[i+1]) < 0 {
			continue
		}
		return unquote(strings.TrimSpace(text[:i])), stripComment(strings.TrimSpace(text[i+1:])), true
	}
	return token.TextNone, token.TextNone, false
}

func stripComment(value string) string {
	if value == token.TextNone || value[0] == comment {
		return token.TextNone
	}
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case singleQuote, doubleQuote:
			if i == 0 {
				i += quotedEnd(value)
			}
		case comment:
			if strings.IndexByte(blank, value[i-1]) >= 0 {
				return strings.TrimSpace(value[:i])
			}
		}
	}
	return value
}

func scalarNode(value string) Node {
	switch {
	case value == token.TextNone || value == nullMark:
		return Node{}
	case value[0] == tagMark:
		return Node{Kind: Opaque}
	case value[0] == singleQuote || value[0] == doubleQuote:
		return Node{Kind: Quoted, Text: unquote(value)}
	}
	return Node{Kind: Plain, Text: value}
}

func unquote(s string) string {
	if s == token.TextNone {
		return s
	}
	switch s[0] {
	case singleQuote:
		return strings.ReplaceAll(s[1:quotedEnd(s)], escapedQuote, quoteText)
	case doubleQuote:
		return unescapeDouble(s[1:quotedEnd(s)])
	}
	return s
}

func unescapeDouble(s string) string {
	if strings.IndexByte(s, escape) < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == escape && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
