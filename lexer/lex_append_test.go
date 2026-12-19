package lexer

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	appendExtraCases     = "append_extra_sources.txt"
	keptSrc              = "<?php $a;"
	nameAppendSyntax     = "AppendSyntax"
	nameAppendSyntaxCode = "AppendSyntaxCode"
	errAppendLex         = "AppendLex(%q) = %v, want %v"
	errAppendLexCode     = "AppendLexCode(%q) = %v, want %v"
	errAppendLexSource   = "AppendLexSource(%q) = %v, want %v"
	errAppendSyntax      = "%s(%q) = %v, want %v"
	errKeepsDst          = "AppendLex keeps the tokens already in dst: %v, want %v"
)

func TestAppendLexIsLexIntoAReusedBuffer(t *testing.T) {
	var buf []Token
	all := snippetsAnd(t, snippetCases, malformedSnippetCases, appendExtraCases)
	for _, src := range all {
		buf = AppendLex(buf[:0], src, token.Latest)
		if want := Lex(src, token.Latest); !slices.Equal(buf, want) {
			t.Errorf(errAppendLex, src, buf, want)
		}
		buf = AppendLexCode(buf[:0], src, token.Latest)
		if want := LexCode(src, token.Latest); !slices.Equal(buf, want) {
			t.Errorf(errAppendLexCode, src, buf, want)
		}
		buf = AppendLexSource(buf[:0], src, token.Latest)
		if want := LexSource(src, token.Latest); !slices.Equal(buf, want) {
			t.Errorf(errAppendLexSource, src, buf, want)
		}
	}
	for _, src := range all {
		code := AppendLexCode(nil, src, token.Latest)
		for _, c := range []struct {
			name      string
			got, want []Token
		}{
			{nameAppendSyntax, AppendSyntax(buf[:0], src, token.Latest), withoutWhitespace(Lex(src, token.Latest))},
			{nameAppendSyntaxCode, AppendSyntaxCode(nil, src, token.Latest), withoutWhitespace(code)},
		} {
			if !slices.Equal(c.got, c.want) {
				t.Errorf(errAppendSyntax, c.name, src, c.got, c.want)
			}
		}
	}
	kept := []Token{{Kind: token.Comment, Start: 0, End: 2}}
	got := AppendLex(kept, keptSrc, token.Latest)
	if want := append([]Token{kept[0]}, Lex(keptSrc, token.Latest)...); !slices.Equal(got, want) {
		t.Errorf(errKeepsDst, got, want)
	}
}

func withoutWhitespace(tokens []Token) []Token {
	return slices.DeleteFunc(tokens, func(t Token) bool { return t.Kind == token.Whitespace })
}
