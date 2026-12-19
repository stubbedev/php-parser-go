package intern

import (
	"strconv"
	"testing"
)

const (
	wordApp       = "App"
	wordModel     = "Model"
	wordMod       = "Mod"
	errDedupe     = "text %q at %v"
	errAfterKeep  = "after Keep: text %q at %d"
	errAfterReset = "after Reset: " + wordApp + " at %d"
	errRepeat     = "word %d again at %d, first at %d"
	manyWords     = 10 * initialSlots
	resets        = 3
)

func TestDedupeAcrossGrowthAndResets(t *testing.T) {
	s := New()
	for range resets {
		var text []byte
		first := make([]uint32, manyWords)
		for i := range 2 * manyWords {
			start := len(text)
			var at uint32
			text, at = s.Dedupe(strconv.AppendInt(text, int64(i%manyWords), 10), start)
			if i < manyWords {
				first[i] = at
			} else if at != first[i-manyWords] {
				t.Errorf(errRepeat, i-manyWords, at, first[i-manyWords])
			}
		}
		s.Reset()
	}
}

func TestDedupe(t *testing.T) {
	s := New()
	var text []byte
	var at [4]uint32
	for i, word := range []string{wordApp, wordModel, wordApp, wordMod} {
		start := len(text)
		text, at[i] = s.Dedupe(append(text, word...), start)
	}
	if string(text) != wordApp+wordModel+wordMod || at != [4]uint32{0, 3, 0, 8} {
		t.Errorf(errDedupe, text, at)
	}
	start := len(text)
	text = append(text, wordModel...)
	s.Keep(text, start)
	if text, got := s.Dedupe(append(text, wordModel...), len(text)); got != 3 || string(text) != wordApp+wordModel+wordMod+wordModel {
		t.Errorf(errAfterKeep, text, got)
	}
	s.Reset()
	if _, got := s.Dedupe(append(text, wordApp...), len(text)); got != uint32(len(text)) {
		t.Errorf(errAfterReset, got)
	}
}
