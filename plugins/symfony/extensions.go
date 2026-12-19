package symfony

import (
	"slices"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

type resolver struct {
	cb        *codex.Codebase
	app       *App
	arena     *types.Arena
	services  map[string]types.Type
	arguments map[string]types.Type
	options   map[string]types.Type
	forms     map[string]types.Type
	messages  map[string]types.Type
	lower     []byte
}

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{cb: cb, app: app, arena: types.NewArena(), services: map[string]types.Type{}}
	r.arguments, r.options = r.inputTypes()
	r.forms = r.formTypes()
	r.messages = r.messageTypes()
	var out analyzer.Extensions
	for _, e := range slices.Concat(r.containerReturns(), r.httpReturns(), r.consoleReturns(), r.formReturns(), r.messengerReturns()) {
		out.ReturnTypes = append(out.ReturnTypes, e)
	}
	return out
}

func (r *resolver) lowered(class string) []byte {
	r.lower = token.AppendLowerASCII(r.lower[:0], class)
	return r.lower
}

func lowerKey(class string) string { return string(token.AppendLowerASCII(nil, class)) }

func (r *resolver) named(class string) types.Type {
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}
	}
	return r.arena.Named(k.Name(), types.Exact)
}

func arg(c analyzer.Call, i int) types.Type {
	if i < 0 || i >= len(c.Args) {
		return types.Type{}
	}
	return c.Args[i]
}

func literal(t types.Type) (string, bool) {
	switch t.Kind() {
	case types.KindStringLit:
		return t.Literal(), true
	case types.KindClassStringLit:
		return t.Class(), true
	}
	return token.TextNone, false
}

func imported(c analyzer.Call, t types.Type) (types.Type, bool) {
	if t.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.Import(t), true
}

func (r *resolver) intConstant(class, name string) (int64, bool) {
	k, ok := r.cb.Class(class)
	if !ok {
		return 0, false
	}
	look, ok := k.Constant(name)
	if !ok {
		return 0, false
	}
	v := look.Member().Value()
	if v.Kind() != types.KindIntLit {
		return 0, false
	}
	return v.IntValue(), true
}
