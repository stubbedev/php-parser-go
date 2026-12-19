package packed

import (
	"slices"
	"testing"
)

const (
	packedText    = "abc"
	errCut        = "got %v %v %q"
	errNoPanic    = "cutting past the block did not panic"
	errReserve    = "Reserve(%d) gave length %d, capacity %d"
	reserveLength = 10
)

type pair struct {
	a uint32
	b uint8
}

func TestCutReadsWhatWasCopied(t *testing.T) {
	pairs := []pair{{1, 2}, {3, 4}}
	words := []uint16{5, 6, 7}
	text := packedText
	block := Block(Size[pair](2) + Size[uint16](3) + len(text))
	at := copy(block, Bytes(pairs))
	at += copy(block[at:], Bytes(words))
	copy(block[at:], text)
	var gotPairs []pair
	var gotWords []uint16
	rest := Cut(&gotWords, Cut(&gotPairs, block, 2), 3)
	if !slices.Equal(gotPairs, pairs) || !slices.Equal(gotWords, words) || Text(rest) != text {
		t.Errorf(errCut, gotPairs, gotWords, Text(rest))
	}
}

func TestCutRefusesShortBodies(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error(errNoPanic)
		}
	}()
	var dst []pair
	Cut(&dst, Block(4), 1)
}

func TestReserveGrowsAtLeastTwofold(t *testing.T) {
	s := make([]pair, reserveLength)
	for _, n := range []int{1, 2 * reserveLength} {
		got := Reserve(s, n)
		if len(got) != len(s) || cap(got) < len(s)+max(n, len(s)) {
			t.Errorf(errReserve, n, len(got), cap(got))
		}
	}
	if got := Reserve(s[:0], reserveLength); cap(got) != cap(s) {
		t.Errorf(errReserve, reserveLength, len(got), cap(got))
	}
}
