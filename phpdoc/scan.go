package phpdoc

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

type tokKind uint8

const (
	tokEnd tokKind = iota
	tokIdent
	tokVariable
	tokInt
	tokFloat
	tokString
	tokPipe
	tokAmp
	tokQuestion
	tokLess
	tokGreater
	tokComma
	tokColon
	tokDoubleColon
	tokLeftParen
	tokRightParen
	tokLeftBracket
	tokRightBracket
	tokLeftBrace
	tokRightBrace
	tokEquals
	tokStar
	tokEllipsis
	tokBang
	tokOther
)

var punctuators = [...]struct {
	char byte
	kind tokKind
}{
	{token.CharVerticalBar, tokPipe},
	{token.CharAmpersand, tokAmp},
	{token.CharQuestion, tokQuestion},
	{token.CharLessThan, tokLess},
	{token.CharGreaterThan, tokGreater},
	{token.CharComma, tokComma},
	{token.CharColon, tokColon},
	{token.CharLeftParen, tokLeftParen},
	{token.CharRightParen, tokRightParen},
	{token.CharLeftBracket, tokLeftBracket},
	{token.CharRightBracket, tokRightBracket},
	{token.CharLeftBrace, tokLeftBrace},
	{token.CharRightBrace, tokRightBrace},
	{token.CharEquals, tokEquals},
	{token.CharAsterisk, tokStar},
	{token.CharBang, tokBang},
}

var punctuation = func() (table [256]tokKind) {
	for _, p := range punctuators {
		table[p.char] = p.kind
	}
	return table
}()

var tokTexts = func() (texts [tokOther + 1]string) {
	for _, p := range punctuators {
		texts[p.kind] = string(rune(p.char))
	}
	texts[tokDoubleColon], texts[tokEllipsis] = token.TextDoubleColon, token.TextEllipsis
	return texts
}()

type tok struct {
	kind  tokKind
	span  ast.Span
	space bool
}

func isIdentStart(c byte) bool {
	return c >= token.CharLowerA && c <= token.CharLowerZ || c >= token.CharUpperA && c <= token.CharUpperZ ||
		c == token.CharUnderscore || c == token.CharBackslash || c >= utf8Start
}

func isDigit(c byte) bool { return c >= token.CharDigitZero && c <= token.CharDigitNine }

func isIdentPart(c byte) bool { return isIdentStart(c) || isDigit(c) }

func isHorizontalSpace(c byte) bool { return c == token.CharSpace || c == token.CharTab }

func isSpace(c byte) bool {
	return isHorizontalSpace(c) || c == token.CharNewline || c == token.CharCarriageReturn
}

type scanner struct {
	src string
	at  int
	end int
}

func (s *scanner) skipSpace() bool {
	start, lineStart := s.at, false
	for s.at < s.end {
		c := s.src[s.at]
		switch {
		case token.IsLineBreak(c):
			lineStart = true
		case isSpace(c):
		case c == token.CharAsterisk && lineStart:
			lineStart = false
		case c == token.CharSlash && s.peekByte(1) == token.CharSlash && s.at > 0 && isSpace(s.src[s.at-1]):
			rest := s.src[s.at:s.end]
			if brk, _ := token.LineBreak(rest); brk >= 0 {
				rest = rest[:brk]
			}
			s.at += len(rest) - 1
		default:
			return s.at > start
		}
		s.at++
	}
	return s.at > start
}

func (s *scanner) next() tok {
	space := s.skipSpace()
	start := s.at
	if s.at >= s.end {
		return tok{kind: tokEnd, span: s.span(start), space: space}
	}
	kind := s.scan()
	return tok{kind: kind, span: s.span(start), space: space}
}

func (s *scanner) span(start int) ast.Span { return ast.Span{Start: uint32(start), End: uint32(s.at)} }

func (s *scanner) peekByte(offset int) byte {
	if s.at+offset >= s.end {
		return 0
	}
	return s.src[s.at+offset]
}

func (s *scanner) scan() tokKind {
	c := s.src[s.at]
	switch {
	case isIdentStart(c):
		s.ident()
		return tokIdent
	case c == token.CharDollar && isIdentStart(s.peekByte(1)) && s.peekByte(1) != token.CharBackslash:
		s.at++
		s.ident()
		return tokVariable
	case isDigit(c), c == token.CharMinus && isDigit(s.peekByte(1)):
		return s.number()
	case c == token.CharSingleQuote || c == token.CharDoubleQuote:
		s.quoted(c)
		return tokString
	case c == token.CharDot && s.peekByte(1) == token.CharDot && s.peekByte(2) == token.CharDot:
		s.at += len(token.TextEllipsis)
		return tokEllipsis
	case c == token.CharColon && s.peekByte(1) == token.CharColon:
		s.at += len(token.TextDoubleColon)
		return tokDoubleColon
	}
	s.at++
	if k := punctuation[c]; k != tokEnd {
		return k
	}
	return tokOther
}

func (s *scanner) ident() {
	for s.at < s.end {
		c := s.src[s.at]
		if c == token.CharMinus && isIdentPart(s.peekByte(1)) && s.peekByte(1) != token.CharBackslash {
			s.at++
			continue
		}
		if !isIdentPart(c) {
			return
		}
		s.at++
	}
}

func (s *scanner) number() tokKind {
	if s.src[s.at] == token.CharMinus {
		s.at++
	}
	kind := tokInt
	for s.at < s.end {
		c := s.src[s.at]
		switch {
		case isIdentPart(c) && c != token.CharBackslash:
		case c == token.CharDot && isDigit(s.peekByte(1)):
			kind = tokFloat
		default:
			return kind
		}
		s.at++
	}
	return kind
}

func (s *scanner) quoted(quote byte) {
	s.at++
	for s.at < s.end {
		c := s.src[s.at]
		s.at++
		switch c {
		case token.CharBackslash:
			s.at = min(s.at+1, s.end)
		case quote:
			return
		}
	}
}
