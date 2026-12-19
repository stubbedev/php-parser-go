package types

import (
	"math"
	"strings"
)

const (
	conditionSubject = iota
	conditionTarget
	conditionThen
	conditionElse
	conditionParts
)

type Size uint8

const (
	MaybeEmpty Size = iota
	NonEmptySize
)

type Range struct {
	Min, Max       int64
	HasMin, HasMax bool
}

type ShapeSpec struct {
	Items     []Type
	List      bool
	Unsealed  bool
	RestKey   Type
	RestValue Type
}

type ParamSpec struct {
	Type     Type
	Default  Type
	Name     string
	ByRef    bool
	Variadic bool
	Optional bool
}

type CallableSpec struct {
	Form      CallableForm
	Pure      bool
	Signature bool
	Params    []Type
	Return    Type
}

type ConditionalSpec struct {
	Subject, Target, Then, Else Type
	Negated                     bool
}

func lo(v uint64) uint32 { return uint32(v) }
func hi(v uint64) uint32 { return uint32(v >> 32) }

func join(lo, hi uint32) uint64 { return uint64(lo) | uint64(hi)<<32 }

func (a *Arena) simple(k Kind) Type { return a.add(node{kind: k}) }

func (a *Arena) Never() Type    { return a.simple(KindNever) }
func (a *Arena) Void() Type     { return a.simple(KindVoid) }
func (a *Arena) Null() Type     { return a.simple(KindNull) }
func (a *Arena) Bool() Type     { return a.simple(KindBool) }
func (a *Arena) True() Type     { return a.simple(KindTrue) }
func (a *Arena) False() Type    { return a.simple(KindFalse) }
func (a *Arena) Float() Type    { return a.simple(KindFloat) }
func (a *Arena) Numeric() Type  { return a.simple(KindNumeric) }
func (a *Arena) ArrayKey() Type { return a.simple(KindArrayKey) }
func (a *Arena) Object() Type   { return a.simple(KindObject) }
func (a *Arena) Int() Type      { return a.simple(KindInt) }

func (a *Arena) Mixed(k MixedKind) Type { return a.add(node{kind: KindMixed, aux: uint8(k)}) }

func (a *Arena) Scalar() Type { return a.simple(KindScalar) }

func (a *Arena) NonEmptyScalar() Type { return a.add(node{kind: KindScalar, flags: flagTruthy}) }

func (a *Arena) BoolLit(v bool) Type {
	if v {
		return a.True()
	}
	return a.False()
}

func (a *Arena) IntLit(v int64) Type {
	u := uint64(v)
	return a.add(node{kind: KindIntLit, a: lo(u), b: hi(u)})
}

func (a *Arena) IntRange(r Range) Type {
	if r.HasMin && r.HasMax && r.Min == r.Max {
		return a.IntLit(r.Min)
	}
	n := node{kind: KindInt}
	if r.HasMin {
		u := uint64(r.Min)
		n.flags |= flagHasMin
		n.a, n.b = lo(u), hi(u)
	}
	if r.HasMax {
		u := uint64(r.Max)
		n.flags |= flagHasMax
		n.c, n.d = lo(u), hi(u)
	}
	return a.add(n)
}

func (a *Arena) FloatLit(v float64) Type {
	u := math.Float64bits(v)
	return a.add(node{kind: KindFloatLit, a: lo(u), b: hi(u)})
}

func (a *Arena) String(f StringFlags) Type {
	return a.add(node{kind: KindString, aux: uint8(normalFlags(f))})
}

func normalFlags(f StringFlags) StringFlags {
	if f&(NonFalsy|Numeric|CallableString) != 0 {
		f |= NonEmpty
	}
	return f
}

func (a *Arena) textNode(k Kind, s string) node {
	n := node{kind: k}
	n.a, n.b = a.intern(s)
	return n
}

func (a *Arena) StringLit(v string) Type { return a.add(a.textNode(KindStringLit, v)) }

func (a *Arena) ClassString(f ClassFilter, of Type) Type {
	return a.add(node{kind: KindClassString, aux: uint8(f), a: uint32(a.own(of))})
}

func (a *Arena) ClassStringLit(class string) Type {
	return a.add(a.textNode(KindClassStringLit, class))
}

func (a *Arena) Resource(s ResourceState) Type { return a.add(node{kind: KindResource, aux: uint8(s)}) }

func (a *Arena) Class(class string) Type {
	if strings.EqualFold(class, ClassClosure) {
		return a.Callable(CallableSpec{Form: Closure})
	}
	return a.Named(class, Exact)
}

func (a *Arena) Named(class string, late Late, args ...Type) Type {
	n := a.textNode(KindNamed, class)
	n.aux = uint8(late)
	return a.withList(n, args)
}

func (a *Arena) pair(k Kind, first, second string) node {
	n := a.textNode(k, first)
	n.c, n.d = a.intern(second)
	return n
}

func (a *Arena) EnumCase(class, name string) Type { return a.add(a.pair(KindEnumCase, class, name)) }

func (a *Arena) ClassConst(class, pattern string) Type {
	return a.add(a.pair(KindClassConst, class, pattern))
}

func (a *Arena) Alias(class, name string) Type { return a.add(a.pair(KindAlias, class, name)) }

func (a *Arena) Template(name, owner string, bound Type) Type {
	n := a.pair(KindTemplate, name, owner)
	n.e = uint32(a.own(bound))
	return a.add(n)
}

func (a *Arena) ParamRef(name string) Type { return a.add(a.textNode(KindParamRef, name)) }

func (a *Arena) Intersection(parts ...Type) Type {
	return a.withList(node{kind: KindIntersection}, parts)
}

func sizeFlag(s Size) flag {
	if s == NonEmptySize {
		return flagNonEmpty
	}
	return 0
}

func (a *Arena) Array(key, value Type, s Size) Type {
	return a.add(node{kind: KindArray, flags: sizeFlag(s), a: uint32(a.own(key)), b: uint32(a.own(value))})
}

func (a *Arena) List(value Type, s Size) Type {
	return a.add(node{kind: KindList, flags: sizeFlag(s), b: uint32(a.own(value))})
}

func (a *Arena) Iterable(key, value Type) Type {
	return a.add(node{kind: KindIterable, a: uint32(a.own(key)), b: uint32(a.own(value))})
}

func (a *Arena) ShapeItem(key, value Type, optional bool) Type {
	n := node{kind: KindShapeItem, a: uint32(a.own(key)), b: uint32(a.own(value))}
	if optional {
		n.flags = flagOptional
	}
	return a.add(n)
}

func (a *Arena) Shape(s ShapeSpec) Type {
	n := node{kind: KindShape, a: uint32(a.own(s.RestKey)), b: uint32(a.own(s.RestValue))}
	if s.List {
		n.flags |= flagListShape
	}
	if s.Unsealed {
		n.flags |= flagUnsealed
	}
	return a.withList(n, s.Items)
}

func (a *Arena) ObjectShape(items []Type, unsealed bool) Type {
	n := node{kind: KindObjectShape}
	if unsealed {
		n.flags = flagUnsealed
	}
	return a.withList(n, items)
}

func (a *Arena) Param(p ParamSpec) Type {
	n := node{kind: KindParam, a: uint32(a.own(p.Type)), b: uint32(a.own(p.Default))}
	n.c, n.d = a.intern(p.Name)
	for _, f := range [...]struct {
		set bool
		f   flag
	}{{p.ByRef, flagByRef}, {p.Variadic, flagVariadic}, {p.Optional, flagOptional}} {
		if f.set {
			n.flags |= f.f
		}
	}
	return a.add(n)
}

func (a *Arena) Callable(c CallableSpec) Type {
	n := node{kind: KindCallable, aux: uint8(c.Form), a: uint32(a.own(c.Return))}
	if c.Pure {
		n.flags |= flagPure
	}
	if c.Signature {
		n.flags |= flagHasSignature
	}
	return a.withList(n, c.Params)
}

func (a *Arena) Conditional(c ConditionalSpec) Type {
	n := node{kind: KindConditional}
	if c.Negated {
		n.flags = flagNegated
	}
	parts := [conditionParts]Type{c.Subject, c.Target, c.Then, c.Else}
	return a.withList(n, parts[:])
}

func (a *Arena) Operator(op Operator, args ...Type) Type {
	return a.withList(node{kind: KindOperator, aux: uint8(op)}, args)
}
