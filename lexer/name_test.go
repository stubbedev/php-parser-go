package lexer

import "testing"

func TestLastSegment(t *testing.T) {
	for name, want := range map[string]string{
		"View":                             "View",
		`Facades\View`:                     "View",
		`\Illuminate\Support\Facades\View`: "View",
		`\view`:                            "view",
		"":                                 "",
	} {
		if got := LastSegment(name); got != want {
			t.Errorf("LastSegment(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestIsLabel(t *testing.T) {
	for s, want := range map[string]bool{"Foo": true, "_x1": true, "Ünï": true, "": false, "1x": false, "my-file": false, `A\B`: false} {
		if got := IsLabel(s); got != want {
			t.Errorf("IsLabel(%q) = %t, want %t", s, got, want)
		}
	}
}
