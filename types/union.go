package types

import (
	"slices"
	"strings"
)

const maxLiterals = 64

type exact struct{}

func (exact) Extends(class, ancestor string) bool { return strings.EqualFold(class, ancestor) }
func (exact) Filter(string) ClassFilter           { return numClassFilters }
func (exact) Final(string) bool                   { return false }
func (exact) Invokable(string) bool               { return false }
func (exact) Variance(string, int) Variance       { return Invariant }

func (exact) Lift(_ *Arena, named Type, ancestor string) (Type, bool) {
	return named, strings.EqualFold(named.Class(), ancestor)
}

func (exact) Property(*Arena, string, string) (Type, bool) { return Type{}, false }

func (a *Arena) normalizer() *Checker {
	if a.norm == nil {
		a.norm = NewChecker(exact{})
	}
	return a.norm
}

func (a *Arena) Union(ts ...Type) Type {
	mark := len(a.scratch)
	for _, t := range ts {
		for at := range t.NumAtoms() {
			atom := t.Atom(at)
			a.insert(mark, a.Import(atom))
		}
	}
	a.capLiterals(mark)
	atoms := a.scratch[mark:]
	defer func() { a.scratch = a.scratch[:mark] }()
	switch len(atoms) {
	case 0:
		return Type{}
	case 1:
		return a.Type(atoms[0])
	}
	slices.SortFunc(atoms, func(x, y ID) int { return Compare(a.Type(x), a.Type(y)) })
	return a.withIDs(node{kind: KindUnion}, atoms)
}

func (a *Arena) insert(mark int, x Type) {
	norm := a.normalizer()
	generic := HasTemplate(x)
	for _, id := range a.scratch[mark:] {
		if y := a.Type(id); Equal(y, x) || !generic && !HasTemplate(y) && norm.Contains(y, x) {
			return
		}
	}
	kept := a.scratch[:mark]
	for _, id := range a.scratch[mark:] {
		if y := a.Type(id); generic || HasTemplate(y) || !norm.Contains(x, y) {
			kept = append(kept, id)
		}
	}
	a.scratch = kept
	if generic {
		a.scratch = append(a.scratch, x.id)
		return
	}
	for i := mark; i < len(a.scratch); i++ {
		if HasTemplate(a.Type(a.scratch[i])) {
			continue
		}
		merged, ok := a.merge(a.Type(a.scratch[i]), x)
		if !ok {
			continue
		}
		a.scratch = slices.Delete(a.scratch, i, i+1)
		a.insert(mark, merged)
		return
	}
	a.scratch = append(a.scratch, x.id)
}

func HasTemplate(t Type) bool {
	if t.IsNil() {
		return false
	}
	n := t.n()
	if n.kind == KindTemplate {
		return true
	}
	f := layouts[n.kind]
	for _, field := range [...]struct {
		has fields
		id  uint32
	}{{typeA, n.a}, {typeB, n.b}} {
		if f.has(field.has) && HasTemplate(t.child(field.id)) {
			return true
		}
	}
	for i := range t.Len() {
		if HasTemplate(t.At(i)) {
			return true
		}
	}
	return false
}

func (a *Arena) merge(y, x Type) (Type, bool) {
	ky, kx := y.Kind(), x.Kind()
	switch {
	case ky == KindTrue && kx == KindFalse, ky == KindFalse && kx == KindTrue:
		return a.Bool(), true
	case intKinds.has(ky) && intKinds.has(kx) && (ky == KindInt || kx == KindInt):
		return a.mergeRanges(y.Range(), x.Range())
	case ky == KindMixed && kx == KindNull, ky == KindNull && kx == KindMixed:
		return a.Mixed(MixedAny), true
	case arrayKinds.has(ky) && arrayKinds.has(kx):
		return a.mergeArrays(y, x), true
	case ky == KindNamed && kx == KindNamed:
		return a.mergeNamed(y, x)
	case ky == KindClassString && kx == KindClassString:
		if y.Filter() != x.Filter() || y.Of().IsNil() || x.Of().IsNil() {
			return Type{}, false
		}
		return a.ClassString(y.Filter(), a.Union(y.Of(), x.Of())), true
	case ky == KindIterable && kx == KindIterable:
		return a.Iterable(a.Union(y.Key(), x.Key()), a.Union(y.Value(), x.Value())), true
	}
	return Type{}, false
}

func (a *Arena) mergeRanges(y, x Range) (Type, bool) {
	lowY, lowX := y, x
	if !x.HasMin || y.HasMin && x.Min < y.Min {
		lowY, lowX = x, y
	}
	if lowY.HasMax && lowX.HasMin && lowX.Min > lowY.Max && lowX.Min-lowY.Max > 1 {
		return Type{}, false
	}
	merged := Range{Min: lowY.Min, HasMin: lowY.HasMin && lowX.HasMin, HasMax: y.HasMax && x.HasMax, Max: max(y.Max, x.Max)}
	if !merged.HasMin && !merged.HasMax {
		return a.Int(), true
	}
	return a.IntRange(merged), true
}

func (a *Arena) mergeNamed(y, x Type) (Type, bool) {
	if !strings.EqualFold(y.Class(), x.Class()) || y.Late() != x.Late() || y.Len() != x.Len() || y.Len() == 0 {
		return Type{}, false
	}
	args := make([]Type, y.Len())
	for i := range args {
		args[i] = a.Union(y.At(i), x.At(i))
	}
	return a.Named(y.Class(), y.Late(), args...), true
}

func size(nonEmpty bool) Size {
	if nonEmpty {
		return NonEmptySize
	}
	return MaybeEmpty
}

func (a *Arena) arrayParams(t Type) (Type, Type) {
	switch t.Kind() {
	case KindArray:
		return t.Key(), t.Value()
	case KindList:
		return a.listKey(), t.Value()
	}
	return a.shapeParams(t)
}

func (a *Arena) listKey() Type { return a.IntRange(Range{HasMin: true}) }

func (a *Arena) shapeParams(shape Type) (Type, Type) {
	var key, value Type
	for at := range shape.Len() {
		item := shape.At(at)
		key, value = a.Union(key, item.Key()), a.Union(value, item.Value())
	}
	if shape.Unsealed() {
		restKey, restValue := shape.Key(), shape.Value()
		if restKey.IsNil() {
			restKey = a.ArrayKey()
		}
		if restValue.IsNil() {
			restValue = a.Mixed(MixedAny)
		}
		key, value = a.Union(key, restKey), a.Union(value, restValue)
	}
	if key.IsNil() {
		return a.Never(), a.Never()
	}
	if shape.IsList() && shape.Unsealed() {
		key = a.Union(key, a.listKey())
	}
	return key, value
}

func (a *Arena) mergeArrays(y, x Type) Type {
	if y.Kind() == KindShape && x.Kind() == KindShape && (y.IsList() == x.IsList() || y.Len() == 0 || x.Len() == 0) {
		return a.mergeShapes(y, x)
	}
	ky, vy := a.arrayParams(y)
	kx, vx := a.arrayParams(x)
	s := size(y.NonEmpty() && x.NonEmpty())
	value := a.Union(vy, vx)
	if y.IsList() && x.IsList() {
		return a.List(value, s)
	}
	return a.Array(a.Union(ky, kx), value, s)
}

func (a *Arena) mergeShapes(y, x Type) Type {
	items := make([]Type, 0, y.Len()+x.Len())
	add := func(from, other Type) {
		for at := range from.Len() {
			item := from.At(at)
			if slices.ContainsFunc(items, func(t Type) bool { return Equal(t.Key(), item.Key()) }) {
				continue
			}
			match, ok := findItem(other, item.Key())
			value, optional := item.Value(), item.Optional()
			switch {
			case ok:
				value, optional = a.Union(value, match.Value()), optional || match.Optional()
			case other.Unsealed():
				_, rest := a.restParams(other)
				value, optional = a.Union(value, rest), true
			default:
				optional = true
			}
			items = append(items, a.ShapeItem(item.Key(), value, optional))
		}
	}
	add(y, x)
	add(x, y)
	spec := ShapeSpec{Items: items, List: y.IsList() && x.IsList(), Unsealed: y.Unsealed() || x.Unsealed()}
	if spec.Unsealed && !restless(y) && !restless(x) {
		_, vy := a.restParams(y)
		_, vx := a.restParams(x)
		spec.RestValue = a.Union(vy, vx)
		if !spec.List {
			ky, _ := a.restParams(y)
			kx, _ := a.restParams(x)
			spec.RestKey = a.Union(ky, kx)
		}
	}
	return a.Shape(spec)
}

func restless(shape Type) bool { return shape.Unsealed() && shape.Value().IsNil() }

func (a *Arena) restParams(shape Type) (Type, Type) {
	if !shape.Unsealed() {
		return Type{}, Type{}
	}
	key, value := shape.Key(), shape.Value()
	if key.IsNil() {
		key = a.ArrayKey()
		if shape.IsList() {
			key = a.listKey()
		}
	}
	if value.IsNil() {
		value = a.Mixed(MixedAny)
	}
	return key, value
}

func (a *Arena) capLiterals(mark int) {
	var ints, floats, strs int
	for _, id := range a.scratch[mark:] {
		switch a.nodes[id].kind {
		case KindIntLit:
			ints++
		case KindFloatLit:
			floats++
		case KindStringLit:
			strs++
		}
	}
	if ints > maxLiterals {
		a.widen(mark, KindIntLit, a.literalRange(mark))
	}
	if floats > maxLiterals {
		a.widen(mark, KindFloatLit, a.Float())
	}
	if strs > maxLiterals {
		a.widen(mark, KindStringLit, a.String(a.commonFlags(mark)))
	}
}

func (a *Arena) literalRange(mark int) Type {
	r := Range{HasMin: true, HasMax: true}
	first := true
	for _, id := range a.scratch[mark:] {
		t := a.Type(id)
		if t.Kind() != KindIntLit {
			continue
		}
		v := t.IntValue()
		if first {
			r.Min, r.Max, first = v, v, false
		}
		r.Min, r.Max = min(r.Min, v), max(r.Max, v)
	}
	return a.IntRange(r)
}

func (a *Arena) commonFlags(mark int) StringFlags {
	common := ^StringFlags(0)
	for _, id := range a.scratch[mark:] {
		if t := a.Type(id); t.Kind() == KindStringLit {
			common &= literalFlags(t.Literal())
		}
	}
	return common &^ (Lowercase | Uppercase)
}

func (a *Arena) widen(mark int, k Kind, to Type) {
	rest := slices.DeleteFunc(a.scratch[mark:], func(id ID) bool { return a.nodes[id].kind == k })
	a.scratch = a.scratch[:mark+len(rest)]
	a.insert(mark, to)
}
