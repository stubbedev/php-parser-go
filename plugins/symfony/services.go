package symfony

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	getMethod          = "get"
	hasMethod          = "has"
	getParameterMethod = "getParameter"
	hasParameterMethod = "hasParameter"
	nullOnInvalid      = "NULL_ON_INVALID_REFERENCE"
)

func (r *resolver) containerReturns() []extension.Return {
	return []extension.Return{
		{On: []analyzer.Callee{{Class: extension.ClassPsrContainer, Name: getMethod}, {Class: classAbstractController, Name: getMethod}}, Of: r.get},
		{On: []analyzer.Callee{{Class: extension.ClassPsrContainer, Name: hasMethod}, {Class: classAbstractController, Name: hasMethod}}, Of: r.has},
		{On: []analyzer.Callee{
			{Class: classContainer, Name: getParameterMethod},
			{Class: classAbstractController, Name: getParameterMethod},
			{Class: classParameterBag, Name: getMethod},
		}, Of: r.getParameter},
		{On: []analyzer.Callee{{Class: classContainer, Name: hasParameterMethod}, {Class: classParameterBag, Name: hasMethod}}, Of: r.hasParameter},
	}
}

func (r *resolver) parameterBag(c analyzer.Call) bool {
	k, ok := r.cb.Class(c.Callee.Class)
	return ok && k.Extends(classContainerBag)
}

func (r *resolver) get(c analyzer.Call) (types.Type, bool) {
	if r.parameterBag(c) {
		return r.getParameter(c)
	}
	id, ok := textArg(c, 0)
	if !ok {
		return types.Type{}, false
	}
	t := r.service(id)
	if t.IsNil() {
		return types.Type{}, false
	}
	t = c.Arena.Import(t)
	if behaviour := extension.Arg(c, 1); behaviour.Kind() == types.KindIntLit && r.nullable(behaviour.IntValue()) {
		return c.Arena.Union(t, c.Arena.Null()), true
	}
	return t, true
}

func (r *resolver) service(id string) types.Type {
	return r.services.Get(id, func() types.Type {
		if class, ok := r.app.services[id]; ok {
			return extension.Named(r.cb, r.arena, class)
		}
		return extension.Named(r.cb, r.arena, id)
	})
}

func (r *resolver) has(c analyzer.Call) (types.Type, bool) {
	if r.parameterBag(c) {
		return r.hasParameter(c)
	}
	id, ok := textArg(c, 0)
	if !ok {
		return types.Type{}, false
	}
	_, known := r.app.services[id]
	known = known || !r.app.compiled && r.app.autowires(id)
	return r.app.answer(c.Arena, known)
}

func (app *App) answer(dst *types.Arena, known bool) (types.Type, bool) {
	if known || app.compiled {
		return dst.BoolLit(known), true
	}
	return types.Type{}, false
}

func (r *resolver) getParameter(c analyzer.Call) (types.Type, bool) {
	name, ok := textArg(c, 0)
	if !ok {
		return types.Type{}, false
	}
	return extension.Imported(c.Arena, r.app.parameters[name])
}

func (r *resolver) hasParameter(c analyzer.Call) (types.Type, bool) {
	name, ok := textArg(c, 0)
	if !ok {
		return types.Type{}, false
	}
	_, known := r.app.parameters[name]
	return r.app.answer(c.Arena, known)
}

func (r *resolver) nullable(behaviour int64) bool {
	v, ok := r.intConstant(classContainer, nullOnInvalid)
	return ok && v == behaviour
}
