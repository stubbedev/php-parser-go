package types

import "strings"

var (
	overlapKinds = kinds(KindObject, KindObjectShape, KindNamed, KindCallable, KindIterable)
	listLike     = arrayKinds | kinds(KindIterable)
)

func (c *Checker) Intersect(dst *Arena, x, y Type) Type {
	c.depth++
	defer c.leave()
	return c.intersect(dst, x, y)
}

func (c *Checker) intersect(dst *Arena, x, y Type) Type {
	switch {
	case x.IsNil():
		return dst.Import(y)
	case y.IsNil():
		return dst.Import(x)
	}
	mark := len(dst.parts)
	defer dst.drop(mark)
	for i := range x.NumAtoms() {
		for j := range y.NumAtoms() {
			t := c.intersectAtoms(dst, x.Atom(i), y.Atom(j))
			dst.parts = append(dst.parts, t)
		}
	}
	return dst.Union(dst.parts[mark:]...)
}

func (c *Checker) intersectAtoms(dst *Arena, x, y Type) Type {
	switch {
	case c.contains(x, y):
		return dst.Import(y)
	case c.contains(y, x):
		return dst.Import(x)
	}
	if parts, n := c.split(x); n > 0 {
		return c.intersectParts(dst, parts[:n], y)
	}
	if parts, n := c.split(y); n > 0 {
		return c.intersectParts(dst, parts[:n], x)
	}
	if x.Kind() == KindIterable && y.Kind() != KindIterable {
		parts := c.iterableParts(dst, x)
		return c.intersectParts(dst, parts[:], y)
	}
	if y.Kind() == KindIterable && x.Kind() != KindIterable {
		parts := c.iterableParts(dst, y)
		return c.intersectParts(dst, parts[:], x)
	}
	if unresolved.has(x.Kind()) || unresolved.has(y.Kind()) {
		return dst.Intersection(x, y)
	}
	if t, ok := c.refine(dst, x, y); ok {
		return t
	}
	if t, ok := c.refine(dst, y, x); ok {
		return t
	}
	if c.overlaps(x, y) {
		return dst.Intersection(x, y)
	}
	return dst.Never()
}

func (c *Checker) intersectParts(dst *Arena, parts []Type, y Type) Type {
	mark := len(dst.parts)
	defer dst.drop(mark)
	for _, part := range parts {
		t := c.intersectAtoms(dst, part, y)
		dst.parts = append(dst.parts, t)
	}
	return dst.Union(dst.parts[mark:]...)
}

func (c *Checker) refine(dst *Arena, x, y Type) (Type, bool) {
	xk, yk := x.Kind(), y.Kind()
	switch {
	case xk == KindMixed:
		return c.refineMixed(dst, x.Mixed(), y)
	case xk == KindInt && intKinds.has(yk):
		return dst.rangeOrNever(intersectRanges(x.Range(), y.Range())), true
	case xk == KindString && yk == KindString:
		return dst.String(normalFlags(x.StringFlags() | y.StringFlags())), true
	case xk == KindCallable && yk == KindString:
		if x.Pure() || x.HasSignature() || x.Form() == Closure {
			return dst.Never(), true
		}
		return dst.String(normalFlags(y.StringFlags() | CallableString)), true
	case xk == KindClassString && yk == KindClassString:
		return c.intersectClassStrings(dst, x, y), true
	case xk == KindNamed && yk == KindNamed:
		return c.intersectNamed(dst, x, y)
	case listLike.has(xk) && listLike.has(yk):
		return c.intersectArrays(dst, x, y), true
	}
	return Type{}, false
}

func (c *Checker) refineMixed(dst *Arena, k MixedKind, y Type) (Type, bool) {
	switch k {
	case MixedTruthy:
		return c.subtract(dst, y, c.known.falsy, nil), true
	case MixedFalsy:
		mark := len(dst.parts)
		defer dst.drop(mark)
		for at := range c.known.falsy.NumAtoms() {
			falsy := c.known.falsy.Atom(at)
			if c.contains(y, falsy) {
				dst.parts = append(dst.parts, dst.Import(falsy))
			}
		}
		if len(dst.parts) == mark {
			return dst.Never(), true
		}
		return dst.Union(dst.parts[mark:]...), true
	case MixedNonNull:
		return c.subtract(dst, y, c.known.null, nil), true
	}
	return Type{}, false
}

func intersectRanges(x, y Range) Range {
	r := x
	if y.HasMin && (!r.HasMin || y.Min > r.Min) {
		r.Min, r.HasMin = y.Min, true
	}
	if y.HasMax && (!r.HasMax || y.Max < r.Max) {
		r.Max, r.HasMax = y.Max, true
	}
	return r
}

func (a *Arena) rangeOrNever(r Range) Type {
	if r.HasMin && r.HasMax && r.Min > r.Max {
		return a.Never()
	}
	return a.IntRange(r)
}

func (c *Checker) intersectClassStrings(dst *Arena, x, y Type) Type {
	filter := x.Filter()
	switch {
	case filter == AnyClass:
		filter = y.Filter()
	case y.Filter() != AnyClass && y.Filter() != filter:
		return dst.Never()
	}
	of := c.intersect(dst, x.Of(), y.Of())
	if of.Kind() == KindNever {
		return of
	}
	return dst.ClassString(filter, of)
}

func (c *Checker) intersectNamed(dst *Arena, x, y Type) (Type, bool) {
	if !strings.EqualFold(x.Class(), y.Class()) || x.Len() != y.Len() || x.Late() != y.Late() {
		return Type{}, false
	}
	mark := len(dst.parts)
	defer dst.drop(mark)
	for i := range x.Len() {
		arg := c.intersect(dst, x.At(i), y.At(i))
		if arg.Kind() == KindNever {
			return arg, true
		}
		dst.parts = append(dst.parts, arg)
	}
	return dst.Named(x.Class(), x.Late(), dst.parts[mark:]...), true
}

func (c *Checker) overlaps(x, y Type) bool {
	xk, yk := x.Kind(), y.Kind()
	switch {
	case xk == KindNamed && yk == KindNamed:
		return c.mayShare(x.Class(), y.Class())
	case xk == KindNamed:
		return !c.h.Final(x.Class()) && overlapKinds.has(yk)
	case yk == KindNamed:
		return !c.h.Final(y.Class()) && overlapKinds.has(xk)
	case xk == KindCallable:
		return overlapKinds.has(yk) || arrayKinds.has(yk)
	case yk == KindCallable:
		return overlapKinds.has(xk) || arrayKinds.has(xk)
	}
	return overlapKinds.has(xk) && overlapKinds.has(yk)
}

func (c *Checker) mayShare(x, y string) bool {
	fx, fy := c.h.Filter(x), c.h.Filter(y)
	switch {
	case fx == InterfaceOnly && fy == InterfaceOnly:
		return true
	case fx == InterfaceOnly:
		return !c.h.Final(y)
	case fy == InterfaceOnly:
		return !c.h.Final(x)
	}
	return fx == numClassFilters || fy == numClassFilters
}

func (c *Checker) intersectArrays(dst *Arena, x, y Type) Type {
	xk, yk := x.Kind(), y.Kind()
	switch {
	case xk == KindShape && yk == KindShape:
		return c.intersectShapes(dst, x, y)
	case xk == KindShape:
		return c.shapeWithin(dst, x, y)
	case yk == KindShape:
		return c.shapeWithin(dst, y, x)
	}
	kx, vx := c.iterableParams(x)
	ky, vy := c.iterableParams(y)
	key, value := c.intersect(dst, kx, ky), c.intersect(dst, vx, vy)
	nonEmpty := x.NonEmpty() || y.NonEmpty()
	if key.Kind() == KindNever || value.Kind() == KindNever {
		if nonEmpty {
			return dst.Never()
		}
		return dst.Shape(ShapeSpec{})
	}
	s := size(nonEmpty)
	switch {
	case xk == KindList || yk == KindList:
		return dst.List(value, s)
	case xk == KindArray || yk == KindArray:
		return dst.Array(key, value, s)
	}
	return dst.Iterable(key, value)
}

func (c *Checker) iterableParams(x Type) (Type, Type) {
	if x.Kind() == KindIterable {
		return x.Key(), x.Value()
	}
	return c.arrayParams(x)
}

func (c *Checker) shapeWithin(dst *Arena, shape, container Type) Type {
	key, value := c.iterableParams(container)
	if container.Kind() == KindList && !shape.IsList() {
		key = c.known.listKey
	}
	if container.NonEmpty() && !shape.NonEmpty() && !shape.Unsealed() {
		return dst.Never()
	}
	mark := len(dst.parts)
	defer dst.drop(mark)
	for item := range shape.Elems() {
		v := c.intersect(dst, item.Value(), value)
		if !c.contains(key, item.Key()) || v.Kind() == KindNever {
			if !item.Optional() {
				return dst.Never()
			}
			continue
		}
		t := dst.ShapeItem(item.Key(), v, item.Optional())
		dst.parts = append(dst.parts, t)
	}
	spec := ShapeSpec{Items: dst.parts[mark:], List: shape.IsList() || container.Kind() == KindList, Unsealed: shape.Unsealed()}
	if spec.Unsealed && !restless(shape) {
		restKey, restValue := c.restParams(shape)
		spec.RestValue = c.intersect(dst, restValue, value)
		if !spec.List {
			spec.RestKey = c.intersect(dst, restKey, key)
		}
	}
	return dst.Shape(spec)
}

func (c *Checker) intersectShapes(dst *Arena, x, y Type) Type {
	mark := len(dst.parts)
	defer dst.drop(mark)
	if !c.intersectItems(dst, x, y, true) || !c.intersectItems(dst, y, x, false) {
		return dst.Never()
	}
	spec := ShapeSpec{Items: dst.parts[mark:], List: x.IsList() || y.IsList(), Unsealed: x.Unsealed() && y.Unsealed()}
	if spec.Unsealed && !restless(x) && !restless(y) {
		kx, vx := c.restParams(x)
		ky, vy := c.restParams(y)
		spec.RestValue = c.intersect(dst, vx, vy)
		if !spec.List {
			spec.RestKey = c.intersect(dst, kx, ky)
		}
	}
	return dst.Shape(spec)
}

func (c *Checker) intersectItems(dst *Arena, from, other Type, shared bool) bool {
	for item := range from.Elems() {
		match, found := findItem(other, item.Key())
		if found && !shared {
			continue
		}
		value, optional := item.Value(), item.Optional()
		switch {
		case found:
			value, optional = c.intersect(dst, value, match.Value()), optional && match.Optional()
		case other.Unsealed():
			restKey, restValue := c.restParams(other)
			if !c.contains(restKey, item.Key()) {
				value = dst.Never()
				break
			}
			value = c.intersect(dst, value, restValue)
		default:
			value = dst.Never()
		}
		if value.Kind() == KindNever {
			if !optional {
				return false
			}
			continue
		}
		t := dst.ShapeItem(item.Key(), value, optional)
		dst.parts = append(dst.parts, t)
	}
	return true
}
