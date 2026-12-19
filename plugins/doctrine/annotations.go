package doctrine

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

func (s *source) annotations(doc ast.Span, visit func(role, []arg)) {
	text := doc.Text(s.f.Src)
	for i := 0; i < len(text); {
		at := strings.IndexByte(text[i:], token.CharAt)
		if at < 0 {
			return
		}
		i += at + 1
		end := nameEnd(text, i)
		name := text[i:end]
		i = end
		if name == token.TextNone {
			continue
		}
		ro, known := s.role(s.f.Names.Class(name, doc.Start))
		if i >= len(text) || text[i] != token.CharLeftParen {
			if known {
				visit(ro, nil)
			}
			continue
		}
		if !known {
			i = skipBalanced(text, i)
			continue
		}
		s.args = s.args[:0]
		i = s.annotationArgs(text, i+1, doc.Start)
		visit(ro, s.args)
	}
}

func (s *source) annotationArgs(text string, i int, at uint32) int {
	for i < len(text) {
		i = skipSpace(text, i)
		if i >= len(text) {
			return i
		}
		switch text[i] {
		case token.CharRightParen:
			return i + 1
		case token.CharComma:
			i++
			continue
		}
		end := nameEnd(text, i)
		key := text[i:end]
		i = skipSpace(text, end)
		if key == token.TextNone || i >= len(text) || text[i] != token.CharEquals {
			i = skipValue(text, i)
			continue
		}
		var v value
		v, i = s.annotationValue(text, skipSpace(text, i+1), at)
		s.args = append(s.args, arg{key: key, v: v})
	}
	return i
}

func (s *source) annotationValue(text string, i int, at uint32) (value, int) {
	if i >= len(text) {
		return value{}, i
	}
	switch text[i] {
	case token.CharDoubleQuote:
		end := strings.IndexByte(text[i+1:], token.CharDoubleQuote)
		if end < 0 {
			return value{}, len(text)
		}
		return value{kind: textValue, text: text[i+1 : i+1+end]}, i + end + 2
	case token.CharLeftBrace, token.CharAt:
		return value{}, skipValue(text, i)
	}
	end := i
	for end < len(text) && (nameByte(text[end]) || text[end] == token.CharColon) {
		end++
	}
	word := text[i:end]
	switch {
	case strings.EqualFold(word, token.TextTrue):
		return value{kind: boolValue, truth: true}, end
	case strings.EqualFold(word, token.TextFalse):
		return value{kind: boolValue}, end
	}
	class, member, ok := strings.Cut(word, token.TextDoubleColon)
	if !ok {
		return value{}, end
	}
	return classMember(strings.Clone(s.f.Names.Class(class, at)), member), end
}

func skipValue(text string, i int) int {
	depth := 0
	for ; i < len(text); i++ {
		switch text[i] {
		case token.CharDoubleQuote:
			end := strings.IndexByte(text[i+1:], token.CharDoubleQuote)
			if end < 0 {
				return len(text)
			}
			i += end + 1
		case token.CharLeftParen, token.CharLeftBrace:
			depth++
		case token.CharRightParen, token.CharRightBrace:
			if depth == 0 {
				return i
			}
			depth--
		case token.CharComma:
			if depth == 0 {
				return i
			}
		}
	}
	return i
}

func skipBalanced(text string, i int) int {
	for i++; i < len(text); i++ {
		i = skipValue(text, i)
		if i < len(text) && text[i] != token.CharComma {
			return i + 1
		}
	}
	return i
}

func skipSpace(text string, i int) int {
	for i < len(text) && (text[i] <= token.CharSpace || text[i] == token.CharAsterisk) {
		i++
	}
	return i
}

func nameEnd(text string, i int) int {
	for i < len(text) && nameByte(text[i]) {
		i++
	}
	return i
}

const utf8Start = 0x80

func nameByte(c byte) bool {
	return c == token.CharBackslash || c == token.CharUnderscore || c >= utf8Start ||
		c >= token.CharDigitZero && c <= token.CharDigitNine ||
		c >= token.CharLowerA && c <= token.CharLowerZ || c >= token.CharUpperA && c <= token.CharUpperZ
}
