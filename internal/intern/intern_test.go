package intern

import "testing"

func TestDedupe(t *testing.T) {
	s := New()
	var text []byte
	var at [4]uint32
	for i, word := range []string{"App", "Model", "App", "Mod"} {
		start := len(text)
		text, at[i] = s.Dedupe(append(text, word...), start)
	}
	if string(text) != "AppModelMod" || at != [4]uint32{0, 3, 0, 8} {
		t.Errorf("text %q at %v", text, at)
	}
	start := len(text)
	text = append(text, "Model"...)
	s.Keep(text, start)
	if text, got := s.Dedupe(append(text, "Model"...), len(text)); got != 3 || string(text) != "AppModelModModel" {
		t.Errorf("after Keep: text %q at %d", text, got)
	}
	s.Reset()
	if _, got := s.Dedupe(append(text, "App"...), len(text)); got != uint32(len(text)) {
		t.Errorf("after Reset: App at %d", got)
	}
}
