package intern

import "testing"

const (
	wordApp       = "App"
	wordModel     = "Model"
	wordMod       = "Mod"
	errDedupe     = "text %q at %v"
	errAfterKeep  = "after Keep: text %q at %d"
	errAfterReset = "after Reset: " + wordApp + " at %d"
)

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
