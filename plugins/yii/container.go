package yii

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	createObjectMethod = "createObject"
	getMethod          = "get"
	getIdentityMethod  = "getIdentity"
)

func (r *resolver) containerReturns() []extension.Return {
	return []extension.Return{
		{On: []analyzer.Callee{{Class: classBaseYii, Name: createObjectMethod}, {Class: classContainer, Name: getMethod}, {Class: extension.ClassPsrContainer, Name: getMethod}}, Of: r.instance},
		{On: extension.Callees(classModule, getMethod), Of: r.located},
		{On: extension.Callees(classWebUser, getIdentityMethod), Of: r.identity},
	}
}

func (r *resolver) instance(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	id, ok := r.requested(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	if k, ok := r.cb.Class(id); ok {
		return c.Arena.Named(k.Name(), types.Exact), true
	}
	class, ok := r.app.definitions[id]
	if !ok {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}

func (r *resolver) requested(arg types.Type) (string, bool) {
	if id, ok := classLiteral(arg); ok {
		return id, true
	}
	if arg.Kind() != types.KindShape {
		return token.TextNone, false
	}
	for item := range arg.Elems() {
		key := item.Key()
		if key.Kind() == types.KindStringLit && (key.Literal() == classKey || key.Literal() == legacyClassKey) {
			return classLiteral(item.Value())
		}
	}
	return token.TextNone, false
}

func (r *resolver) located(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok || !k.Extends(classModule) {
		return types.Type{}, false
	}
	t, ok := r.component(k, c.Args[0].Literal())
	if !ok {
		return types.Type{}, false
	}
	if len(c.Args) > 1 && c.Args[1].Kind() == types.KindFalse {
		return c.Arena.Union(c.Arena.Import(t), c.Arena.Null()), true
	}
	return c.Arena.Import(t), true
}

func (r *resolver) identity(c analyzer.Call) (types.Type, bool) {
	t, ok := r.objects(r.app.identities)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(c.Arena.Import(t), c.Arena.Null()), true
}
