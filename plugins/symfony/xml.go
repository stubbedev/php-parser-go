package symfony

import (
	"html"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	xmlOpen        = '<'
	xmlClose       = '>'
	xmlEndMark     = '/'
	xmlDeclMark    = '?'
	xmlBangMark    = '!'
	xmlAssign      = '='
	xmlDeclEnd     = "?>"
	xmlCommentOpen = "<!--"
	xmlCommentEnd  = "-->"
	xmlCDATAOpen   = "<![CDATA["
	xmlCDATAEnd    = "]]>"
	xmlNameEnd     = " \t\r\n/>"
	xmlQuotes      = "\"'"
)

type xmlKind uint8

const (
	xmlEOF xmlKind = iota
	xmlStart
	xmlEnd
)

type xmlToken struct {
	kind  xmlKind
	name  string
	attrs string
	empty bool
	text  string
}

type xmlScanner struct {
	src string
	at  int
}

func (s *xmlScanner) next() xmlToken {
	textStart := s.at
	for {
		lt := strings.IndexByte(s.src[s.at:], xmlOpen)
		if lt < 0 {
			s.at = len(s.src)
			return xmlToken{kind: xmlEOF, text: s.src[textStart:]}
		}
		s.at += lt
		rest := s.src[s.at:]
		switch {
		case strings.HasPrefix(rest, xmlCDATAOpen):
			s.skipPast(xmlCDATAEnd)
			continue
		case strings.HasPrefix(rest, xmlCommentOpen):
			s.skipPast(xmlCommentEnd)
			continue
		case len(rest) > 1 && (rest[1] == xmlDeclMark || rest[1] == xmlBangMark):
			s.skipPast(xmlDeclEnd)
			continue
		}
		text := s.src[textStart:s.at]
		if len(rest) > 1 && rest[1] == xmlEndMark {
			end := strings.IndexByte(rest, xmlClose)
			if end < 0 {
				end = len(rest) - 1
			}
			s.at += end + 1
			return xmlToken{kind: xmlEnd, name: strings.TrimSpace(rest[2:end]), text: text}
		}
		return s.start(rest, text)
	}
}

func (s *xmlScanner) start(rest, text string) xmlToken {
	nameEnd := strings.IndexAny(rest[1:], xmlNameEnd) + 1
	if nameEnd <= 0 {
		nameEnd = len(rest)
	}
	end := tagEnd(rest)
	s.at += end + 1
	attrs := rest[nameEnd:end]
	empty := strings.HasSuffix(attrs, string(rune(xmlEndMark)))
	if empty {
		attrs = attrs[:len(attrs)-1]
	}
	return xmlToken{kind: xmlStart, name: rest[1:nameEnd], attrs: attrs, empty: empty, text: text}
}

func tagEnd(rest string) int {
	var quote byte
	for i := 1; i < len(rest); i++ {
		c := rest[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case strings.IndexByte(xmlQuotes, c) >= 0:
			quote = c
		case c == xmlClose:
			return i
		}
	}
	return len(rest) - 1
}

func (s *xmlScanner) skipPast(marker string) {
	end := strings.Index(s.src[s.at:], marker)
	if end < 0 {
		s.at = len(s.src)
		return
	}
	s.at += end + len(marker)
}

func (s *xmlScanner) skipElement(t xmlToken) {
	if t.empty {
		return
	}
	for depth := 1; depth > 0; {
		switch next := s.next(); next.kind {
		case xmlEOF:
			return
		case xmlStart:
			if !next.empty {
				depth++
			}
		case xmlEnd:
			depth--
		}
	}
}

func attr(attrs, name string) (string, bool) {
	for rest := attrs; ; {
		rest = strings.TrimLeft(rest, xmlNameEnd)
		eq := strings.IndexByte(rest, xmlAssign)
		if eq < 0 {
			return token.TextNone, false
		}
		key := strings.TrimSpace(rest[:eq])
		rest = strings.TrimLeft(rest[eq+1:], xmlNameEnd)
		if rest == token.TextNone {
			return token.TextNone, false
		}
		quote := rest[0]
		end := strings.IndexByte(rest[1:], quote) + 1
		if end <= 0 {
			return token.TextNone, false
		}
		if key == name {
			return html.UnescapeString(rest[1:end]), true
		}
		rest = rest[end+1:]
	}
}
