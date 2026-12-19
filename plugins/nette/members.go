package nette

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	htmlGetter    = "get"
	htmlSetter    = "set"
	htmlAdder     = "add"
	htmlPrefixLen = 3
	eventPrefix   = "on"
	getterPrefix  = "get"
	isserPrefix   = "is"
	magicArgument = "args"
)

var universalCrates = [...]string{classDefaultTemplate, classRow, classActiveRow, classSessionSection, classSimpleIdentity, classHtml}

func (r resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	switch {
	case x.Class.Extends(classHtml):
		return htmlMethod(dst, x)
	case smart(x.Class) && strings.HasPrefix(x.Name, eventPrefix):
		if _, ok := x.Class.Property(x.Name); ok {
			return variadic(dst, dst.Void()), true
		}
	}
	return types.Type{}, false
}

func htmlMethod(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if len(x.Name) <= htmlPrefixLen {
		return types.Type{}, false
	}
	switch x.Name[:htmlPrefixLen] {
	case htmlGetter:
		return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: dst.Mixed(types.MixedAny)}), true
	case htmlSetter, htmlAdder:
		self := x.Receiver
		if self.Kind() != types.KindNamed {
			self = dst.Named(x.Class.Name(), types.Exact)
		}
		return variadic(dst, dst.Import(self)), true
	}
	return types.Type{}, false
}

func variadic(dst *types.Arena, ret types.Type) types.Type {
	rest := [...]types.Type{dst.Param(types.ParamSpec{Type: dst.Mixed(types.MixedAny), Name: magicArgument, Variadic: true, Optional: true})}
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: rest[:], Return: ret})
}

func smart(k codex.Class) bool { return k.Extends(classSmartObject) || k.Extends(classLegacyObject) }

func (r resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	for _, crate := range universalCrates {
		if x.Class.Extends(crate) {
			return dst.Mixed(types.MixedAny), true
		}
	}
	if !smart(x.Class) {
		return types.Type{}, false
	}
	for _, prefix := range [...]string{getterPrefix, isserPrefix} {
		if look, ok := x.Class.Method(prefix + x.Name); ok {
			return look.Type(dst), true
		}
	}
	return types.Type{}, false
}
