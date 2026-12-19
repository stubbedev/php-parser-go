package analyzer

import "github.com/stubbedev/php-parser-go/types"

func (a *Analyzer) decided(native, doc, def types.Type) types.Type {
	t := a.described(native, doc)
	if def.Kind() == types.KindNull && settled(t) && !a.anyOf(t, isNull) {
		return a.arena.Union(t, a.arena.Null())
	}
	return t
}

func isNull(t types.Type) bool { return t.Kind() == types.KindNull }

func (a *Analyzer) described(native, doc types.Type) types.Type {
	switch {
	case doc.IsNil() || doc == native:
		return native
	case isUnknown(native) || !settled(native) || !settled(doc):
		return doc
	}
	nullable := a.anyOf(native, isNull)
	if !nullable && a.anyOf(doc, isNull) {
		doc = a.without(doc, types.KindNull)
	}
	if !a.check.Contains(native, doc) {
		return native
	}
	if !native.IsUnion() {
		if nullable && !a.anyOf(doc, isNull) {
			return a.arena.Union(doc, a.arena.Null())
		}
		return doc
	}
	var described uint64
	for i := range doc.NumAtoms() {
		d := doc.Atom(i)
		var containing, overlapping uint64
		for j := range native.NumAtoms() {
			n := native.Atom(j)
			switch {
			case a.check.Contains(n, d):
				containing |= 1 << j
			case a.check.Intersect(a.arena, n, d).Kind() != types.KindNever:
				overlapping |= 1 << j
			}
		}
		if containing != 0 {
			described |= containing
		} else {
			described |= overlapping
		}
	}
	mark := len(a.typeBuf)
	a.typeBuf = append(a.typeBuf, doc)
	for j := range native.NumAtoms() {
		if described&(1<<j) == 0 {
			a.typeBuf = append(a.typeBuf, native.Atom(j))
		}
	}
	t := a.arena.Union(a.typeBuf[mark:]...)
	a.typeBuf = a.typeBuf[:mark]
	return t
}
