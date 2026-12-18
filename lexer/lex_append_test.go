package lexer

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

func TestAppendLexIsLexIntoAReusedBuffer(t *testing.T) {
	var buf []Token
	all := append(append(append([]string{}, snippets...), malformedSnippets...), "", "<?php __halt_compiler(); raw", "$a = f(); // a snippet", "<p>html</p>")
	for _, src := range all {
		buf = AppendLex(buf[:0], src, token.Latest)
		if want := Lex(src, token.Latest); !slices.Equal(buf, want) {
			t.Errorf("AppendLex(%q) = %v, want %v", src, buf, want)
		}
		buf = AppendLexCode(buf[:0], src, token.Latest)
		if want := LexCode(src, token.Latest); !slices.Equal(buf, want) {
			t.Errorf("AppendLexCode(%q) = %v, want %v", src, buf, want)
		}
		buf = AppendLexSource(buf[:0], src, token.Latest)
		if want := LexSource(src, token.Latest); !slices.Equal(buf, want) {
			t.Errorf("AppendLexSource(%q) = %v, want %v", src, buf, want)
		}
	}
	for _, src := range all {
		code := AppendLexCode(nil, src, token.Latest)
		for _, c := range []struct {
			name      string
			got, want []Token
		}{
			{"AppendSyntax", AppendSyntax(buf[:0], src, token.Latest), withoutWhitespace(Lex(src, token.Latest))},
			{"AppendSyntaxCode", AppendSyntaxCode(nil, src, token.Latest), withoutWhitespace(code)},
		} {
			if !slices.Equal(c.got, c.want) {
				t.Errorf("%s(%q) = %v, want %v", c.name, src, c.got, c.want)
			}
		}
	}
	kept := []Token{{Kind: token.Comment, Start: 0, End: 2}}
	got := AppendLex(kept, "<?php $a;", token.Latest)
	if want := append([]Token{kept[0]}, Lex("<?php $a;", token.Latest)...); !slices.Equal(got, want) {
		t.Errorf("AppendLex keeps the tokens already in dst: %v, want %v", got, want)
	}
}

func withoutWhitespace(tokens []Token) []Token {
	return slices.DeleteFunc(tokens, func(t Token) bool { return t.Kind == token.Whitespace })
}
