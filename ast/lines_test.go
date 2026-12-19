package ast

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	linesSource      = "ab\ncd\n\nef"
	lineBreaksSource = "a\rb\r\nc\n\rd"
	utf16Source      = "aé😀b\nx\r\ny"
	errPosition      = "%d: %d:%d, want %v"
	errLineStarts    = "line starts of %q: %v, want %v"
	errEndOfLine     = "end of line %d: %d, want %d"
	errEmptySource   = "empty source has one line, got %v"
	errOffset        = "%d:%d: %d %v, want %d %v"
	errUTF16Position = "position of %d: %d:%d, want %d:%d"
	errUTF16Offset   = "offset of %d:%d: %d %v, want %d"
	errUTF16OffsetIn = "offset of %d:%d: %d %v, want %d %v"
)

func TestLinesPosition(t *testing.T) {
	lines := NewLines(linesSource)
	for offset, want := range map[uint32][2]int{0: {0, 0}, 2: {0, 2}, 3: {1, 0}, 5: {1, 2}, 6: {2, 0}, 7: {3, 0}, 9: {3, 2}} {
		if line, col := lines.Position(offset); [2]int{line, col} != want {
			t.Errorf(errPosition, offset, line, col, want)
		}
	}
	src := lineBreaksSource
	if got, want := NewLines(src), (Lines{0, 2, 5, 7, 8}); !slices.Equal(got, want) {
		t.Errorf(errLineStarts, src, got, want)
	}
	for line, want := range []uint32{1, 3, 6, 7, 9} {
		if got, _ := NewLines(src).Offset(src, line, 99); got != want {
			t.Errorf(errEndOfLine, line, got, want)
		}
	}
	if got := NewLines(token.TextNone); len(got) != 1 {
		t.Errorf(errEmptySource, got)
	}
}

func TestLinesOffsetStaysOnItsLine(t *testing.T) {
	src := linesSource
	lines := NewLines(src)
	for _, c := range []struct {
		line, col int
		want      uint32
		inside    bool
	}{
		{0, 0, 0, true},
		{0, 2, 2, true},
		{0, 9, 2, true},
		{1, 1, 4, true},
		{2, 5, 6, true},
		{3, 9, 9, true},
		{4, 0, 9, false},
		{-1, 0, 0, false},
		{0, -1, 0, false},
	} {
		if got, inside := lines.Offset(src, c.line, c.col); got != c.want || inside != c.inside {
			t.Errorf(errOffset, c.line, c.col, got, inside, c.want, c.inside)
		}
	}
}

func TestLinesUTF16(t *testing.T) {
	src := utf16Source
	lines := NewLines(src)
	for _, c := range []struct {
		offset    uint32
		line, col int
	}{
		{0, 0, 0},
		{1, 0, 1},
		{3, 0, 2},
		{7, 0, 4},
		{8, 0, 5},
		{9, 1, 0},
		{10, 1, 1},
		{12, 2, 0},
	} {
		if line, col := lines.UTF16Position(src, c.offset); line != c.line || col != c.col {
			t.Errorf(errUTF16Position, c.offset, line, col, c.line, c.col)
		}
		if off, inside := lines.UTF16Offset(src, c.line, c.col); off != c.offset || !inside {
			t.Errorf(errUTF16Offset, c.line, c.col, off, inside, c.offset)
		}
	}
	for _, c := range []struct {
		line, col int
		want      uint32
		inside    bool
	}{
		{0, 3, 3, true},
		{0, 99, 8, true},
		{1, 99, 10, true},
		{3, 0, uint32(len(src)), false},
		{-1, 0, 0, false},
	} {
		if off, inside := lines.UTF16Offset(src, c.line, c.col); off != c.want || inside != c.inside {
			t.Errorf(errUTF16OffsetIn, c.line, c.col, off, inside, c.want, c.inside)
		}
	}
}
