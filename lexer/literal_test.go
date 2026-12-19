package lexer

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	literalEndCases  = "literal_ends.txt"
	wholeLiteralsSrc = "<?php $a = \"x {$b} y\" . <<<EOT\n$c\nEOT;"
	wholeLiteralsOut = "whole_literals.txt"
	errLiteralEnd    = "%q: got %q, want %q"
	errWholeLiterals = "got %q, want %q"
)

func TestLiteralEnd(t *testing.T) {
	for _, c := range casefile.Fixed(t, literalEndCases, 2) {
		src, want := c[0], c[1]
		toks := Lex(src, token.Latest)
		open := 0
		for !OpensLiteral(toks[open].Kind) {
			open++
		}
		end := LiteralEnd(toks, open)
		if got := src[toks[open].Start:toks[end].End]; got != want {
			t.Errorf(errLiteralEnd, src, got, want)
		}
	}
}

func TestWholeLiterals(t *testing.T) {
	var got []string
	for _, tok := range WholeLiterals(Significant(Lex(wholeLiteralsSrc, token.Latest))) {
		got = append(got, tok.Text(wholeLiteralsSrc))
	}
	want := casefile.Strings(t, wholeLiteralsOut)
	if !slices.Equal(got, want) {
		t.Errorf(errWholeLiterals, got, want)
	}
}
