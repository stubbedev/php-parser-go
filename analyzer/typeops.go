package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/types"
)

type acceptance uint8

const (
	acceptsAll acceptance = iota
	acceptsSome
	acceptsNone
)

func variadic(p ast.Param) symbols.Flags {
	if p.Variadic() {
		return symbols.Variadic
	}
	return 0
}

func isUnknown(t types.Type) bool {
	return t.IsNil() || t.Kind() == types.KindMixed
}

func isArray(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray, types.KindList, types.KindShape:
		return true
	}
	return false
}

func isInt(t types.Type) bool { return t.Kind() == types.KindInt || t.Kind() == types.KindIntLit }

func isFloat(t types.Type) bool { return t.Kind() == types.KindFloat || t.Kind() == types.KindFloatLit }

func isNumber(t types.Type) bool { return isInt(t) || isFloat(t) }

func (a *Analyzer) allOf(t types.Type, test func(types.Type) bool) bool {
	if t.IsNil() {
		return false
	}
	for i := range t.NumAtoms() {
		if !test(t.Atom(i)) {
			return false
		}
	}
	return true
}

func (a *Analyzer) anyOf(t types.Type, test func(types.Type) bool) bool {
	for i := range t.NumAtoms() {
		if test(t.Atom(i)) {
			return true
		}
	}
	return false
}

func (a *Analyzer) filter(t types.Type, keep func(types.Type) bool) types.Type {
	if t.IsNil() {
		return t
	}
	if isUnknown(t) {
		return t
	}
	parts := make([]types.Type, 0, t.NumAtoms())
	for i := range t.NumAtoms() {
		if atom := t.Atom(i); keep(atom) {
			parts = append(parts, atom)
		}
	}
	if len(parts) == 0 {
		return a.arena.Never()
	}
	return a.arena.Union(parts...)
}

func (a *Analyzer) without(t types.Type, k types.Kind) types.Type {
	return a.filter(t, func(atom types.Type) bool { return atom.Kind() != k })
}

func (a *Analyzer) keyValue(t types.Type) (types.Type, types.Type) {
	ar := a.arena
	var keys, values []types.Type
	for i := range t.NumAtoms() {
		atom := t.Atom(i)
		switch atom.Kind() {
		case types.KindArray, types.KindIterable:
			keys, values = append(keys, atom.Key()), append(values, atom.Value())
		case types.KindList:
			keys, values = append(keys, ar.IntRange(types.Range{HasMin: true})), append(values, atom.Value())
		case types.KindShape:
			for j := range atom.Len() {
				item := atom.At(j)
				keys, values = append(keys, item.Key()), append(values, item.Value())
			}
			if atom.Unsealed() {
				keys, values = append(keys, a.orArrayKey(atom.Key())), append(values, a.orMixed(atom.Value()))
			}
		case types.KindNamed:
			k, v := a.traversed(atom)
			keys, values = append(keys, k), append(values, v)
		default:
			keys, values = append(keys, ar.Mixed(types.MixedAny)), append(values, ar.Mixed(types.MixedAny))
		}
	}
	if len(keys) == 0 {
		return ar.Never(), ar.Never()
	}
	return ar.Union(keys...), ar.Union(values...)
}

func (a *Analyzer) traversed(named types.Type) (types.Type, types.Type) {
	lifted, ok := a.cb.Lift(a.arena, named, types.ClassTraversable)
	if !ok || lifted.Len() < 2 {
		return a.arena.Mixed(types.MixedAny), a.arena.Mixed(types.MixedAny)
	}
	return lifted.At(0), lifted.At(1)
}

func (a *Analyzer) iterate(t types.Type) (types.Type, types.Type) {
	if isUnknown(t) {
		return types.Type{}, types.Type{}
	}
	return a.keyValue(t)
}

func (a *Analyzer) accepts(declared, given types.Type) acceptance {
	strictMixed := a.strict&StrictMixed != 0
	if isUnknown(declared) || given.IsNil() || isUnknown(given) && !strictMixed {
		return acceptsAll
	}
	declared = a.expand(declared)
	if a.strict&StrictFloats == 0 {
		declared = a.widenFloats(declared)
	}
	declared, given = a.looseCallables(declared), a.lenient(a.expand(given))
	if a.strict&StrictNulls == 0 && given.IsUnion() {
		given = a.without(given, types.KindNull)
	}
	callables := a.anyOf(declared, func(t types.Type) bool { return t.Kind() == types.KindCallable })
	fits, misses := 0, 0
	for i := range given.NumAtoms() {
		atom := given.Atom(i)
		if a.check.Contains(declared, atom) || callables && a.callableName(atom) || a.covered(declared, atom) {
			fits++
		} else {
			misses++
		}
	}
	switch {
	case misses == 0:
		return acceptsAll
	case fits == 0:
		return acceptsNone
	}
	return acceptsSome
}

func (a *Analyzer) covered(declared, atom types.Type) bool {
	if !declared.IsUnion() {
		return false
	}
	rest := atom
	for range declared.NumAtoms() {
		next := a.check.Subtract(a.arena, rest, declared, &a.cases)
		if next.Kind() == types.KindNever {
			return true
		}
		if next == rest {
			return false
		}
		rest = next
	}
	return false
}

func (a *Analyzer) lenient(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch {
		case isUnknown(atom) && a.strict&StrictMixed == 0, plainArray(atom), unresolved(atom), atom.Kind() == types.KindArrayKey,
			atom.Kind() == types.KindCallable && !atom.HasSignature():
			return a.arena.Never(), true
		case atom.Kind() == types.KindNamed && atom.Len() > 0:
			args := elems(atom)
			for i, arg := range args {
				if !isUnknown(arg) {
					args[i] = a.lenient(arg)
				}
			}
			return a.arena.Named(atom.Class(), atom.Late(), args...), true
		case atom.Kind() == types.KindCallable:
			return a.arena.Callable(types.CallableSpec{
				Form: atom.Form(), Pure: atom.Pure(), Signature: true, Params: elems(atom), Return: a.lenient(atom.Return()),
			}), true
		}
		return types.Type{}, false
	})
}

func elems(t types.Type) []types.Type {
	out := make([]types.Type, t.Len())
	for i := range out {
		out[i] = t.At(i)
	}
	return out
}

func (a *Analyzer) looseCallables(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindCallable || !atom.HasSignature() {
			return types.Type{}, false
		}
		params := make([]types.Type, atom.Len())
		for i := range atom.Len() {
			p := atom.At(i)
			typ := p.ParamType()
			if isUnknown(typ) {
				typ = a.arena.Never()
			}
			params[i] = a.arena.Param(types.ParamSpec{Type: typ, Name: p.Name(), ByRef: p.ByRef(), Variadic: p.Variadic(), Optional: p.Optional()})
		}
		return a.arena.Callable(types.CallableSpec{Form: atom.Form(), Pure: atom.Pure(), Signature: true, Params: params, Return: atom.Return()}), true
	})
}

func unresolved(t types.Type) bool {
	return t.Kind() == types.KindClassConst || t.Kind() == types.KindAlias
}

func (a *Analyzer) splitIterables(t types.Type) types.Type {
	if !a.anyOf(t, func(atom types.Type) bool { return atom.Kind() == types.KindIterable }) {
		return t
	}
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindIterable {
			return types.Type{}, false
		}
		key, value := a.orMixed(atom.Key()), a.orMixed(atom.Value())
		return a.arena.Union(a.arena.Array(key, value, types.MaybeEmpty), a.arena.Named(types.ClassTraversable, types.Exact, key, value)), true
	})
}

func plainArray(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray:
		return (t.Key().Kind() == types.KindArrayKey || isUnknown(t.Key())) && isUnknown(t.Value())
	case types.KindList, types.KindIterable:
		return isUnknown(t.Value())
	}
	return false
}

func (a *Analyzer) widenFloats(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindFloat {
			return a.arena.Union(a.arena.Int(), atom), true
		}
		return types.Type{}, false
	})
}

func (a *Analyzer) callableName(t types.Type) bool {
	switch t.Kind() {
	case types.KindStringLit:
		if strings.Contains(t.Literal(), memberSeparator) {
			return true
		}
		_, ok := a.cb.Function(t.Literal())
		return ok
	case types.KindString:
		return true
	}
	return false
}
