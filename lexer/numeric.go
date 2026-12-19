package lexer

import "github.com/stubbedev/php-parser-go/token"

func IsNumeric(s string) bool {
	i := skipNumericSpace(s, 0)
	if i < len(s) && (s[i] == token.CharPlus || s[i] == token.CharMinus) {
		i++
	}
	whole := digitsFrom(s, i)
	i += whole
	fraction := 0
	if i < len(s) && s[i] == token.CharDot {
		fraction = digitsFrom(s, i+1)
		i += 1 + fraction
	}
	if whole == 0 && fraction == 0 {
		return false
	}
	if i < len(s) && token.LowerASCII(s[i]) == exponentMarker {
		j := i + 1
		if j < len(s) && (s[j] == token.CharPlus || s[j] == token.CharMinus) {
			j++
		}
		exponent := digitsFrom(s, j)
		if exponent == 0 {
			return false
		}
		i = j + exponent
	}
	return skipNumericSpace(s, i) == len(s)
}

func digitsFrom(s string, i int) int {
	n := 0
	for i+n < len(s) && isDigit(s[i+n]) {
		n++
	}
	return n
}

func skipNumericSpace(s string, i int) int {
	for i < len(s) {
		switch s[i] {
		case token.CharSpace, token.CharTab, token.CharNewline, token.CharCarriageReturn, token.CharVerticalTab, token.CharFormFeed:
			i++
		default:
			return i
		}
	}
	return i
}
