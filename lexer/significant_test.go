package lexer

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	triviaSrc      = "<?php /** d */ $a = 1; // c\n# h\n/* b */ ?>x"
	errSignificant = "got %v, want %v"
)

func TestSignificantDropsTrivia(t *testing.T) {
	var got []token.Kind
	for _, tok := range Significant(Lex(triviaSrc, token.Latest)) {
		got = append(got, tok.Kind)
	}
	want := []token.Kind{token.OpenTag, token.Variable, token.Equals, token.IntegerLiteral, token.Semicolon, token.CloseTag, token.InlineHTML}
	if !slices.Equal(got, want) {
		t.Errorf(errSignificant, got, want)
	}
}
