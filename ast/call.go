package ast

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

func FunctionName(src string, call Call) string {
	return ClassName(src, call.Callee())
}

func ArgsOf(n Node) ArgList {
	switch n.Kind() {
	case KindCall:
		return Narrow[Call](n).Args()
	case KindMethodCall:
		return Narrow[MethodCall](n).Args()
	case KindStaticCall:
		return Narrow[StaticCall](n).Args()
	case KindNew:
		return Narrow[New](n).Args()
	}
	return ArgList{}
}

func ClassName(src string, e Expr) string {
	name, ok := As[ConstFetch](e)
	if !ok {
		return token.TextNone
	}
	return strings.TrimPrefix(name.Name().Span().Text(src), string(token.CharBackslash))
}

func MethodName(src string, call Expr) string {
	_, name, _ := MemberAccess(call.Node())
	if id, ok := As[IdentifierExpr](name); ok {
		return id.Span().Text(src)
	}
	return token.TextNone
}
