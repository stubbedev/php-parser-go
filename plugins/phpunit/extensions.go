package phpunit

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

type resolver struct {
	cb    *codex.Codebase
	parts []types.Type
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	r := &resolver{cb: cb}
	out := analyzer.Extensions{ReturnTypes: r.mockReturns()}
	for _, rule := range r.assertRules() {
		out.Specifiers = append(out.Specifiers, rule)
	}
	return out
}

func (r *resolver) instance(a *types.Arena, t types.Type) (types.Type, bool) {
	switch t.Kind() {
	case types.KindClassStringLit:
		return a.Named(t.Class(), types.Exact), true
	case types.KindClassString:
		if of := t.Of(); !of.IsNil() {
			return of, true
		}
	case types.KindStringLit:
		if k, ok := r.cb.Class(t.Literal()); ok {
			return a.Named(k.Name(), types.Exact), true
		}
	}
	return types.Type{}, false
}
