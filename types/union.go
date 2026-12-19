package types

import (
	"slices"
	"strings"
)

const (
	maxLiterals  = 64
	indexedMerge = 16
)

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
	for len(ts) > 0 && ts[0].IsNil() {
		ts = ts[1:]
	}
	if len(ts) == 0 {
		return Type{}
	}
	first := a.Import(ts[0])
	if !slices.ContainsFunc(ts[1:], func(t Type) bool { return !t.IsNil() && (t.a != a || t.id != first.id) }) {
		return first
	}
	mark := len(a.scratch)
	defer a.truncate(mark)
	if first.IsUnion() {
		a.scratch = append(a.scratch, first.ids()...)
	} else {
		a.scratch = append(a.scratch, first.id)
	}
	for _, t := range ts[1:] {
		for at := range t.NumAtoms() {
			atom := t.Atom(at)
			a.insert(mark, a.Import(atom))
		}
	}
	a.capLiterals(mark)
	atoms := a.scratch[mark:]
	if len(atoms) == 1 {
		return a.Type(atoms[0])
	}
	slices.SortFunc(atoms, func(x, y ID) int { return Compare(a.Type(x), a.Type(y)) })
	return a.withIDs(node{kind: KindUnion}, atoms)
}

func (a *Arena) truncate(mark int) { a.scratch = a.scratch[:mark] }

var (
	openKinds   = kinds(KindMixed, KindIntersection, KindConditional)
	opaqueKinds = unresolved | kinds(KindNever)
	equalOnly   = kinds(KindIntLit, KindFloatLit, KindStringLit, KindTrue, KindFalse, KindNull, KindVoid)
	holds       = [numKinds]kindSet{
		KindBool:        boolKinds,
		KindInt:         intKinds,
		KindFloat:       floatKinds,
		KindString:      stringKinds,
		KindStringLit:   kinds(KindClassStringLit),
		KindClassString: kinds(KindClassStringLit),
		KindScalar:      scalarKinds,
		KindNumeric:     numericKinds | kinds(KindString, KindStringLit),
		KindArrayKey:    arrayKeyKinds,
		KindObject:      objectKinds | kinds(KindCallable),
		KindObjectShape: kinds(KindNamed),
		KindNamed:       kinds(KindEnumCase, KindCallable),
		KindArray:       arrayKinds,
		KindList:        kinds(KindShape),
		KindShape:       kinds(KindArray, KindList),
		KindIterable:    arrayKinds | kinds(KindNamed),
		KindCallable:    kinds(KindNamed, KindString),
	}
	splits = [numKinds]kindSet{
		KindBool:     kinds(KindTrue, KindFalse),
		KindArrayKey: kinds(KindInt, KindString),
		KindScalar:   boolKinds | kinds(KindInt, KindFloat, KindString),
		KindNumeric:  kinds(KindInt, KindFloat, KindString),
	}
	merges = [numKinds]kindSet{
		KindTrue:        kinds(KindFalse),
		KindFalse:       kinds(KindTrue),
		KindInt:         intKinds,
		KindIntLit:      kinds(KindInt),
		KindMixed:       kinds(KindNull),
		KindNull:        kinds(KindMixed),
		KindArray:       arrayKinds,
		KindList:        arrayKinds,
		KindShape:       arrayKinds,
		KindNamed:       kinds(KindNamed),
		KindClassString: kinds(KindClassString),
		KindIterable:    kinds(KindIterable),
	}
)

func mayContain(y, x Kind) bool {
	switch {
	case openKinds.has(y), opaqueKinds.has(x):
		return true
	case y == x:
		return !equalOnly.has(x)
	}
	return holds[y]&(1<<x|splits[x]) != 0
}

func canonical() kindSet {
	var s kindSet
	for k := range numKinds {
		if layouts[k]&(typeA|typeB|typeE|listCD) == 0 && k != KindFloatLit {
			s |= 1 << k
		}
	}
	return s
}

var canonicalKinds = canonical()

type relation struct{ within, over kindSet }

var relations = relate()

func relate() [numKinds]relation {
	var r [numKinds]relation
	for x := range numKinds {
		for y := range numKinds {
			if mayContain(y, x) {
				r[x].within |= 1 << y
			}
			if mayContain(x, y) {
				r[x].over |= 1 << y
			}
		}
	}
	return r
}

func (a *Arena) contains(y, x ID) bool {
	return a.normalizer().Contains(a.Type(y), a.Type(x))
}

func (a *Arena) insert(mark int, x Type) {
	nodes := a.nodes
	xk := nodes[x.id].kind
	generic := HasTemplate(x)
	var rel relation
	if !generic {
		rel = relations[xk]
	}
	var same kindSet
	if !canonicalKinds.has(xk) {
		same = 1 << xk
	}
	for _, id := range a.scratch[mark:] {
		if id == x.id {
			return
		}
		ny := &nodes[id]
		k := ny.kind
		if (rel.within|same)&(1<<k) == 0 {
			continue
		}
		if k == xk && same != 0 && Compare(a.Type(id), x) == 0 || rel.within.has(k) && ny.flags&flagTemplate == 0 && a.contains(id, x.id) {
			return
		}
	}
	kept := a.scratch[:mark]
	for _, id := range a.scratch[mark:] {
		ny := &nodes[id]
		if !rel.over.has(ny.kind) || ny.flags&flagTemplate != 0 || !a.contains(x.id, id) {
			kept = append(kept, id)
		}
	}
	a.scratch = kept
	if generic {
		a.scratch = append(a.scratch, x.id)
		return
	}
	for i := mark; i < len(a.scratch); i++ {
		ny := &a.nodes[a.scratch[i]]
		if !merges[ny.kind].has(xk) || ny.flags&flagTemplate != 0 {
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

func HasTemplate(t Type) bool { return t.has(flagTemplate) }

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
	mark := len(a.parts)
	defer a.drop(mark)
	for i := range y.Len() {
		a.parts = append(a.parts, a.Union(y.At(i), x.At(i)))
	}
	return a.Named(y.Class(), y.Late(), a.parts[mark:]...), true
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
	mark := len(a.parts)
	defer a.drop(mark)
	if y.Len()+x.Len() > indexedMerge && a.ownsKeys(y) && a.ownsKeys(x) {
		a.mergeIndexed(y, x)
	} else {
		a.mergeItems(mark, y, x)
		a.mergeItems(mark, x, y)
	}
	spec := ShapeSpec{Items: a.parts[mark:], List: y.IsList() && x.IsList(), Unsealed: y.Unsealed() || x.Unsealed()}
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

func (a *Arena) mergeItems(mark int, from, other Type) {
	for at := range from.Len() {
		item := from.At(at)
		if slices.ContainsFunc(a.parts[mark:], func(t Type) bool { return Equal(t.Key(), item.Key()) }) {
			continue
		}
		match, _ := findItem(other, item.Key())
		a.mergeItem(item, match, other)
	}
}

func (a *Arena) mergeItem(item, match, other Type) {
	value, optional := item.Value(), item.Optional()
	switch {
	case !match.IsNil():
		value, optional = a.Union(value, match.Value()), optional || match.Optional()
	case other.Unsealed():
		_, rest := a.restParams(other)
		value, optional = a.Union(value, rest), true
	default:
		optional = true
	}
	a.parts = append(a.parts, a.ShapeItem(item.Key(), value, optional))
}

func (a *Arena) ownsKeys(shape Type) bool {
	if shape.a != a {
		return false
	}
	for at := range shape.Len() {
		if !interned.has(shape.At(at).Key().Kind()) {
			return false
		}
	}
	return true
}

type keySlots struct{ y, x int }

func (a *Arena) mergeIndexed(y, x Type) {
	index := a.keyIndex
	a.keyIndex = nil
	if index == nil {
		index = map[ID]keySlots{}
	}
	defer func() {
		clear(index)
		a.keyIndex = index
	}()
	for at := range y.Len() {
		key := y.At(at).Key().id
		if slots := index[key]; slots.y == 0 {
			slots.y = at + 1
			index[key] = slots
		}
	}
	for at := range x.Len() {
		key := x.At(at).Key().id
		if slots := index[key]; slots.x == 0 {
			slots.x = at + 1
			index[key] = slots
		}
	}
	for at := range y.Len() {
		item := y.At(at)
		slots := index[item.Key().id]
		if slots.y != at+1 {
			continue
		}
		var match Type
		if slots.x != 0 {
			match = x.At(slots.x - 1)
		}
		a.mergeItem(item, match, x)
	}
	for at := range x.Len() {
		item := x.At(at)
		if slots := index[item.Key().id]; slots.y == 0 && slots.x == at+1 {
			a.mergeItem(item, Type{}, y)
		}
	}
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
