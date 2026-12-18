package lexer

import (
	"errors"
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

type Token struct {
	Kind  token.Kind
	Start uint32
	End   uint32
}

func (t Token) Text(src string) string {
	return src[t.Start:t.End]
}

const (
	haltCompilerTokens = 3
	maxNesting         = 256
)

type lexer struct {
	version        token.Version
	src            string
	pos            int
	tokens         []Token
	grownAt        int
	grownLen       int
	afterArrow     bool
	haltLeft       int
	halted         bool
	dropWhitespace bool
	nesting        int
}

func Lex(src string, version token.Version) []Token {
	return newLexer(src, version).run()
}

func LexCode(src string, version token.Version) []Token {
	l := newLexer(src, version)
	l.scripting(false)
	return l.run()
}

func newLexer(src string, version token.Version) *lexer {
	return &lexer{version: version, src: src, tokens: make([]Token, 0, len(src)/5+1)}
}

func (l *lexer) run() []Token {
	for l.pos < len(l.src) {
		l.html()
		l.scripting(false)
	}
	return l.tokens
}

func (l *lexer) emit(kind token.Kind, end int) {
	if l.halted || l.haltLeft != 0 || len(l.tokens) == cap(l.tokens) {
		l.emitSlow(kind, end)
		return
	}
	l.push(kind, end)
}

func (l *lexer) push(kind token.Kind, end int) {
	n := len(l.tokens)
	l.tokens = l.tokens[:n+1]
	t := &l.tokens[n]
	t.Kind, t.Start, t.End = kind, uint32(l.pos), uint32(end)
	l.pos = end
}

func (l *lexer) emitSlow(kind token.Kind, end int) {
	if l.halted {
		return
	}
	if len(l.tokens) == cap(l.tokens) {
		l.grow()
	}
	l.push(kind, end)
	if l.haltLeft == 0 || kind.IsTrivia() || kind == token.OpenTag {
		return
	}
	l.haltLeft--
	if l.haltLeft > 0 {
		return
	}
	if end < len(l.src) {
		l.tokens = append(l.tokens, Token{Kind: token.InlineHTML, Start: uint32(end), End: uint32(len(l.src))})
	}
	l.pos, l.halted = len(l.src), true
}

const minTokenGrowth = 8

func (l *lexer) grow() {
	n := len(l.tokens)
	expected := (len(l.src) - l.pos) * (n - l.grownLen) / max(l.pos-l.grownAt, 1)
	grown := make([]Token, n, n+max(min(expected+expected/8, n), n/4, minTokenGrowth))
	copy(grown, l.tokens)
	l.tokens, l.grownAt, l.grownLen = grown, l.pos, n
}

func (l *lexer) html() {
	src := l.src
	for i := l.pos; i < len(src); {
		j := strings.Index(src[i:], "<?")
		if j < 0 {
			break
		}
		at := i + j
		if kind, n := openTag(src[at:]); n > 0 {
			if at > l.pos {
				l.emit(token.InlineHTML, at)
			}
			l.emit(kind, at+n)
			return
		}
		i = at + 2
	}
	if l.pos < len(src) {
		l.emit(token.InlineHTML, len(src))
	}
}

func openTag(s string) (token.Kind, int) {
	if strings.HasPrefix(s, "<?=") {
		return token.OpenTagWithEcho, 3
	}
	if !hasPrefixFold(s, "<?php") {
		return token.Invalid, 0
	}
	if len(s) == 5 {
		return token.OpenTag, 5
	}
	switch s[5] {
	case ' ', '\t', '\n':
		return token.OpenTag, 6
	case '\r':
		if len(s) > 6 && s[6] == '\n' {
			return token.OpenTag, 7
		}
		return token.OpenTag, 6
	}
	return token.Invalid, 0
}

func (l *lexer) scripting(insideBraces bool) {
	depth := 0
	for l.pos < len(l.src) {
		src, start := l.src, l.pos
		c := src[start]
		if isWhitespace(c) {
			end := start + 1
			for end < len(src) && isWhitespace(src[end]) {
				end++
			}
			if l.dropWhitespace {
				l.pos = end
			} else {
				l.emit(token.Whitespace, end)
			}
			continue
		}
		arrow := l.afterArrow
		l.afterArrow = false
		commentKeepsArrow := arrow && l.version >= token.PHP82
		if isLabelStart(c) {
			if arrow {
				l.emit(token.Identifier, labelEnd(src, start+1))
			} else {
				l.word()
			}
			continue
		}
		switch c {
		case '?':
			if strings.HasPrefix(src[start:], "?>") {
				l.emit(token.CloseTag, closeTagEnd(src, start+2))
				if !insideBraces {
					return
				}
				l.html()
				continue
			}
		case '$':
			if start+1 < len(src) && isLabelStart(src[start+1]) {
				l.emit(token.Variable, labelEnd(src, start+2))
				continue
			}
		case '\\':
			if start+1 < len(src) && isLabelStart(src[start+1]) && token.NameFullyQualified.In(l.version) {
				l.emit(token.NameFullyQualified, qualifiedEnd(src, labelEnd(src, start+2)))
				continue
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			l.number()
			continue
		case '.':
			if start+1 < len(src) && isDigit(src[start+1]) {
				l.number()
				continue
			}
		case '\'':
			l.singleQuoted(start + 1)
			continue
		case '"':
			l.doubleQuoted(start + 1)
			continue
		case '`':
			l.emit(token.Backtick, start+1)
			l.interpolated('`', 0, "")
			if l.pos < len(l.src) {
				l.emit(token.Backtick, l.pos+1)
			}
			continue
		case '#':
			if !commentKeepsArrow && strings.HasPrefix(src[start:], "#[") && token.Attribute.In(l.version) {
				l.emit(token.Attribute, start+2)
				continue
			}
			l.emit(token.Comment, l.lineCommentEnd(start))
			l.afterArrow = commentKeepsArrow
			continue
		case '/':
			if strings.HasPrefix(src[start:], "//") {
				l.emit(token.Comment, l.lineCommentEnd(start))
				l.afterArrow = commentKeepsArrow
				continue
			}
			if strings.HasPrefix(src[start:], "/*") {
				l.blockComment()
				l.afterArrow = commentKeepsArrow
				continue
			}
		case '(':
			if l.cast() {
				continue
			}
		case '<':
			if strings.HasPrefix(src[start:], "<<<") && l.heredoc() {
				continue
			}
			if strings.HasPrefix(src[start:], "<>") {
				l.emit(token.IsNotEqual, start+2)
				continue
			}
		case '&':
			if !strings.HasPrefix(src[start:], "&&") && !strings.HasPrefix(src[start:], "&=") {
				l.emit(l.ampersand(), start+1)
				continue
			}
		case '{':
			depth++
			l.emit(token.LeftBrace, start+1)
			continue
		case '}':
			l.emit(token.RightBrace, start+1)
			if insideBraces && depth == 0 {
				return
			}
			depth--
			continue
		}
		kind, n := token.Punctuator(src[start:], l.version)
		if n == 0 {
			kind, n = token.BadCharacter, 1
		}
		l.emit(kind, start+n)
		l.afterArrow = kind == token.ObjectOperator || kind == token.NullsafeObjectOperator
	}
}

func (l *lexer) word() {
	src, start := l.src, l.pos
	end := labelEnd(src, start+1)
	if end-start == 1 && (src[start] == 'b' || src[start] == 'B') && end < len(src) {
		switch {
		case src[end] == '\'':
			l.singleQuoted(end + 1)
			return
		case src[end] == '"':
			l.doubleQuoted(end + 1)
			return
		case strings.HasPrefix(src[end:], "<<<"):
			l.pos = end
			first := len(l.tokens)
			if l.heredoc() {
				l.tokens[first].Start = uint32(start)
				return
			}
			l.pos = start
		}
	}
	if end < len(src) && src[end] == '\\' && end+1 < len(src) && isLabelStart(src[end+1]) && token.NameQualified.In(l.version) {
		kind := token.NameQualified
		if strings.EqualFold(src[start:end], "namespace") {
			kind = token.NameRelative
		}
		l.emit(kind, qualifiedEnd(src, end))
		return
	}
	kind := keyword(src[start:end])
	if !kind.In(l.version) {
		kind = token.Identifier
	}
	switch kind {
	case token.Enum:
		kind = l.enumKind(end)
	case token.Yield:
		if fromEnd, ok := l.yieldFrom(end); ok {
			l.emit(token.YieldFrom, fromEnd)
			return
		}
	case token.Private, token.Protected, token.Public:
		if len(src)-end >= 5 {
			if set, ok := token.ModifierSet(strings.ToLower(src[start : end+5])); ok && set.In(l.version) {
				l.emit(set, end+5)
				return
			}
		}
	case token.HaltCompiler:
		if l.haltLeft == 0 {
			l.emit(kind, end)
			l.haltLeft = haltCompilerTokens
			return
		}
	case token.Readonly:
		if next := l.wordGap(end); l.version == token.PHP81 && next < len(src) && src[next] == '(' {
			kind = token.Identifier
		}
	}
	l.emit(kind, end)
}

func keyword(label string) token.Kind {
	if len(label) > token.LongestKeyword {
		return token.Identifier
	}
	var buf [token.LongestKeyword]byte
	for i := range len(label) {
		c := label[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	if string(buf[:len(label)]) == "enum" {
		return token.Enum
	}
	if kind, ok := token.Keyword(string(buf[:len(label)])); ok {
		return kind
	}
	return token.Identifier
}

func (l *lexer) wordGap(i int) int {
	if l.version < token.PHP83 {
		for i < len(l.src) && isWhitespace(l.src[i]) {
			i++
		}
		return i
	}
	return skipTrivia(l.src, i)
}

func (l *lexer) enumKind(end int) token.Kind {
	next := l.wordGap(end)
	if next == end || next >= len(l.src) || !isLabelStart(l.src[next]) {
		return token.Identifier
	}
	if hasPrefixFold(l.src[next:], "extends") || hasPrefixFold(l.src[next:], "implements") {
		return token.Identifier
	}
	return token.Enum
}

func (l *lexer) yieldFrom(end int) (int, bool) {
	next := l.wordGap(end)
	if next == end || !hasPrefixFold(l.src[next:], "from") {
		return 0, false
	}
	if next+4 < len(l.src) && isLabelChar(l.src[next+4]) {
		return 0, false
	}
	return next + 4, true
}

func (l *lexer) ampersand() token.Kind {
	if !token.AmpersandFollowedByVarOrVararg.In(l.version) {
		return token.Ampersand
	}
	next := l.wordGap(l.pos + 1)
	if next < len(l.src) && (l.src[next] == '$' || strings.HasPrefix(l.src[next:], "...")) {
		return token.AmpersandFollowedByVarOrVararg
	}
	return token.AmpersandNotFollowedByVarOrVararg
}

func (l *lexer) number() {
	src, start := l.src, l.pos
	if digit, base := l.radixPrefix(start); base != 0 {
		end := digitsEnd(src, start+2, digit)
		l.emit(integerKind(src[start+2:end], base), end)
		return
	}
	end := digitsEnd(src, start, isDigit)
	float := false
	if end < len(src) && src[end] == '.' {
		float = true
		end = digitsEnd(src, end+1, isDigit)
	}
	if end < len(src) && (src[end] == 'e' || src[end] == 'E') {
		exp := end + 1
		if exp < len(src) && (src[exp] == '+' || src[exp] == '-') {
			exp++
		}
		if exp < len(src) && isDigit(src[exp]) {
			float = true
			end = digitsEnd(src, exp, isDigit)
		}
	}
	if float {
		l.emit(token.FloatLiteral, end)
		return
	}
	text := src[start:end]
	if len(text) > 1 && text[0] == '0' {
		l.emit(integerKind(text[1:], 8), end)
		return
	}
	l.emit(integerKind(text, 10), end)
}

func (l *lexer) radixPrefix(i int) (func(byte) bool, int) {
	src := l.src
	if len(src)-i <= 2 || src[i] != '0' {
		return nil, 0
	}
	var digit func(byte) bool
	base := 0
	switch src[i+1] {
	case 'x', 'X':
		digit, base = isHexDigit, 16
	case 'b', 'B':
		digit, base = isBinaryDigit, 2
	case 'o', 'O':
		if l.version >= token.PHP81 {
			digit, base = isOctalDigit, 8
		}
	}
	if base == 0 || !digit(src[i+2]) {
		return nil, 0
	}
	return digit, base
}

func integerKind(digits string, base int) token.Kind {
	if strings.IndexByte(digits, '_') >= 0 {
		digits = strings.ReplaceAll(digits, "_", "")
	}
	if _, err := strconv.ParseInt(digits, base, 64); errors.Is(err, strconv.ErrRange) {
		return token.FloatLiteral
	}
	return token.IntegerLiteral
}

func digitsEnd(src string, i int, digit func(byte) bool) int {
	start := i
	for i < len(src) {
		if digit(src[i]) {
			i++
			continue
		}
		if src[i] == '_' && i > start && i+1 < len(src) && digit(src[i+1]) {
			i += 2
			continue
		}
		break
	}
	return i
}

func (l *lexer) singleQuoted(i int) {
	src := l.src
	for i < len(src) {
		switch src[i] {
		case '\\':
			i += 2
		case '\'':
			l.emit(token.ConstantString, i+1)
			return
		default:
			i++
		}
	}
	l.emit(token.EncapsedAndWhitespace, len(src))
}

func (l *lexer) doubleQuoted(i int) {
	src := l.src
	for j := i; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '"':
			l.emit(token.ConstantString, j+1)
			return
		case '$':
			if j+1 < len(src) && (isLabelStart(src[j+1]) || src[j+1] == '{') {
				l.interpolatedString(i)
				return
			}
		case '{':
			if j+1 < len(src) && src[j+1] == '$' {
				l.interpolatedString(i)
				return
			}
		}
	}
	l.emit(token.DoubleQuote, i)
	if l.pos < len(src) {
		l.emit(token.EncapsedAndWhitespace, len(src))
	}
}

func (l *lexer) interpolatedString(bodyStart int) {
	l.emit(token.DoubleQuote, bodyStart)
	l.interpolated('"', 0, "")
	if l.pos < len(l.src) {
		l.emit(token.DoubleQuote, l.pos+1)
	}
}

func (l *lexer) interpolated(terminator byte, bodyStart int, label string) {
	src := l.src
	i := l.pos
	for i < len(src) {
		if label != "" && (i == bodyStart || src[i-1] == '\n' || src[i-1] == '\r') {
			if end, ok := closingLabel(src, i, label); ok {
				l.text(i)
				l.emit(token.EndHeredoc, end)
				return
			}
		}
		c := src[i]
		switch {
		case c == '\\':
			i += 2
			continue
		case terminator != 0 && c == terminator:
			l.text(i)
			return
		case c == '$' && i+1 < len(src) && isLabelStart(src[i+1]):
			l.text(i)
			l.variableInString()
			i = l.pos
			continue
		case c == '$' && i+1 < len(src) && src[i+1] == '{':
			l.text(i)
			l.emit(token.DollarOpenCurlyBraces, i+2)
			if end := labelEndAt(src, l.pos); end > l.pos && end < len(src) && (src[end] == '[' || src[end] == '}') {
				l.emit(token.StringVarname, end)
			}
			l.embeddedCode()
			i = l.pos
			continue
		case c == '{' && i+1 < len(src) && src[i+1] == '$':
			l.text(i)
			l.emit(token.CurlyOpen, i+1)
			l.embeddedCode()
			i = l.pos
			continue
		}
		i++
	}
	l.text(min(i, len(src)))
}

func (l *lexer) embeddedCode() {
	if l.nesting == maxNesting {
		if l.pos < len(l.src) {
			l.emit(token.BadCharacter, len(l.src))
		}
		return
	}
	l.nesting++
	l.scripting(true)
	l.nesting--
}

func (l *lexer) text(end int) {
	if end > l.pos {
		l.emit(token.EncapsedAndWhitespace, end)
	}
}

func (l *lexer) variableInString() {
	src := l.src
	l.emit(token.Variable, labelEnd(src, l.pos+2))
	i := l.pos
	switch {
	case i < len(src) && src[i] == '[':
		l.emit(token.LeftBracket, i+1)
		l.offsetInString()
	case strings.HasPrefix(src[i:], "->") && i+2 < len(src) && isLabelStart(src[i+2]):
		l.emit(token.ObjectOperator, i+2)
		l.emit(token.Identifier, labelEnd(src, i+3))
	case strings.HasPrefix(src[i:], "?->") && i+3 < len(src) && isLabelStart(src[i+3]) && token.NullsafeObjectOperator.In(l.version):
		l.emit(token.NullsafeObjectOperator, i+3)
		l.emit(token.Identifier, labelEnd(src, i+4))
	}
}

func (l *lexer) offsetInString() {
	src := l.src
	for l.pos < len(src) {
		i := l.pos
		switch c := src[i]; {
		case c == ']':
			l.emit(token.RightBracket, i+1)
			return
		case c == '$' && i+1 < len(src) && isLabelStart(src[i+1]):
			l.emit(token.Variable, labelEnd(src, i+2))
		case isLabelStart(c):
			l.emit(token.Identifier, labelEnd(src, i+1))
		case isDigit(c):
			l.emit(token.NumString, l.offsetNumberEnd(i))
		case c == '-' || c == '[':
			kind, n := token.Punctuator(src[i:i+1], l.version)
			l.emit(kind, i+n)
		default:
			return
		}
	}
}

func (l *lexer) offsetNumberEnd(i int) int {
	if digit, base := l.radixPrefix(i); base != 0 {
		return digitsEnd(l.src, i+2, digit)
	}
	return digitsEnd(l.src, i, isDigit)
}

func (l *lexer) heredoc() bool {
	src := l.src
	i := l.pos + 3
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	quote := byte(0)
	if i < len(src) && (src[i] == '\'' || src[i] == '"') {
		quote = src[i]
		i++
	}
	if i >= len(src) || !isLabelStart(src[i]) {
		return false
	}
	labelStart := i
	i = labelEnd(src, i+1)
	label := src[labelStart:i]
	if quote != 0 {
		if i >= len(src) || src[i] != quote {
			return false
		}
		i++
	}
	bodyStart, ok := newlineEnd(src, i)
	if !ok {
		return false
	}
	l.emit(token.StartHeredoc, bodyStart)
	if quote == '\'' {
		l.nowdoc(bodyStart, label)
		return true
	}
	l.interpolated(0, bodyStart, label)
	return true
}

func (l *lexer) nowdoc(bodyStart int, label string) {
	src := l.src
	for i := bodyStart; i < len(src); {
		if end, ok := closingLabel(src, i, label); ok {
			l.text(i)
			l.emit(token.EndHeredoc, end)
			return
		}
		nl := strings.IndexAny(src[i:], "\r\n")
		if nl < 0 {
			break
		}
		i, _ = newlineEnd(src, i+nl)
	}
	l.text(len(src))
}

func closingLabel(src string, i int, label string) (int, bool) {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	if !strings.HasPrefix(src[i:], label) {
		return 0, false
	}
	end := i + len(label)
	if end < len(src) && isLabelChar(src[end]) {
		return 0, false
	}
	return end, true
}

func newlineEnd(src string, i int) (int, bool) {
	switch {
	case strings.HasPrefix(src[i:], "\r\n"):
		return i + 2, true
	case i < len(src) && (src[i] == '\n' || src[i] == '\r'):
		return i + 1, true
	}
	return i, false
}

var castKinds = map[string]token.Kind{
	"int": token.IntCast, "integer": token.IntCast,
	"bool": token.BoolCast, "boolean": token.BoolCast,
	"float": token.FloatCast, "double": token.FloatCast, "real": token.FloatCast,
	"string": token.StringCast, "binary": token.StringCast,
	"array": token.ArrayCast, "object": token.ObjectCast,
	"unset": token.UnsetCast, "void": token.VoidCast,
}

func (l *lexer) cast() bool {
	src := l.src
	i := skipSpaces(src, l.pos+1)
	nameStart := i
	for i < len(src) && isLetter(src[i]) {
		i++
	}
	if i == nameStart || i-nameStart > len("integer") {
		return false
	}
	kind, ok := castKinds[strings.ToLower(src[nameStart:i])]
	if !ok || !kind.In(l.version) {
		return false
	}
	i = skipSpaces(src, i)
	if i >= len(src) || src[i] != ')' {
		return false
	}
	l.emit(kind, i+1)
	return true
}

func (l *lexer) blockComment() {
	src, start := l.src, l.pos
	kind := token.Comment
	if len(src)-start > 3 && src[start+2] == '*' && isWhitespace(src[start+3]) {
		kind = token.DocComment
	}
	end := strings.Index(src[start+2:], "*/")
	if end < 0 {
		l.emit(kind, len(src))
		return
	}
	l.emit(kind, start+2+end+2)
}

func (l *lexer) lineCommentEnd(start int) int {
	end := lineCommentEnd(l.src, start)
	if l.version >= token.PHP80 {
		return end
	}
	end, _ = newlineEnd(l.src, end)
	return end
}

func lineCommentEnd(src string, i int) int {
	for ; i < len(src); i++ {
		switch src[i] {
		case '\n', '\r':
			return i
		case '?':
			if i+1 < len(src) && src[i+1] == '>' {
				return i
			}
		}
	}
	return i
}

func closeTagEnd(src string, i int) int {
	end, _ := newlineEnd(src, i)
	return end
}

func skipTrivia(src string, i int) int {
	for i < len(src) {
		switch {
		case isWhitespace(src[i]):
			i++
		case src[i] == '#' && !strings.HasPrefix(src[i:], "#[") || strings.HasPrefix(src[i:], "//"):
			i = lineCommentEnd(src, i)
		case strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return len(src)
			}
			i += 2 + end + 2
		default:
			return i
		}
	}
	return i
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

func skipSpaces(src string, i int) int {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return i
}

func labelEnd(src string, i int) int {
	for i < len(src) && isLabelChar(src[i]) {
		i++
	}
	return i
}

func labelEndAt(src string, i int) int {
	if i >= len(src) || !isLabelStart(src[i]) {
		return i
	}
	return labelEnd(src, i+1)
}

func qualifiedEnd(src string, i int) int {
	for i+1 < len(src) && src[i] == '\\' && isLabelStart(src[i+1]) {
		i = labelEnd(src, i+2)
	}
	return i
}

type charClass uint8

const (
	classWhitespace charClass = 1 << iota
	classLetter
	classDigit
	classLabelStart
	classLabelChar
)

var charClasses = func() (t [256]charClass) {
	for c := range 256 {
		b := byte(c)
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			t[c] |= classWhitespace
		}
		if 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' {
			t[c] |= classLetter | classLabelStart | classLabelChar
		}
		if '0' <= b && b <= '9' {
			t[c] |= classDigit | classLabelChar
		}
		if b == '_' || b >= 0x80 {
			t[c] |= classLabelStart | classLabelChar
		}
	}
	return t
}()

func isWhitespace(c byte) bool  { return charClasses[c]&classWhitespace != 0 }
func isLetter(c byte) bool      { return charClasses[c]&classLetter != 0 }
func isLabelStart(c byte) bool  { return charClasses[c]&classLabelStart != 0 }
func isLabelChar(c byte) bool   { return charClasses[c]&classLabelChar != 0 }
func isDigit(c byte) bool       { return charClasses[c]&classDigit != 0 }
func isBinaryDigit(c byte) bool { return c == '0' || c == '1' }
func isOctalDigit(c byte) bool  { return '0' <= c && c <= '7' }
func isHexDigit(c byte) bool    { return isDigit(c) || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F' }
