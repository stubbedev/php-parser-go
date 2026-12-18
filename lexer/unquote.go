package lexer

import (
	"strconv"
	"strings"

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
		return "", false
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
			return "", false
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
		if n, width := escapedNumber(body[i+1:]); width > 0 {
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

func escapedNumber(s string) (string, int) {
	switch {
	case isOctalDigit(s[0]):
		end := 1
		for end < len(s) && end < maxOctalEscapeDigits && isOctalDigit(s[end]) {
			end++
		}
		v, _ := strconv.ParseUint(s[:end], baseOctal, 16)
		return string([]byte{byte(v)}), end
	case s[0] == escapeHex && len(s) > 1 && isHexDigit(s[1]):
		end := 2
		if end < len(s) && isHexDigit(s[end]) {
			end++
		}
		v, _ := strconv.ParseUint(s[1:end], baseHex, 8)
		return string([]byte{byte(v)}), end
	case s[0] == escapeUnicode && len(s) > 2 && s[1] == token.CharLeftBrace:
		close := strings.IndexByte(s, token.CharRightBrace)
		if close < 0 {
			return "", 0
		}
		v, err := strconv.ParseUint(s[2:close], baseHex, 32)
		if err != nil {
			return "", 0
		}
		return string(rune(v)), close + 1
	}
	return "", 0
}
