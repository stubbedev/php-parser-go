package types

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const pendingBits = 64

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
		return c.subtractParts(dst, x, parts[:n], remove, cases)
	}
	if x.Kind() == KindIterable {
		parts := c.iterableParts(dst, x)
		return c.subtractParts(dst, x, parts[:], remove, cases)
	}
	if all, ok := enumCases(dst, x, remove, cases); ok {
		return c.subtract(dst, all, remove, nil)
	}
	return c.minusAll(dst, dst.Import(x), remove)
}

func (c *Checker) subtractParts(dst *Arena, x Type, parts []Type, remove Type, cases Cases) Type {
	mark := len(dst.parts)
	defer dst.drop(mark)
	changed := false
	for _, part := range parts {
		t := c.subtractAtom(dst, part, remove, cases)
		changed = changed || t != dst.Import(part)
		dst.parts = append(dst.parts, t)
	}
	if !changed {
		return dst.Import(x)
	}
	return dst.Union(dst.parts[mark:]...)
}

func (c *Checker) minusAll(dst *Arena, out, remove Type) Type {
	pending := ^uint64(0)
	for {
		changed := false
		for at := range remove.NumAtoms() {
			bit := pendingBit(at)
			if pending&bit == 0 {
				continue
			}
			if next := c.minus(dst, out, remove.Atom(at)); next != out {
				out, changed, pending = next, true, pending&^bit
			}
		}
		if !changed || out.Kind() == KindNever {
			return out
		}
	}
}

func pendingBit(at int) uint64 {
	if at >= pendingBits {
		return 0
	}
	return 1 << at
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
	case xk == KindString && rk == KindString:
		return c.stringComplement(dst, x, r)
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

func (c *Checker) stringComplement(dst *Arena, x, r Type) Type {
	var literals [2]string
	n := 0
	switch r.StringFlags() {
	case NonEmpty:
		n = 1
	case NonEmpty | NonFalsy:
		literals[1], n = falsyDigit, 2
	default:
		return dst.Import(x)
	}
	mark := len(dst.parts)
	defer dst.drop(mark)
	for _, literal := range literals[:n] {
		if lit := dst.StringLit(literal); c.contains(x, lit) {
			dst.parts = append(dst.parts, lit)
		}
	}
	if len(dst.parts) == mark {
		return dst.Never()
	}
	return dst.Union(dst.parts[mark:]...)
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

func (c *Checker) iterableParts(dst *Arena, x Type) [2]Type {
	key, value := x.Key(), x.Value()
	traversable := dst.Named(ClassTraversable, Exact)
	if !key.IsNil() || !value.IsNil() {
		traversable = dst.Named(ClassTraversable, Exact, c.orMixed(key), c.orMixed(value))
	}
	return [2]Type{dst.Array(key, value, MaybeEmpty), traversable}
}

func (c *Checker) orMixed(t Type) Type {
	if t.IsNil() {
		return c.known.mixed
	}
	return t
}
