package lexer

import (
	"reflect"
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/edittest"
	"github.com/stubbedev/php-parser-go/token"
)

func checkRelex(t *testing.T, name string, old Syntax, before, after string, mode Mode) Syntax {
	t.Helper()
	got, unchanged := Syntax{}.Relex(old, Diff(before, after), after, token.Latest, mode)
	want := Syntax{}.Lex(after, token.Latest, mode)
	shift := Diff(before, after).Shift()
	moved := make([]Token, 0, unchanged.Tail)
	for _, tok := range old.Tokens[len(old.Tokens)-unchanged.Tail:] {
		moved = append(moved, Token{Kind: tok.Kind, Start: uint32(int(tok.Start) + shift), End: uint32(int(tok.End) + shift)})
	}
	if !slices.Equal(old.Tokens[:unchanged.Head], want.Tokens[:unchanged.Head]) || !slices.Equal(moved, want.Tokens[len(want.Tokens)-unchanged.Tail:]) {
		t.Errorf("%s: %+v claims tokens that changed", name, unchanged)
	}
	if !reflect.DeepEqual(got.Tokens, want.Tokens) {
		t.Errorf("%s: relexed tokens differ from a fresh lex of\n%s", name, after)
	}
	if !reflect.DeepEqual(got.Checkpoints, want.Checkpoints) {
		t.Errorf("%s: relexed checkpoints differ from a fresh lex of\n%s", name, after)
	}
	return got
}

func TestSyntaxTokensAreTheSyntaxTokens(t *testing.T) {
	for _, src := range snippets {
		for mode, lex := range map[Mode]func([]Token, string, token.Version) []Token{ModeFile: AppendSyntax, ModeCode: AppendSyntaxCode} {
			if got, want := (Syntax{}).Lex(src, token.Latest, mode).Tokens, lex(nil, src, token.Latest); !reflect.DeepEqual(got, want) {
				t.Errorf("%q in mode %d: got %v, want %v", src, mode, got, want)
			}
		}
	}
}

func TestRelexMatchesLex(t *testing.T) {
	cases := []struct {
		name, before, after string
	}{
		{"edit a statement", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n", "<?php\n$a = 1;\n$b = 22;\n$c = 3;\n"},
		{"open a string", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n", "<?php\n$a = 1;\n$b = '2;\n$c = 3;\n"},
		{"close a string", "<?php\n$a = 1;\n$b = '2;\n$c = 3;\n", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n"},
		{"open a heredoc", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\nEOT;\n$d = 4;\n", "<?php\n$a = 1;\n$b = <<<EOT\n$c = 3;\nEOT;\n$d = 4;\n"},
		{"halt", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n", "<?php\n$a = 1;\n__halt_compiler();\n$c = 3;\n"},
		{"unhalt", "<?php\n$a = 1;\n__halt_compiler();\n$c = 3;\n", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n"},
		{"close the tag", "<?php\n$a = 1;\n$b = 2;\n$c = 3;\n", "<?php\n$a = 1;\n?>\n$c = 3;\n"},
		{"arrow", "<?php\n$a = 1;\n$b->c;\nclass D {}\n", "<?php\n$a = 1;\n$b->\nclass D {}\n"},
		{"to empty", "<?php\n$a = 1;\n", ""},
	}
	for _, c := range cases {
		for _, mode := range []Mode{ModeFile, ModeCode} {
			old := Syntax{}.Lex(c.before, token.Latest, mode)
			back := checkRelex(t, c.name, old, c.before, c.after, mode)
			checkRelex(t, c.name+" and back", back, c.after, c.before, mode)
		}
	}
}

func TestRelexMatchesLexOnEditedCorpus(t *testing.T) {
	edittest.Corpus(t, func(path string, versions []string) {
		s := Syntax{}.Lex(versions[0], token.Latest, ModeFile)
		for i, after := range versions[1:] {
			s = checkRelex(t, path, s, versions[i], after, ModeFile)
		}
	})
}

func FuzzRelex(f *testing.F) {
	for _, src := range snippets {
		f.Add(src, uint16(len(src)/2), uint8(1), ";")
	}
	f.Fuzz(func(t *testing.T, src string, at uint16, cut uint8, insert string) {
		after := edittest.Clamped(src, at, cut, insert).Apply(src)
		checkRelex(t, "edit", Syntax{}.Lex(src, token.Latest, ModeFile), src, after, ModeFile)
	})
}
