package ast

import (
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

func (f *File) ReturnedArray() (Array, bool) {
	for _, stmt := range f.Program().Stmts().All() {
		if ret, ok := As[Return](stmt); ok {
			return As[Array](ret.Value())
		}
	}
	return Array{}, false
}

func StringValue(e Expr, src string) (string, bool) {
	lit, ok := As[Literal](e)
	if !ok || lit.Token() != token.ConstantString {
		return "", false
	}
	return lexer.Unquote(lit.Span().Text(src))
}
