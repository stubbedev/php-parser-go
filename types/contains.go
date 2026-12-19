package types

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type Hierarchy interface {
	Extends(class, ancestor string) bool
	Filter(class string) ClassFilter
	Final(class string) bool
	Invokable(class string) bool
	Lift(dst *Arena, named Type, ancestor string) (Type, bool)
	Variance(class string, i int) Variance
	Property(dst *Arena, class, name string) (Type, bool)
}

type Checker struct {
	h       Hierarchy
	scratch *Arena
	known   wellKnown
	depth   int
}

const scratchLimit = 1 << 12

type wellKnown struct {
	mixed, nonNull, null, yes, no, boolean, integer, float, str, numericStr, arrayKey, object, listKey, properties, falsy Type
}

func knownIn(s *Arena) wellKnown {
	k := wellKnown{
		mixed: s.Mixed(MixedAny), nonNull: s.Mixed(MixedNonNull), null: s.Null(), yes: s.True(), no: s.False(), boolean: s.Bool(),
		integer: s.Int(), float: s.Float(), str: s.String(0), numericStr: s.String(Numeric), arrayKey: s.ArrayKey(),
		object: s.Object(), listKey: s.listKey(),
	}
	k.properties = s.Array(k.str, k.mixed, MaybeEmpty)
	k.falsy = s.Union(k.null, k.no, s.IntLit(0), s.FloatLit(0), s.StringLit(token.TextNone), s.StringLit(falsyDigit), s.Shape(ShapeSpec{}))
	return k
}

func NewChecker(h Hierarchy) *Checker {
	s := NewArena()
	return &Checker{h: h, scratch: s, known: knownIn(s)}
}

func (c *Checker) Contains(container, input Type) bool {
	c.depth++
	defer c.leave()
	return c.contains(container, input)
}

func (c *Checker) leave() {
	if c.depth--; c.depth == 0 && c.scratch.Len() > scratchLimit {
		c.scratch.Reset()
		c.known = knownIn(c.scratch)
	}
}

func (c *Checker) contains(container, input Type) bool {
	if container.IsNil() {
		return true
	}
	if input.IsNil() {
		return c.contains(container, c.known.mixed)
	}
	for at := range input.NumAtoms() {
		x := input.Atom(at)
		if !c.atomIn(container, x) {
			return false
		}
	}
	return true
}

func (c *Checker) atomIn(container, x Type) bool {
	if x.Kind() == KindNever {
		return true
	}
	for at := range container.NumAtoms() {
		y := container.Atom(at)
		if c.atom(y, x) {
			return true
		}
	}
	if parts, n := c.split(x); n > 0 {
		for _, part := range parts[:n] {
			if !c.atomIn(container, part) {
				return false
			}
		}
		return true
	}
	switch x.Kind() {
	case KindTemplate:
		return c.contains(container, x.Bound())
	case KindConditional:
		return c.contains(container, x.Then()) && c.contains(container, x.Else())
	case KindIntersection:
		for at := range x.Len() {
			part := x.At(at)
			if c.contains(container, part) {
				return true
			}
		}
	case KindOperator, KindClassConst, KindAlias:
		return c.contains(container, c.upperBound(x))
	}
	return false
}

func (c *Checker) split(x Type) ([maxSplit]Type, int) {
	k := &c.known
	switch x.Kind() {
	case KindBool:
		return [maxSplit]Type{k.yes, k.no}, 2
	case KindArrayKey:
		return [maxSplit]Type{k.integer, k.str}, 2
	case KindScalar:
		if x.Truthy() {
			return [maxSplit]Type{}, 0
		}
		return [maxSplit]Type{k.boolean, k.integer, k.float, k.str}, 4
	case KindNumeric:
		return [maxSplit]Type{k.integer, k.float, k.numericStr}, 3
	}
	return [maxSplit]Type{}, 0
}

func (c *Checker) upperBound(x Type) Type {
	k := &c.known
	if x.Kind() != KindOperator {
		return k.mixed
	}
	switch x.Operator() {
	case KeyOf:
		return k.arrayKey
	case IntMask, IntMaskOf:
		return k.integer
	case PropertiesOf:
		return k.properties
	case New:
		return k.object
	}
	return k.mixed
}

func (c *Checker) atom(y, x Type) bool {
	if y.Kind() == x.Kind() && Equal(y, x) {
		return true
	}
	switch y.Kind() {
	case KindMixed:
		return c.inMixed(y.Mixed(), x)
	case KindBool:
		return boolKinds.has(x.Kind())
	case KindInt:
		return intKinds.has(x.Kind()) && rangeContains(y.Range(), x.Range())
	case KindFloat:
		return floatKinds.has(x.Kind())
	case KindString:
		return stringIn(y.StringFlags(), x)
	case KindStringLit:
		return x.Kind() == KindClassStringLit && x.Class() == y.Literal()
	case KindClassString:
		return c.inClassString(y, x)
	case KindClassStringLit:
		return x.Kind() == KindClassStringLit && strings.EqualFold(x.Class(), y.Class())
	case KindScalar:
		return scalarIn(y, x)
	case KindNumeric:
		return numericKinds.has(x.Kind()) || isNumericString(x)
	case KindArrayKey:
		return arrayKeyKinds.has(x.Kind())
	case KindResource:
		return x.Kind() == KindResource && (y.Resource() == AnyResource || y.Resource() == x.Resource())
	case KindObject:
		return objectKinds.has(x.Kind()) || x.Kind() == KindCallable && x.Form() == Closure
	case KindObjectShape:
		return c.inObjectShape(y, x)
	case KindNamed:
		return c.inNamed(y, x)
	case KindEnumCase:
		return x.Kind() == KindEnumCase && strings.EqualFold(x.Class(), y.Class()) && x.Name() == y.Name()
	case KindIntersection:
		for at := range y.Len() {
			part := y.At(at)
			if !c.atomIn(part, x) {
				return false
			}
		}
		return true
	case KindArray:
		return c.inArray(y, x)
	case KindList:
		return c.inList(y, x)
	case KindShape:
		return c.inShape(y, x)
	case KindIterable:
		return c.inIterable(y, x)
	case KindCallable:
		return c.inCallable(y, x)
	case KindConditional:
		return c.atomIn(y.Then(), x) && c.atomIn(y.Else(), x)
	}
	return false
}

func (c *Checker) inMixed(k MixedKind, x Type) bool {
	switch k {
	case MixedAny:
		return true
	case MixedNonNull:
		switch x.Kind() {
		case KindNull, KindVoid:
			return false
		case KindMixed:
			return x.Mixed() == MixedNonNull || x.Mixed() == MixedTruthy
		case KindTemplate:
			return c.atomIn(c.known.nonNull, x.Bound())
		}
		return true
	case MixedTruthy:
		return atomTruth(x) == AlwaysTruthy
	}
	return atomTruth(x) == AlwaysFalsy
}

func rangeContains(outer, inner Range) bool {
	if outer.HasMin && (!inner.HasMin || inner.Min < outer.Min) {
		return false
	}
	return !outer.HasMax || inner.HasMax && inner.Max <= outer.Max
}

const (
	satisfiedByClassNames = NonEmpty | NonFalsy | Literal
	maxSplit              = 4
)

func stringIn(want StringFlags, x Type) bool {
	switch x.Kind() {
	case KindString:
		return x.StringFlags()&want == want
	case KindStringLit:
		return literalFlags(x.Literal())&want == want
	case KindClassStringLit:
		return want&^satisfiedByClassNames == 0
	case KindClassString:
		return want&^(NonEmpty|NonFalsy) == 0
	}
	return false
}

func literalFlags(v string) StringFlags {
	f := Literal
	if v != token.TextNone {
		f |= NonEmpty
	}
	if v != token.TextNone && v != falsyDigit {
		f |= NonFalsy
	}
	if lexer.IsNumeric(v) {
		f |= Numeric
	}
	if caseStable(v, unicode.ToLower) {
		f |= Lowercase
	}
	if caseStable(v, unicode.ToUpper) {
		f |= Uppercase
	}
	return f
}

func caseStable(v string, to func(rune) rune) bool {
	for len(v) > 0 {
		r, size := utf8.DecodeRuneInString(v)
		if r == utf8.RuneError && size == 1 || to(r) != r {
			return false
		}
		v = v[size:]
	}
	return true
}

func isNumericString(x Type) bool {
	switch x.Kind() {
	case KindString:
		return x.StringFlags()&Numeric != 0
	case KindStringLit:
		return lexer.IsNumeric(x.Literal())
	}
	return false
}

func scalarIn(y, x Type) bool {
	if !scalarKinds.has(x.Kind()) && !isNumericString(x) {
		return false
	}
	return !y.Truthy() || atomTruth(x) == AlwaysTruthy
}

func filterIn(want, got ClassFilter) bool { return want == AnyClass || want == got }

func (c *Checker) inClassString(y, x Type) bool {
	switch x.Kind() {
	case KindStringLit:
		if !c.h.Extends(x.Literal(), x.Literal()) {
			return false
		}
		return c.inClassString(y, c.scratch.ClassStringLit(x.Literal()))
	case KindClassStringLit:
		if !filterIn(y.Filter(), c.h.Filter(x.Class())) {
			return false
		}
		of := y.Of()
		return of.IsNil() || c.atomIn(of, c.scratch.Named(x.Class(), Exact))
	case KindClassString:
		if !filterIn(y.Filter(), x.Filter()) {
			return false
		}
		of := y.Of()
		return of.IsNil() || !x.Of().IsNil() && c.contains(of, x.Of())
	}
	return false
}

func (c *Checker) inNamed(y, x Type) bool {
	switch x.Kind() {
	case KindEnumCase:
		return c.h.Extends(x.Class(), y.Class())
	case KindCallable:
		return x.Form() == Closure && c.h.Extends(ClassClosure, y.Class())
	case KindNamed:
	default:
		return false
	}
	if !c.h.Extends(x.Class(), y.Class()) {
		return false
	}
	if y.Late() != Exact && x.Late() == Exact && !c.h.Final(x.Class()) {
		return false
	}
	if y.Len() == 0 {
		return true
	}
	lifted, ok := c.h.Lift(c.scratch, x, y.Class())
	if !ok || lifted.Len() == 0 {
		return true
	}
	for i := range min(y.Len(), lifted.Len()) {
		want, got := y.At(i), lifted.At(i)
		if isMixed(want) || isMixed(got) {
			continue
		}
		var fits bool
		switch c.h.Variance(y.Class(), i) {
		case Covariant:
			fits = c.contains(want, got)
		case Contravariant:
			fits = c.contains(got, want)
		default:
			fits = c.contains(want, got) && c.contains(got, want)
		}
		if !fits {
			return false
		}
	}
	return true
}

func (c *Checker) inObjectShape(y, x Type) bool {
	switch x.Kind() {
	case KindObjectShape:
		return c.shapeItemsIn(y, x)
	case KindNamed:
		for at := range y.Len() {
			item := y.At(at)
			prop, ok := c.h.Property(c.scratch, x.Class(), item.Key().Literal())
			if !ok {
				if item.Optional() {
					continue
				}
				return false
			}
			if !c.contains(item.Value(), prop) {
				return false
			}
		}
		return true
	}
	return false
}

func (c *Checker) inArray(y, x Type) bool {
	if y.NonEmpty() && !x.NonEmpty() {
		return false
	}
	switch x.Kind() {
	case KindArray, KindList, KindShape:
	default:
		return false
	}
	key, value := c.arrayParams(x)
	return c.contains(y.Key(), key) && c.contains(y.Value(), value)
}

func (c *Checker) inList(y, x Type) bool {
	if y.NonEmpty() && !x.NonEmpty() || !x.IsList() {
		return false
	}
	_, value := c.arrayParams(x)
	return c.contains(y.Value(), value)
}

func (c *Checker) inIterable(y, x Type) bool {
	switch x.Kind() {
	case KindArray, KindList, KindShape:
		key, value := c.arrayParams(x)
		return c.contains(y.Key(), key) && c.contains(y.Value(), value)
	case KindIterable:
		return c.contains(y.Key(), x.Key()) && c.contains(y.Value(), x.Value())
	case KindNamed:
		lifted, ok := c.h.Lift(c.scratch, x, ClassTraversable)
		if !ok {
			return false
		}
		if lifted.Len() < traversableArgs {
			return isMixed(y.Key()) && isMixed(y.Value())
		}
		return c.contains(y.Key(), lifted.At(0)) && c.contains(y.Value(), lifted.At(1))
	}
	return false
}

const traversableArgs = 2

func (c *Checker) arrayParams(x Type) (Type, Type) {
	switch x.Kind() {
	case KindArray:
		return x.Key(), x.Value()
	case KindList:
		return c.known.listKey, x.Value()
	}
	return c.scratch.shapeParams(x)
}

func (c *Checker) inShape(y, x Type) bool {
	switch x.Kind() {
	case KindShape:
		if y.IsList() && !x.IsList() {
			return false
		}
		return c.shapeItemsIn(y, x)
	case KindArray, KindList:
		if !y.Unsealed() || y.IsList() && x.Kind() != KindList {
			return false
		}
		key, value := c.arrayParams(x)
		for at := range y.Len() {
			item := y.At(at)
			if !item.Optional() || !c.contains(item.Value(), value) {
				return false
			}
		}
		restKey, restValue := c.restParams(y)
		return c.contains(restKey, key) && c.contains(restValue, value)
	}
	return false
}

func (c *Checker) restParams(shape Type) (Type, Type) {
	key, value := shape.Key(), shape.Value()
	if key.IsNil() {
		key = c.known.arrayKey
		if shape.IsList() {
			key = c.known.listKey
		}
	}
	if value.IsNil() {
		value = c.known.mixed
	}
	return key, value
}

func findItem(shape, key Type) (Type, bool) {
	for at := range shape.Len() {
		item := shape.At(at)
		if Equal(item.Key(), key) {
			return item, true
		}
	}
	return Type{}, false
}

func (c *Checker) shapeItemsIn(y, x Type) bool {
	for at := range y.Len() {
		want := y.At(at)
		got, ok := findItem(x, want.Key())
		switch {
		case ok:
			if got.Optional() && !want.Optional() || !c.contains(want.Value(), got.Value()) {
				return false
			}
		case !want.Optional():
			return false
		case x.Unsealed():
			_, restValue := c.restParams(x)
			if !c.contains(want.Value(), restValue) {
				return false
			}
		}
	}
	for at := range x.Len() {
		got := x.At(at)
		if _, ok := findItem(y, got.Key()); ok {
			continue
		}
		if !y.Unsealed() {
			return false
		}
		restKey, restValue := c.restParams(y)
		if !c.contains(restKey, got.Key()) || !c.contains(restValue, got.Value()) {
			return false
		}
	}
	if !x.Unsealed() {
		return true
	}
	if !y.Unsealed() {
		return false
	}
	yKey, yValue := c.restParams(y)
	xKey, xValue := c.restParams(x)
	return c.contains(yKey, xKey) && c.contains(yValue, xValue)
}

func (c *Checker) inCallable(y, x Type) bool {
	switch x.Kind() {
	case KindCallable:
	case KindNamed:
		closure := strings.EqualFold(x.Class(), ClassClosure)
		if y.Form() == Closure && !closure || y.Pure() || y.HasSignature() {
			return false
		}
		return closure || c.h.Invokable(x.Class())
	case KindString:
		return y.Form() == AnyCallable && !y.Pure() && !y.HasSignature() && x.StringFlags()&CallableString != 0
	default:
		return false
	}
	if y.Form() == Closure && x.Form() != Closure || y.Pure() && !x.Pure() {
		return false
	}
	if !y.HasSignature() {
		return true
	}
	if !x.HasSignature() {
		return false
	}
	return c.signatureIn(y, x)
}

func (c *Checker) signatureIn(y, x Type) bool {
	required := 0
	for at := range x.Len() {
		p := x.At(at)
		if !p.Optional() && !p.Variadic() {
			required++
		}
	}
	if required > y.Len() && !lastVariadic(y) {
		return false
	}
	for i := range max(y.Len(), required) {
		want, ok := paramAt(y, i)
		if !ok {
			return false
		}
		got, ok := paramAt(x, i)
		if !ok {
			continue
		}
		if !c.contains(got.ParamType(), want.ParamType()) {
			return false
		}
	}
	if ret := y.Return(); !ret.IsNil() && ret.Kind() != KindVoid {
		return c.contains(ret, x.Return())
	}
	return true
}

func lastVariadic(callable Type) bool {
	n := callable.Len()
	return n > 0 && callable.At(n-1).Variadic()
}

func paramAt(callable Type, i int) (Type, bool) {
	if i < callable.Len() {
		return callable.At(i), true
	}
	if lastVariadic(callable) {
		return callable.At(callable.Len() - 1), true
	}
	return Type{}, false
}
