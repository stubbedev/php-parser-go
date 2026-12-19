package analyzer

import (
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
	return t.IsNil() || t.Kind() == types.KindMixed && t.Mixed() == types.MixedAny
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
	if isUnknown(declared) || isUnknown(given) {
		return acceptsAll
	}
	declared, given = a.cb.Expand(a.arena, declared), a.cb.Expand(a.arena, given)
	floats := a.check.Contains(declared, a.arena.Float())
	fits, misses := 0, 0
	for i := range given.NumAtoms() {
		atom := given.Atom(i)
		if isUnknown(atom) || a.check.Contains(declared, atom) || floats && isInt(atom) {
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
