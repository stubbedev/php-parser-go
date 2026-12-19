package types

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

type Cases interface {
	Cases(dst *Arena, enum string) (Type, bool)
}

func (c *Checker) Subtract(dst *Arena, from, remove Type, cases Cases) Type {
	if from.IsNil() || remove.IsNil() {
		return dst.Import(from)
	}
	c.depth++
	defer c.leave()
	return c.subtract(dst, from, remove, cases)
}

func (c *Checker) subtract(dst *Arena, from, remove Type, cases Cases) Type {
	mark := len(dst.parts)
	defer dst.drop(mark)
	for at := range from.NumAtoms() {
		atom := from.Atom(at)
		t := c.subtractAtom(dst, atom, remove, cases)
		dst.parts = append(dst.parts, t)
	}
	return dst.Union(dst.parts[mark:]...)
}

func (c *Checker) subtractAtom(dst *Arena, x, remove Type, cases Cases) Type {
	if c.contains(remove, x) {
		return dst.Never()
	}
	if parts, n := c.split(x); n > 0 {
		mark := len(dst.parts)
		defer dst.drop(mark)
		changed := false
		for _, part := range parts[:n] {
			t := c.subtractAtom(dst, part, remove, cases)
			changed = changed || t != dst.Import(part)
			dst.parts = append(dst.parts, t)
		}
		if !changed {
			return dst.Import(x)
		}
		return dst.Union(dst.parts[mark:]...)
	}
	if all, ok := enumCases(dst, x, remove, cases); ok {
		return c.subtract(dst, all, remove, nil)
	}
	out := dst.Import(x)
	for at := range remove.NumAtoms() {
		r := remove.Atom(at)
		out = c.minus(dst, out, r)
	}
	return out
}

func enumCases(dst *Arena, x, remove Type, cases Cases) (Type, bool) {
	if x.Kind() != KindNamed || x.Late() != Exact || x.Len() > 0 {
		return Type{}, false
	}
	for at := range remove.NumAtoms() {
		r := remove.Atom(at)
		if r.Kind() == KindEnumCase && strings.EqualFold(r.Class(), x.Class()) {
			return cases.Cases(dst, x.Class())
		}
	}
	return Type{}, false
}

func (c *Checker) minus(dst *Arena, from, r Type) Type {
	mark := len(dst.parts)
	defer dst.drop(mark)
	for at := range from.NumAtoms() {
		x := from.Atom(at)
		t := c.minusAtom(dst, x, r)
		dst.parts = append(dst.parts, t)
	}
	return dst.Union(dst.parts[mark:]...)
}

func (c *Checker) minusAtom(dst *Arena, x, r Type) Type {
	if c.contains(r, x) {
		return dst.Never()
	}
	xk, rk := x.Kind(), r.Kind()
	switch {
	case xk == KindInt && intKinds.has(rk):
		return dst.rangeMinus(x.Range(), r.Range())
	case xk == KindString && rk == KindStringLit:
		return dst.String(stringMinus(x.StringFlags(), r.Literal()))
	case xk == KindMixed && x.Mixed() == MixedAny && rk == KindNull:
		return dst.Mixed(MixedNonNull)
	case (xk == KindArray || xk == KindList) && !x.NonEmpty() && isEmptyShape(r):
		if xk == KindList {
			return dst.List(x.Value(), NonEmptySize)
		}
		return dst.Array(x.Key(), x.Value(), NonEmptySize)
	}
	return dst.Import(x)
}

func isEmptyShape(t Type) bool { return t.Kind() == KindShape && t.Len() == 0 && !t.Unsealed() }

func stringMinus(f StringFlags, literal string) StringFlags {
	switch {
	case literal == token.TextNone:
		return f | NonEmpty
	case literal == falsyDigit && f&NonEmpty != 0:
		return f | NonFalsy
	}
	return f
}

func (a *Arena) rangeMinus(x, r Range) Type {
	var below, above Type
	if r.HasMin && (!x.HasMin || x.Min < r.Min) {
		below = a.rangeOrNever(intersectRanges(x, Range{Max: r.Min - 1, HasMax: true}))
	}
	if r.HasMax && (!x.HasMax || x.Max > r.Max) {
		above = a.rangeOrNever(intersectRanges(x, Range{Min: r.Max + 1, HasMin: true}))
	}
	if below.IsNil() && above.IsNil() {
		return a.Never()
	}
	return a.Union(below, above)
}
