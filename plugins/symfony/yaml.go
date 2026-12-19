package symfony

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	yamlComment      = '#'
	yamlSeqMark      = '-'
	yamlKeyEnd       = ':'
	yamlSingleQuote  = '\''
	yamlDoubleQuote  = '"'
	yamlFlowSeqOpen  = '['
	yamlFlowSeqClose = ']'
	yamlFlowMapOpen  = '{'
	yamlFlowMapClose = '}'
	yamlFlowSep      = ','
	yamlEscape       = '\\'
	yamlTagMark      = '!'
	yamlLiteral      = "|"
	yamlFolded       = ">"
	yamlNullMark     = "~"
	yamlDocStart     = "---"
	yamlSpace        = " "
	yamlBlank        = " \t"
	yamlLines        = "\n"
	yamlCR           = "\r"
	yamlEscapedQuote = "''"
	yamlQuote        = "'"
	serviceRef       = "@"
	keyParameters    = "parameters"
	keyServices      = "services"
	keyResource      = "resource"
	keyClass         = "class"
	keyAlias         = "alias"
	keyAbstract      = "abstract"
	keyTags          = "tags"
	keyName          = "name"
	keyPrefix        = "_"
	namespaceEnd     = `\`
)

type yamlKind uint8

const (
	yamlNull yamlKind = iota
	yamlPlain
	yamlQuoted
	yamlMap
	yamlSeq
	yamlOpaque
)

type yamlNode struct {
	kind   yamlKind
	text   string
	keys   []string
	values []yamlNode
}

func (n yamlNode) get(key string) (yamlNode, bool) {
	for i, k := range n.keys {
		if k == key {
			return n.values[i], true
		}
	}
	return yamlNode{}, false
}

type yamlLine struct {
	indent int
	text   string
}

type yamlParser struct {
	lines []yamlLine
	at    int
}

func parseYAML(src string) yamlNode {
	p := yamlParser{}
	for raw := range strings.SplitSeq(src, yamlLines) {
		raw = strings.TrimRight(raw, yamlCR)
		text := strings.TrimLeft(raw, yamlSpace)
		if text == token.TextNone || text[0] == yamlComment || text == yamlDocStart {
			continue
		}
		p.lines = append(p.lines, yamlLine{len(raw) - len(text), raw[len(raw)-len(text):]})
	}
	if len(p.lines) == 0 {
		return yamlNode{}
	}
	return p.block(p.lines[0].indent)
}

func (p *yamlParser) block(indent int) yamlNode {
	if p.at < len(p.lines) && isSeqItem(p.lines[p.at].text) {
		return p.sequence(indent)
	}
	return p.mapping(indent)
}

func isSeqItem(text string) bool {
	return text[0] == yamlSeqMark && (len(text) == 1 || text[1] == yamlSpace[0])
}

func (p *yamlParser) sequence(indent int) yamlNode {
	n := yamlNode{kind: yamlSeq}
	for p.at < len(p.lines) && p.lines[p.at].indent == indent && isSeqItem(p.lines[p.at].text) {
		line := p.lines[p.at]
		rest := strings.TrimLeft(line.text[1:], yamlBlank)
		if rest == token.TextNone {
			p.at++
			n.values = append(n.values, p.child(indent))
			continue
		}
		if _, _, keyed := splitKey(rest); !keyed && !isSeqItem(rest) {
			p.at++
			n.values = append(n.values, p.inline(stripComment(rest), indent))
			continue
		}
		p.lines[p.at] = yamlLine{indent + len(line.text) - len(rest), rest}
		n.values = append(n.values, p.block(p.lines[p.at].indent))
	}
	return n
}

func (p *yamlParser) mapping(indent int) yamlNode {
	n := yamlNode{kind: yamlMap}
	for p.at < len(p.lines) && p.lines[p.at].indent == indent {
		key, value, ok := splitKey(p.lines[p.at].text)
		if !ok {
			p.at++
			p.skipDeeper(indent)
			continue
		}
		p.at++
		n.keys = append(n.keys, key)
		switch {
		case value == token.TextNone:
			n.values = append(n.values, p.child(indent))
		case value == yamlLiteral || value == yamlFolded || strings.HasPrefix(value, yamlLiteral) || strings.HasPrefix(value, yamlFolded):
			p.skipDeeper(indent)
			n.values = append(n.values, yamlNode{kind: yamlQuoted})
		default:
			n.values = append(n.values, p.inline(value, indent))
		}
	}
	return n
}

func (p *yamlParser) child(indent int) yamlNode {
	if p.at >= len(p.lines) {
		return yamlNode{}
	}
	next := p.lines[p.at]
	if next.indent > indent || next.indent == indent && isSeqItem(next.text) {
		return p.block(next.indent)
	}
	return yamlNode{}
}

func (p *yamlParser) skipDeeper(indent int) {
	for p.at < len(p.lines) && p.lines[p.at].indent > indent {
		p.at++
	}
}

func (p *yamlParser) inline(value string, indent int) yamlNode {
	if value[0] == yamlFlowSeqOpen || value[0] == yamlFlowMapOpen {
		for !balanced(value) && p.at < len(p.lines) && p.lines[p.at].indent > indent {
			value += yamlSpace + p.lines[p.at].text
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
		case yamlFlowSeqOpen, yamlFlowMapOpen:
			depth++
		case yamlFlowSeqClose, yamlFlowMapClose:
			depth--
		case yamlSingleQuote, yamlDoubleQuote:
			i += quotedEnd(s[i:])
		}
	}
	return depth <= 0
}

func quotedEnd(s string) int {
	quote := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case quote == yamlDoubleQuote && s[i] == yamlEscape:
			i++
		case s[i] == quote && quote == yamlSingleQuote && i+1 < len(s) && s[i+1] == yamlSingleQuote:
			i++
		case s[i] == quote:
			return i
		}
	}
	return len(s) - 1
}

func flow(s string) (yamlNode, string) {
	s = strings.TrimLeft(s, yamlBlank)
	if s == token.TextNone {
		return yamlNode{}, s
	}
	open := s[0]
	if open != yamlFlowSeqOpen && open != yamlFlowMapOpen {
		end := flowScalarEnd(s)
		return scalarNode(strings.TrimSpace(s[:end])), s[end:]
	}
	n := yamlNode{kind: yamlSeq}
	if open == yamlFlowMapOpen {
		n.kind = yamlMap
	}
	rest := s[1:]
	for {
		rest = strings.TrimLeft(rest, yamlBlank)
		if rest == token.TextNone {
			return n, rest
		}
		if rest[0] == yamlFlowSeqClose || rest[0] == yamlFlowMapClose {
			return n, rest[1:]
		}
		if rest[0] == yamlFlowSep {
			rest = rest[1:]
			continue
		}
		if n.kind == yamlMap {
			colon := flowScalarEnd(rest)
			if colon >= len(rest) || rest[colon] != yamlKeyEnd {
				return yamlNode{kind: yamlOpaque}, token.TextNone
			}
			n.keys = append(n.keys, unquote(strings.TrimSpace(rest[:colon])))
			rest = rest[colon+1:]
		}
		var item yamlNode
		item, rest = flow(rest)
		n.values = append(n.values, item)
	}
}

func flowScalarEnd(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case yamlSingleQuote, yamlDoubleQuote:
			i += quotedEnd(s[i:])
		case yamlFlowSep, yamlFlowSeqClose, yamlFlowMapClose:
			return i
		case yamlKeyEnd:
			if i+1 == len(s) || strings.IndexByte(yamlBlank, s[i+1]) >= 0 {
				return i
			}
		}
	}
	return len(s)
}

func splitKey(text string) (string, string, bool) {
	at := 0
	if text[0] == yamlFlowSeqOpen || text[0] == yamlFlowMapOpen {
		return token.TextNone, token.TextNone, false
	}
	if text[0] == yamlSingleQuote || text[0] == yamlDoubleQuote {
		at = quotedEnd(text) + 1
	}
	for i := at; i < len(text); i++ {
		if text[i] != yamlKeyEnd || i+1 < len(text) && strings.IndexByte(yamlBlank, text[i+1]) < 0 {
			continue
		}
		return unquote(strings.TrimSpace(text[:i])), stripComment(strings.TrimSpace(text[i+1:])), true
	}
	return token.TextNone, token.TextNone, false
}

func stripComment(value string) string {
	if value == token.TextNone || value[0] == yamlComment {
		return token.TextNone
	}
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case yamlSingleQuote, yamlDoubleQuote:
			if i == 0 {
				i += quotedEnd(value)
			}
		case yamlComment:
			if strings.IndexByte(yamlBlank, value[i-1]) >= 0 {
				return strings.TrimSpace(value[:i])
			}
		}
	}
	return value
}

func scalarNode(value string) yamlNode {
	switch {
	case value == token.TextNone || value == yamlNullMark:
		return yamlNode{}
	case value[0] == yamlTagMark:
		return yamlNode{kind: yamlOpaque}
	case value[0] == yamlSingleQuote || value[0] == yamlDoubleQuote:
		return yamlNode{kind: yamlQuoted, text: unquote(value)}
	}
	return yamlNode{kind: yamlPlain, text: value}
}

func unquote(s string) string {
	if s == token.TextNone {
		return s
	}
	switch s[0] {
	case yamlSingleQuote:
		return strings.ReplaceAll(s[1:quotedEnd(s)], yamlEscapedQuote, yamlQuote)
	case yamlDoubleQuote:
		return unescapeDouble(s[1:quotedEnd(s)])
	}
	return s
}

func unescapeDouble(s string) string {
	if strings.IndexByte(s, yamlEscape) < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == yamlEscape && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (app *App) readServicesYAML(path, src string, aliases map[string]string) error {
	doc := parseYAML(src)
	if doc.kind != yamlMap && doc.kind != yamlNull {
		return fmt.Errorf(errYAML, path)
	}
	if params, ok := doc.get(keyParameters); ok {
		for i, key := range params.keys {
			app.setParameter(key, app.yamlValue(params.values[i]))
		}
	}
	services, ok := doc.get(keyServices)
	if !ok {
		return nil
	}
	for i, id := range services.keys {
		app.yamlService(strings.Clone(id), services.values[i], aliases)
	}
	return nil
}

func (app *App) yamlService(id string, def yamlNode, aliases map[string]string) {
	if strings.HasPrefix(id, keyPrefix) {
		return
	}
	if strings.HasSuffix(id, namespaceEnd) {
		if _, ok := def.get(keyResource); ok {
			app.autowired = append(app.autowired, id)
		}
		return
	}
	switch def.kind {
	case yamlNull:
		app.services[id] = id
	case yamlPlain, yamlQuoted:
		if target, ok := strings.CutPrefix(def.text, serviceRef); ok {
			aliases[id] = strings.Clone(strings.TrimPrefix(target, aliasOptionalTag))
		}
	case yamlMap:
		if abstract, ok := def.get(keyAbstract); ok && abstract.text == token.TextTrue {
			return
		}
		if alias, ok := def.get(keyAlias); ok && alias.text != token.TextNone {
			aliases[id] = strings.Clone(alias.text)
			return
		}
		class := id
		if c, ok := def.get(keyClass); ok && c.text != token.TextNone {
			class = strings.Clone(c.text)
		}
		app.services[id] = class
		if tags, ok := def.get(keyTags); ok {
			app.yamlTags(class, tags)
		}
	}
}

func (app *App) yamlValue(n yamlNode) types.Type {
	switch n.kind {
	case yamlNull:
		return app.arena.Null()
	case yamlPlain:
		return phpized(app.arena, n.text)
	case yamlQuoted:
		return textValue(app.arena, n.text)
	case yamlMap, yamlSeq:
		entries := make([]entry, len(n.values))
		for i, v := range n.values {
			value := app.yamlValue(v)
			if value.IsNil() {
				return types.Type{}
			}
			entries[i].value = value
			if n.kind == yamlMap {
				entries[i].key = n.keys[i]
			}
		}
		return shape(app.arena, entries, n.kind == yamlSeq)
	}
	return types.Type{}
}

func (app *App) yamlTags(class string, tags yamlNode) {
	for _, tag := range tags.values {
		name := tag.text
		if tag.kind == yamlMap {
			n, _ := tag.get(keyName)
			name = n.text
		}
		if name != handlerTag {
			continue
		}
		h := handler{class: class}
		if handles, ok := tag.get(attrHandles); ok {
			h.message = strings.Clone(handles.text)
		}
		if method, ok := tag.get(attrMethod); ok {
			h.method = strings.Clone(method.text)
		}
		app.handlers = append(app.handlers, h)
	}
}
