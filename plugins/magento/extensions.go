package magento

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	getWord         = "get"
	createMethod    = "create"
	getObjectMethod = "getObject"
	magicSet        = "set"
	magicUnset      = "uns"
	magicHas        = "has"
	magicPrefix     = 3
	indexParam      = "index"
	valueParam      = "value"
)

var objectManagerCallees = []analyzer.Callee{
	{Class: classObjectManager, Name: getWord},
	{Class: classObjectManager, Name: createMethod},
	{Class: classTestObjectManager, Name: getObjectMethod},
}

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	return analyzer.Extensions{
		ReturnTypes: []analyzer.ReturnTypeExtension{&objectManager{cb: cb, app: app, resolved: map[string]string{}}},
		Methods:     []analyzer.MethodsExtension{dataObject{}},
	}
}

type objectManager struct {
	cb       *codex.Codebase
	app      *App
	resolved map[string]string
	key      []byte
}

func (*objectManager) Callees() []analyzer.Callee { return objectManagerCallees }

func (o *objectManager) ReturnType(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	switch arg := c.Args[0]; arg.Kind() {
	case types.KindClassStringLit:
		return c.Arena.Named(o.implementation(arg.Class()), types.Exact), true
	case types.KindStringLit:
		k, ok := o.cb.Class(className(arg.Literal()))
		if !ok {
			return types.Type{}, false
		}
		return c.Arena.Named(o.implementation(k.Name()), types.Exact), true
	}
	return types.Type{}, false
}

func (o *objectManager) implementation(name string) string {
	o.key = token.AppendLowerASCII(o.key[:0], name)
	if impl, ok := o.resolved[string(o.key)]; ok {
		return impl
	}
	key := string(o.key)
	impl := name
	for range len(o.app.preferences) {
		next, ok := o.app.preferences[token.ToLowerASCII(impl)]
		if !ok {
			break
		}
		k, ok := o.cb.Class(next)
		if !ok || !k.Extends(impl) || token.EqualFoldASCII(k.Name(), impl) {
			break
		}
		impl = k.Name()
	}
	impl = strings.Clone(impl)
	o.resolved[key] = impl
	return impl
}

type dataObject struct{}

func (dataObject) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if len(x.Name) <= magicPrefix || !x.Class.Extends(classDataObject) {
		return types.Type{}, false
	}
	switch x.Name[:magicPrefix] {
	case getWord:
		return accessor(dst, indexParam, dst.Mixed(types.MixedAny)), true
	case magicSet:
		return accessor(dst, valueParam, x.Receiver), true
	case magicUnset:
		return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: x.Receiver}), true
	case magicHas:
		return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: dst.Bool()}), true
	}
	return types.Type{}, false
}

func accessor(dst *types.Arena, param string, returns types.Type) types.Type {
	params := [...]types.Type{dst.Param(types.ParamSpec{Type: dst.Mixed(types.MixedAny), Name: param, Optional: true})}
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params[:], Return: returns})
}
