package nette

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	neonComment    = '#'
	neonItem       = '-'
	neonColon      = ':'
	neonSingle     = '\''
	neonDouble     = '"'
	neonSpace      = ' '
	neonTab        = '\t'
	neonOpenParen  = '('
	neonCloseParen = ')'
	neonOpenSquare = '['
	neonCloseSq    = ']'
	neonOpenBrace  = '{'
	neonCloseBrace = '}'
	neonNewline    = "\n"
	neonBlank      = " \t\r"
	noParent       = -1
)

type neonEntry struct {
	parent int
	key    string
	value  string
	item   bool
}

type neonLevel struct {
	indent int
	entry  int
}

func parseNeon(src string) []neonEntry {
	var entries []neonEntry
	var stack []neonLevel
	for line := range strings.SplitSeq(src, neonNewline) {
		content := strings.TrimRight(stripComment(line), neonBlank)
		indent := len(content) - len(strings.TrimLeft(content, neonBlank))
		content = content[indent:]
		if content == token.TextNone {
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		parent := noParent
		if len(stack) > 0 {
			parent = stack[len(stack)-1].entry
		}
		if rest, ok := listItem(content); ok {
			entries = append(entries, neonEntry{parent: parent, item: true})
			item := len(entries) - 1
			stack = append(stack, neonLevel{indent, item})
			if rest == token.TextNone {
				continue
			}
			key, value, mapped := splitKey(rest)
			if !mapped {
				entries[item].value = unquote(rest)
				continue
			}
			entries = append(entries, neonEntry{parent: item, key: key, value: value})
			stack = append(stack, neonLevel{indent + len(content) - len(rest), len(entries) - 1})
			continue
		}
		key, value, mapped := splitKey(content)
		if !mapped {
			entries = append(entries, neonEntry{parent: parent, value: unquote(content)})
		} else {
			entries = append(entries, neonEntry{parent: parent, key: key, value: value})
		}
		stack = append(stack, neonLevel{indent, len(entries) - 1})
	}
	return entries
}

func listItem(content string) (string, bool) {
	if content[0] != neonItem {
		return token.TextNone, false
	}
	if len(content) == 1 {
		return token.TextNone, true
	}
	if !blank(content[1]) {
		return token.TextNone, false
	}
	return strings.TrimLeft(content[1:], neonBlank), true
}

func stripComment(line string) string {
	at := unquoted(line, func(i, _ int) bool {
		return line[i] == neonComment && (i == 0 || blank(line[i-1]))
	})
	return line[:at]
}

func splitKey(content string) (string, string, bool) {
	at := unquoted(content, func(i, depth int) bool {
		return content[i] == neonColon && depth == 0 && (i+1 == len(content) || blank(content[i+1]))
	})
	if at == len(content) {
		return token.TextNone, token.TextNone, false
	}
	return unquote(strings.TrimRight(content[:at], neonBlank)), unquote(strings.TrimLeft(content[at+1:], neonBlank)), true
}

func blank(c byte) bool { return c == neonSpace || c == neonTab }

func unquoted(s string, match func(i, depth int) bool) int {
	var quote byte
	depth := 0
	for i := range len(s) {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == neonSingle || c == neonDouble:
			quote = c
		case match(i, depth):
			return i
		case c == neonOpenParen || c == neonOpenSquare || c == neonOpenBrace:
			depth++
		case c == neonCloseParen || c == neonCloseSq || c == neonCloseBrace:
			depth--
		}
	}
	return len(s)
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == neonSingle || s[0] == neonDouble) && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
