package types

import (
	"iter"
	"math"

	"github.com/stubbedev/php-parser-go/token"
)

type Type struct {
	a  *Arena
	id ID
}

var noNode node

func (t Type) n() *node {
	if t.IsNil() {
		return &noNode
	}
	return &t.a.nodes[t.id]
}

func (t Type) IsNil() bool { return t.a == nil || t.id == 0 }

func (t Type) Arena() *Arena { return t.a }

func (t Type) ID() ID { return t.id }

func (t Type) Kind() Kind { return t.n().kind }

func (t Type) is(s kindSet) bool { return s.has(t.Kind()) }

func (t Type) has(f flag) bool { return t.n().flags&f != 0 }

func (t Type) child(id uint32) Type {
	if id == 0 {
		return Type{}
	}
	return Type{t.a, ID(id)}
}

func (t Type) Mixed() MixedKind { return MixedKind(t.n().aux) }

func (t Type) IntValue() int64 { n := t.n(); return int64(join(n.a, n.b)) }

func (t Type) Range() Range {
	n := t.n()
	if n.kind == KindIntLit {
		v := t.IntValue()
		return Range{Min: v, Max: v, HasMin: true, HasMax: true}
	}
	return Range{
		Min: int64(join(n.a, n.b)), Max: int64(join(n.c, n.d)),
		HasMin: n.flags&flagHasMin != 0, HasMax: n.flags&flagHasMax != 0,
	}
}

func (t Type) FloatValue() float64 { n := t.n(); return math.Float64frombits(join(n.a, n.b)) }

func (t Type) StringFlags() StringFlags { return StringFlags(t.n().aux) }

func (t Type) Truthy() bool { return t.has(flagTruthy) }

func (t Type) Filter() ClassFilter { return ClassFilter(t.n().aux) }

func (t Type) Late() Late { return Late(t.n().aux) }

func (t Type) Resource() ResourceState { return ResourceState(t.n().aux) }

func (t Type) Form() CallableForm { return CallableForm(t.n().aux) }

func (t Type) Operator() Operator { return Operator(t.n().aux) }

func (t Type) text() string {
	if !t.is(textKinds) {
		return token.TextNone
	}
	n := t.n()
	return t.a.str(n.a, n.b)
}

func (t Type) second() string {
	n := t.n()
	if !secondKinds.has(n.kind) && n.kind != KindParam {
		return token.TextNone
	}
	return t.a.str(n.c, n.d)
}

func (t Type) Literal() string { return t.text() }

func (t Type) Class() string {
	if t.Kind() == KindTemplate {
		return token.TextNone
	}
	return t.text()
}

func (t Type) Name() string {
	switch t.Kind() {
	case KindTemplate, KindParamRef:
		return t.text()
	}
	return t.second()
}

func (t Type) Owner() string {
	if t.Kind() != KindTemplate {
		return token.TextNone
	}
	return t.second()
}

func (t Type) Bound() Type {
	if t.Kind() != KindTemplate {
		return Type{}
	}
	return t.child(t.n().e)
}

func (t Type) Of() Type {
	if t.Kind() != KindClassString {
		return Type{}
	}
	return t.child(t.n().a)
}

func (t Type) Key() Type {
	if !t.is(keyedKinds) {
		return Type{}
	}
	return t.child(t.n().a)
}

func (t Type) Value() Type {
	if !t.is(valuedKinds) {
		return Type{}
	}
	return t.child(t.n().b)
}

func (t Type) Return() Type {
	if t.Kind() != KindCallable {
		return Type{}
	}
	return t.child(t.n().a)
}

func (t Type) ParamType() Type {
	if t.Kind() != KindParam {
		return Type{}
	}
	return t.child(t.n().a)
}

func (t Type) ParamDefault() Type {
	if t.Kind() != KindParam {
		return Type{}
	}
	return t.child(t.n().b)
}

func (t Type) NonEmpty() bool {
	switch t.Kind() {
	case KindShape:
		for item := range t.Elems() {
			if !item.Optional() {
				return true
			}
		}
		return false
	case KindString:
		return t.StringFlags()&NonEmpty != 0
	}
	return t.has(flagNonEmpty)
}

func (t Type) Optional() bool { return t.has(flagOptional) }
func (t Type) ByRef() bool    { return t.has(flagByRef) }
func (t Type) Variadic() bool { return t.has(flagVariadic) }
func (t Type) Unsealed() bool { return t.has(flagUnsealed) }
func (t Type) IsList() bool {
	switch t.Kind() {
	case KindList:
		return true
	case KindShape:
		return t.has(flagListShape) || t.Len() == 0 && !t.Unsealed()
	}
	return false
}
func (t Type) Negated() bool        { return t.has(flagNegated) }
func (t Type) Pure() bool           { return t.has(flagPure) }
func (t Type) HasSignature() bool   { return t.has(flagHasSignature) }
func (t Type) IsUnion() bool        { return t.Kind() == KindUnion }
func (t Type) IsIntersection() bool { return t.Kind() == KindIntersection }

func (t Type) ids() []ID {
	n := t.n()
	if !listKinds.has(n.kind) {
		return nil
	}
	return t.a.list(*n)
}

func (t Type) Len() int { return len(t.ids()) }

func (t Type) At(i int) Type { return Type{t.a, t.ids()[i]} }

func (t Type) Elems() iter.Seq[Type] {
	return func(yield func(Type) bool) {
		for _, id := range t.ids() {
			if !yield(Type{t.a, id}) {
				return
			}
		}
	}
}

func (t Type) NumAtoms() int {
	switch {
	case t.IsNil():
		return 0
	case t.IsUnion():
		return t.Len()
	}
	return 1
}

func (t Type) Atom(i int) Type {
	if t.IsUnion() {
		return t.At(i)
	}
	return t
}

func (t Type) Atoms() iter.Seq[Type] {
	if t.IsUnion() {
		return t.Elems()
	}
	return func(yield func(Type) bool) {
		if !t.IsNil() {
			yield(t)
		}
	}
}

func (t Type) Walk(visit func(Type) bool) {
	if t.IsNil() || !visit(t) {
		return
	}
	n := t.n()
	f := layouts[n.kind]
	for _, field := range [...]struct {
		has fields
		id  uint32
	}{{typeA, n.a}, {typeB, n.b}, {typeE, n.e}} {
		if f.has(field.has) {
			t.child(field.id).Walk(visit)
		}
	}
	for _, id := range t.ids() {
		Type{t.a, id}.Walk(visit)
	}
}

func (t Type) StringValue() (string, bool) {
	switch t.Kind() {
	case KindStringLit:
		return t.Literal(), true
	case KindClassStringLit:
		return t.Class(), true
	}
	return token.TextNone, false
}

func (t Type) part(i int) Type {
	if t.Kind() != KindConditional {
		return Type{}
	}
	return t.At(i)
}

func (t Type) Subject() Type { return t.part(conditionSubject) }
func (t Type) Target() Type  { return t.part(conditionTarget) }
func (t Type) Then() Type    { return t.part(conditionThen) }
func (t Type) Else() Type    { return t.part(conditionElse) }
