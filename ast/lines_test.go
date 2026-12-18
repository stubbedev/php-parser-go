package ast

import "testing"

func TestLinesPosition(t *testing.T) {
	lines := NewLines("ab\ncd\n\nef")
	for offset, want := range map[uint32][2]int{0: {0, 0}, 2: {0, 2}, 3: {1, 0}, 5: {1, 2}, 6: {2, 0}, 7: {3, 0}, 9: {3, 2}} {
		if line, col := lines.Position(offset); [2]int{line, col} != want {
			t.Errorf("%d: %d:%d, want %v", offset, line, col, want)
		}
	}
	if got := NewLines(""); len(got) != 1 {
		t.Errorf("empty source has one line, got %v", got)
	}
}

func TestLinesOffsetStaysOnItsLine(t *testing.T) {
	src := "ab\ncd\n\nef"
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
		if got, inside := lines.Offset(c.line, c.col, len(src)); got != c.want || inside != c.inside {
			t.Errorf("%d:%d: %d %v, want %d %v", c.line, c.col, got, inside, c.want, c.inside)
		}
	}
}

func TestLinesUTF16(t *testing.T) {
	src := "aé😀b\nx\r\ny"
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
			t.Errorf("position of %d: %d:%d, want %d:%d", c.offset, line, col, c.line, c.col)
		}
		if off, inside := lines.UTF16Offset(src, c.line, c.col); off != c.offset || !inside {
			t.Errorf("offset of %d:%d: %d %v, want %d", c.line, c.col, off, inside, c.offset)
		}
	}
	for _, c := range []struct {
		line, col int
		want      uint32
		inside    bool
	}{
		{0, 3, 3, true},
		{0, 99, 8, true},
		{1, 99, 11, true},
		{3, 0, uint32(len(src)), false},
		{-1, 0, 0, false},
	} {
		if off, inside := lines.UTF16Offset(src, c.line, c.col); off != c.want || inside != c.inside {
			t.Errorf("offset of %d:%d: %d %v, want %d %v", c.line, c.col, off, inside, c.want, c.inside)
		}
	}
}
