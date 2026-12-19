package lexer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	escapeNewline        = 'n'
	escapeTab            = 't'
	escapeCarriageReturn = 'r'
	escapeVerticalTab    = 'v'
	escapeFormFeed       = 'f'
	escapeEscape         = 'e'
	escapeHex            = 'x'
	escapeUnicode        = 'u'
	maxOctalEscapeDigits = 3
	octalDigitBits       = 3
	utf8ThreeByteLead    = 0xE0
	utf8Continuation     = 0x80
	utf8ContinuationMask = 0x3F
	utf8ContinuationBits = 6
)

var doubleQuotedEscapes = map[byte]byte{
	token.CharBackslash:   token.CharBackslash,
	token.CharDoubleQuote: token.CharDoubleQuote,
	token.CharDollar:      token.CharDollar,
	escapeNewline:         token.CharNewline,
	escapeTab:             token.CharTab,
	escapeCarriageReturn:  token.CharCarriageReturn,
	escapeVerticalTab:     token.CharVerticalTab,
	escapeFormFeed:        token.CharFormFeed,
	escapeEscape:          token.CharEscape,
}

func Unquote(lit string) (string, bool) {
	if len(lit) < 2 || (lit[0] != token.CharSingleQuote && lit[0] != token.CharDoubleQuote) || lit[len(lit)-1] != lit[0] {
		return token.TextNone, false
	}
	body := lit[1 : len(lit)-1]
	if lit[0] == token.CharSingleQuote {
		return singleQuotedValue(body), true
	}
	var out strings.Builder
	out.Grow(len(body))
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c == token.CharDollar {
			return token.TextNone, false
		}
		if c != token.CharBackslash || i+1 == len(body) {
			out.WriteByte(c)
			continue
		}
		next := body[i+1]
		if decoded, ok := doubleQuotedEscapes[next]; ok {
			out.WriteByte(decoded)
			i++
			continue
		}
		n, width, valid := escapedNumber(body[i+1:])
		if !valid {
			return token.TextNone, false
		}
		if width > 0 {
			out.WriteString(n)
			i += width
			continue
		}
		out.WriteByte(c)
	}
	return out.String(), true
}

func singleQuotedValue(body string) string {
	if strings.IndexByte(body, token.CharBackslash) < 0 {
		return body
	}
	var out strings.Builder
	out.Grow(len(body))
	for i := 0; i < len(body); i++ {
		if body[i] == token.CharBackslash && i+1 < len(body) && (body[i+1] == token.CharBackslash || body[i+1] == token.CharSingleQuote) {
			i++
		}
		out.WriteByte(body[i])
	}
	return out.String()
}

func escapedNumber(s string) (string, int, bool) {
	switch {
	case isOctalDigit(s[0]):
		var v byte
		end := 0
		for end < len(s) && end < maxOctalEscapeDigits && isOctalDigit(s[end]) {
			v = v<<octalDigitBits | (s[end] - token.CharDigitZero)
			end++
		}
		return string([]byte{v}), end, true
	case s[0] == escapeHex && len(s) > 1 && isHexDigit(s[1]):
		end := 2
		if end < len(s) && isHexDigit(s[end]) {
			end++
		}
		v, _ := strconv.ParseUint(s[1:end], baseHex, 8)
		return string([]byte{byte(v)}), end, true
	case s[0] == escapeUnicode && len(s) > 1 && s[1] == token.CharLeftBrace:
		return codepoint(s)
	}
	return token.TextNone, 0, true
}

func codepoint(s string) (string, int, bool) {
	closing := strings.IndexByte(s, token.CharRightBrace)
	if closing < 0 {
		return token.TextNone, 0, false
	}
	v, err := strconv.ParseUint(s[2:closing], baseHex, 32)
	if err != nil || v > unicode.MaxRune {
		return token.TextNone, 0, false
	}
	if utf16.IsSurrogate(rune(v)) {
		return string([]byte{
			utf8ThreeByteLead | byte(v>>(2*utf8ContinuationBits)),
			utf8Continuation | byte(v>>utf8ContinuationBits)&utf8ContinuationMask,
			utf8Continuation | byte(v)&utf8ContinuationMask,
		}), closing + 1, true
	}
	return string(rune(v)), closing + 1, true
}
