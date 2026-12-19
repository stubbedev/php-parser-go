package lexer

import (
	"reflect"
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/edittest"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	relexCases           = "relex.txt"
	andBack              = " and back"
	fuzzEditName         = "edit"
	errClaimsChanged     = "%s: %+v claims tokens that changed"
	errTokensDiffer      = "%s: relexed tokens differ from a fresh lex of\n%s"
	errCheckpointsDiffer = "%s: relexed checkpoints differ from a fresh lex of\n%s"
	errSyntaxTokens      = "%q in mode %d: got %v, want %v"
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
		t.Errorf(errClaimsChanged, name, unchanged)
	}
	if !reflect.DeepEqual(got.Tokens, want.Tokens) {
		t.Errorf(errTokensDiffer, name, after)
	}
	if !reflect.DeepEqual(got.Checkpoints, want.Checkpoints) {
		t.Errorf(errCheckpointsDiffer, name, after)
	}
	return got
}

func TestSyntaxTokensAreTheSyntaxTokens(t *testing.T) {
	for _, src := range casefile.Strings(t, snippetCases) {
		for mode, lex := range map[Mode]func([]Token, string, token.Version) []Token{ModeFile: AppendSyntax, ModeCode: AppendSyntaxCode} {
			if got, want := (Syntax{}).Lex(src, token.Latest, mode).Tokens, lex(nil, src, token.Latest); !reflect.DeepEqual(got, want) {
				t.Errorf(errSyntaxTokens, src, mode, got, want)
			}
		}
	}
}

func TestRelexMatchesLex(t *testing.T) {
	for _, c := range casefile.Fixed(t, relexCases, 3) {
		name, before, after := c[0], c[1], c[2]
		for _, mode := range []Mode{ModeFile, ModeCode} {
			old := Syntax{}.Lex(before, token.Latest, mode)
			back := checkRelex(t, name, old, before, after, mode)
			checkRelex(t, name+andBack, back, after, before, mode)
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
	for _, src := range casefile.Strings(f, snippetCases) {
		f.Add(src, uint16(len(src)/2), uint8(1), semicolon)
	}
	f.Fuzz(func(t *testing.T, src string, at uint16, cut uint8, insert string) {
		after := edittest.Clamped(src, at, cut, insert).Apply(src)
		checkRelex(t, fuzzEditName, Syntax{}.Lex(src, token.Latest, ModeFile), src, after, ModeFile)
	})
}
