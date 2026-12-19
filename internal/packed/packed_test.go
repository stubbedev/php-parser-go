package packed

import (
	"slices"
	"testing"
)

const (
	packedText = "abc"
	errCut     = "got %v %v %q"
	errNoPanic = "cutting past the block did not panic"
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
