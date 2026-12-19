package symfony

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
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

func (r *resolver) formReturns() []extension.Return {
	form := formArgs{classForm, 0, 1}
	named := formArgs{classForm, 1, 2}
	builder := formArgs{classFormBuilder, 0, 1}
	namedBuilder := formArgs{classFormBuilder, 1, 2}
	return []extension.Return{
		{On: []analyzer.Callee{{Class: classAbstractController, Name: createFormMethod}, {Class: classFormFactory, Name: createMethod}}, Of: r.created(form)},
		{On: []analyzer.Callee{{Class: classFormFactory, Name: createNamedMethod}}, Of: r.created(named)},
		{On: []analyzer.Callee{{Class: classFormFactory, Name: createBuilderMethod}}, Of: r.created(builder)},
		{On: []analyzer.Callee{{Class: classFormFactory, Name: createNamedBuilderMethod}}, Of: r.created(namedBuilder)},
		{On: []analyzer.Callee{{Class: classAbstractController, Name: createFormBuilderMethod}}, Of: r.created(formArgs{classFormBuilder, -1, 0})},
		{On: []analyzer.Callee{{Class: classFormBuilder, Name: getFormMethod}}, Of: rewrapped(classForm)},
		{On: []analyzer.Callee{{Class: classForm, Name: getDataMethod}, {Class: classFormBuilder, Name: getDataMethod}}, Of: formData},
	}
}

func (r *resolver) formTypes() map[string]types.Type {
	out := make(map[string]types.Type, len(r.app.forms))
	for form, data := range r.app.forms {
		if t := extension.Named(r.cb, r.arena, data); !t.IsNil() {
			out[form] = r.arena.Union(t, r.arena.Null())
		}
	}
	return out
}

func (r *resolver) created(f formArgs) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		data := extension.Arg(c, f.dataAt)
		if data.IsNil() || data.Kind() == types.KindNull {
			data = r.dataClass(extension.Arg(c, f.typeAt))
			if data.IsNil() {
				return types.Type{}, false
			}
			data = c.Arena.Import(data)
		}
		return c.Arena.Named(f.class, types.Exact, data), true
	}
}

func (r *resolver) dataClass(formType types.Type) types.Type {
	class, ok := extension.Text(formType)
	if !ok {
		return types.Type{}
	}
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}
	}
	t, _ := r.inherited(k, r.forms)
	return t
}

func rewrapped(class string) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		data, ok := extension.TypeArg(c.Receiver)
		if !ok {
			return types.Type{}, false
		}
		return c.Arena.Named(class, types.Exact, data), true
	}
}

func formData(c analyzer.Call) (types.Type, bool) { return extension.TypeArg(c.Receiver) }
