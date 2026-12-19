package symfony

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	createFormMethod         = "createForm"
	createFormBuilderMethod  = "createFormBuilder"
	createMethod             = "create"
	createBuilderMethod      = "createBuilder"
	createNamedMethod        = "createNamed"
	createNamedBuilderMethod = "createNamedBuilder"
	getFormMethod            = "getForm"
	getDataMethod            = "getData"
)

type formArgs struct {
	class  string
	typeAt int
	dataAt int
}

func (r *resolver) formReturns() []returnExtension {
	form := formArgs{classForm, 0, 1}
	named := formArgs{classForm, 1, 2}
	builder := formArgs{classFormBuilder, 0, 1}
	namedBuilder := formArgs{classFormBuilder, 1, 2}
	return []returnExtension{
		{[]analyzer.Callee{{Class: classAbstractController, Name: createFormMethod}, {Class: classFormFactory, Name: createMethod}}, r.created(form)},
		{[]analyzer.Callee{{Class: classFormFactory, Name: createNamedMethod}}, r.created(named)},
		{[]analyzer.Callee{{Class: classFormFactory, Name: createBuilderMethod}}, r.created(builder)},
		{[]analyzer.Callee{{Class: classFormFactory, Name: createNamedBuilderMethod}}, r.created(namedBuilder)},
		{[]analyzer.Callee{{Class: classAbstractController, Name: createFormBuilderMethod}}, r.created(formArgs{classFormBuilder, -1, 0})},
		{[]analyzer.Callee{{Class: classFormBuilder, Name: getFormMethod}}, rewrapped(classForm)},
		{[]analyzer.Callee{{Class: classForm, Name: getDataMethod}, {Class: classFormBuilder, Name: getDataMethod}}, formData},
	}
}

func (r *resolver) formTypes() map[string]types.Type {
	out := make(map[string]types.Type, len(r.app.forms))
	for form, data := range r.app.forms {
		if t := r.named(data); !t.IsNil() {
			out[form] = r.arena.Union(t, r.arena.Null())
		}
	}
	return out
}

func (r *resolver) created(f formArgs) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		data := arg(c, f.dataAt)
		if data.IsNil() || data.Kind() == types.KindNull {
			data = r.dataClass(arg(c, f.typeAt))
			if data.IsNil() {
				return types.Type{}, false
			}
			data = c.Arena.Import(data)
		}
		return c.Arena.Named(f.class, types.Exact, data), true
	}
}

func (r *resolver) dataClass(formType types.Type) types.Type {
	class, ok := literal(formType)
	if !ok {
		return types.Type{}
	}
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}
	}
	if t, ok := r.forms[string(r.lowered(k.Name()))]; ok {
		return t
	}
	for a := range k.Ancestors() {
		if t, ok := r.forms[string(r.lowered(a.Name()))]; ok {
			return t
		}
	}
	return types.Type{}
}

func rewrapped(class string) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if c.Receiver.Kind() != types.KindNamed || c.Receiver.Len() == 0 {
			return types.Type{}, false
		}
		return c.Arena.Named(class, types.Exact, c.Receiver.At(0)), true
	}
}

func formData(c analyzer.Call) (types.Type, bool) {
	if c.Receiver.Kind() != types.KindNamed || c.Receiver.Len() == 0 {
		return types.Type{}, false
	}
	return c.Receiver.At(0), true
}
