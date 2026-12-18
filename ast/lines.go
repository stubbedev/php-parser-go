package ast

import (
	"sort"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/stubbedev/php-parser-go/token"
)

type Lines []uint32

func NewLines(src string) Lines {
	starts := make(Lines, 1, len(src)/32+1)
	for i := strings.IndexByte(src, token.CharNewline); i >= 0; {
		starts = append(starts, uint32(i+1))
		next := strings.IndexByte(src[i+1:], token.CharNewline)
		if next < 0 {
			break
		}
		i += next + 1
	}
	return starts
}

func (l Lines) Position(offset uint32) (line, col int) {
	line = sort.Search(len(l), func(i int) bool { return l[i] > offset }) - 1
	return line, int(offset - l[line])
}

func (l Lines) Offset(line, col, size int) (off uint32, inside bool) {
	if line >= len(l) {
		return uint32(size), false
	}
	inside = line >= 0 && col >= 0
	line, col = max(line, 0), max(col, 0)
	end := l.end(line, size)
	return min(l[line]+uint32(col), end), inside
}

func (l Lines) end(line, size int) uint32 {
	if line+1 < len(l) {
		return l[line+1] - 1
	}
	return uint32(size)
}

func (l Lines) UTF16Position(src string, offset uint32) (line, col int) {
	line, _ = l.Position(offset)
	return line, utf16Units(src[l[line]:offset])
}

func (l Lines) UTF16Offset(src string, line, col int) (off uint32, inside bool) {
	if line >= len(l) {
		return uint32(len(src)), false
	}
	inside = line >= 0 && col >= 0
	line, col = max(line, 0), max(col, 0)
	text := src[l[line]:l.end(line, len(src))]
	return l[line] + uint32(utf16Prefix(text, col)), inside
}

func utf16Units(s string) int {
	units := 0
	for i := 0; i < len(s); {
		if s[i] < utf8.RuneSelf {
			units++
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		units += utf16.RuneLen(r)
		i += size
	}
	return units
}

func utf16Prefix(s string, units int) int {
	i := 0
	for i < len(s) && units > 0 {
		if s[i] < utf8.RuneSelf {
			units--
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		w := utf16.RuneLen(r)
		if w > units {
			break
		}
		units -= w
		i += size
	}
	return i
}
