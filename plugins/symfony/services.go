package symfony

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	getMethod          = "get"
	hasMethod          = "has"
	getParameterMethod = "getParameter"
	hasParameterMethod = "hasParameter"
	nullOnInvalid      = "NULL_ON_INVALID_REFERENCE"
)

func (r *resolver) containerReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Class: classPsrContainer, Name: getMethod}, {Class: classAbstractController, Name: getMethod}}, r.get},
		{[]analyzer.Callee{{Class: classPsrContainer, Name: hasMethod}, {Class: classAbstractController, Name: hasMethod}}, r.has},
		{[]analyzer.Callee{
			{Class: classContainer, Name: getParameterMethod},
			{Class: classAbstractController, Name: getParameterMethod},
			{Class: classParameterBag, Name: getMethod},
		}, r.getParameter},
		{[]analyzer.Callee{{Class: classContainer, Name: hasParameterMethod}, {Class: classParameterBag, Name: hasMethod}}, r.hasParameter},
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
	id, ok := literal(arg(c, 0))
	if !ok {
		return types.Type{}, false
	}
	t := r.service(id)
	if t.IsNil() {
		return types.Type{}, false
	}
	t = c.Arena.Import(t)
	if behaviour := arg(c, 1); behaviour.Kind() == types.KindIntLit && r.nullable(behaviour.IntValue()) {
		return c.Arena.Union(t, c.Arena.Null()), true
	}
	return t, true
}

func (r *resolver) service(id string) types.Type {
	t, ok := r.services[id]
	if !ok {
		t = r.serviceType(id)
		r.services[strings.Clone(id)] = t
	}
	return t
}

func (r *resolver) serviceType(id string) types.Type {
	if class, ok := r.app.services[id]; ok {
		return r.named(class)
	}
	return r.named(id)
}

func (r *resolver) has(c analyzer.Call) (types.Type, bool) {
	if r.parameterBag(c) {
		return r.hasParameter(c)
	}
	id, ok := literal(arg(c, 0))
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
	name, ok := literal(arg(c, 0))
	if !ok {
		return types.Type{}, false
	}
	return imported(c, r.app.parameters[name])
}

func (r *resolver) hasParameter(c analyzer.Call) (types.Type, bool) {
	name, ok := literal(arg(c, 0))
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
