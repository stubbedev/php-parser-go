package assert

import (
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classArrayAccess = `ArrayAccess`
	classCountable   = `Countable`
)

type resolver struct {
	cb *codex.Codebase
}

func keyword(word string) narrowing {
	return func(a *types.Arena, _ []types.Type) (types.Type, bool) { return a.Keyword(word) }
}

func is(name, word string) check { return check{name: name, narrow: keyword(word)} }

func isNot(name, word string) check { return check{name: name, negated: true, narrow: keyword(word)} }

func given(name string, narrow narrowing) check { return check{name: name, narrow: narrow} }

func against(name string, negated bool, narrow narrowing) check {
	return check{name: name, need: limitArg, negated: negated, narrow: narrow}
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

func (r *resolver) instanceOf(a *types.Arena, args []types.Type) (types.Type, bool) {
	return r.instance(a, args[limitArg])
}

func (r *resolver) instanceOfAny(a *types.Arena, args []types.Type) (types.Type, bool) {
	return eachValue(a, args[limitArg], r.instance)
}

func (r *resolver) classOrInstance(a *types.Arena, args []types.Type) (types.Type, bool) {
	t, ok := r.instance(a, args[limitArg])
	if !ok {
		return types.Type{}, false
	}
	return a.Union(t, a.ClassString(types.AnyClass, t)), true
}

func eachValue(a *types.Arena, list types.Type, of func(*types.Arena, types.Type) (types.Type, bool)) (types.Type, bool) {
	if list.Kind() != types.KindShape || list.Len() == 0 {
		return types.Type{}, false
	}
	out := types.Type{}
	for item := range list.Elems() {
		t, ok := of(a, item.Value())
		if !ok {
			return types.Type{}, false
		}
		out = a.Union(out, t)
	}
	return out, true
}

func same(_ *types.Arena, args []types.Type) (types.Type, bool) {
	t := args[limitArg]
	return t, !t.IsNil()
}

func singleton(a *types.Arena, args []types.Type) (types.Type, bool) {
	return single(a, args[limitArg])
}

func single(_ *types.Arena, t types.Type) (types.Type, bool) {
	switch t.Kind() {
	case types.KindNull, types.KindTrue, types.KindFalse, types.KindIntLit, types.KindStringLit, types.KindClassStringLit, types.KindEnumCase:
		return t, true
	}
	return types.Type{}, false
}

func oneOf(a *types.Arena, args []types.Type) (types.Type, bool) {
	return eachValue(a, args[limitArg], single)
}

func atLeastOne(word string) narrowing {
	return func(a *types.Arena, args []types.Type) (types.Type, bool) {
		limit := args[limitArg]
		if limit.Kind() != types.KindIntLit || limit.IntValue() < 1 {
			return types.Type{}, false
		}
		return a.Keyword(word)
	}
}

func orArray(class string) narrowing {
	return func(a *types.Arena, _ []types.Type) (types.Type, bool) {
		return a.Union(a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty), a.Named(class, types.Exact)), true
	}
}

func instanceOfClass(class string) narrowing {
	return func(a *types.Arena, _ []types.Type) (types.Type, bool) { return a.Named(class, types.Exact), true }
}

func stringMap(s types.Size) narrowing {
	return func(a *types.Arena, _ []types.Type) (types.Type, bool) {
		return a.Array(a.String(0), a.Mixed(types.MixedAny), s), true
	}
}

func objectOrClass(a *types.Arena, _ []types.Type) (types.Type, bool) {
	return a.Union(a.Object(), a.ClassString(types.AnyClass, types.Type{})), true
}
