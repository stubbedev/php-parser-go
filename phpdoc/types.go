package phpdoc

import (
	"iter"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

type TypeID uint32

type flag uint8

const (
	flagOptional flag = 1 << iota
	flagByRef
	flagVariadic
	flagNegated
	flagUnsealed
)

type node struct {
	kind     TypeKind
	flags    flag
	variance Variance
	span     ast.Span
	a, b     TypeID
	list     uint32
	count    uint32
}

type Type struct {
	d  *Doc
	id TypeID
}

var noNode node

func (t Type) node() *node {
	if t.IsNil() {
		return &noNode
	}
	return &t.d.nodes[t.id]
}

func (t Type) IsNil() bool { return t.d == nil || t.id == 0 }

func (t Type) Kind() TypeKind { return t.node().kind }

func (t Type) Span() ast.Span { return t.node().span }

func (t Type) Text() string {
	if t.IsNil() {
		return token.TextNone
	}
	return t.Span().Text(t.d.src)
}

func (t Type) has(f flag) bool { return t.node().flags&f != 0 }

var (
	innerKinds       = kinds(KindNullable, KindArray, KindOffset, KindParam, KindVariance)
	baseKinds        = kinds(KindGeneric, KindShape, KindCallable)
	listKinds        = kinds(KindUnion, KindIntersection, KindGeneric, KindShape, KindShapeRest, KindCallable)
	nameKinds        = kinds(KindParam, KindConstFetch)
	offsetKinds      = kinds(KindOffset)
	shapeItemKinds   = kinds(KindShapeItem)
	callableKinds    = kinds(KindCallable)
	constFetchKinds  = kinds(KindConstFetch)
	conditionalKinds = kinds(KindConditional)
)

func (t Type) pick(s kindSet, id TypeID) Type {
	if !s.has(t.Kind()) {
		return Type{d: t.d}
	}
	return Type{t.d, id}
}

func (t Type) Inner() Type { return t.pick(innerKinds, t.node().a) }

func (t Type) Base() Type { return t.pick(baseKinds, t.node().a) }

func (t Type) Key() Type {
	if t.Kind() == KindOffset {
		return t.pick(offsetKinds, t.node().b)
	}
	return t.pick(shapeItemKinds, t.node().a)
}

func (t Type) Value() Type { return t.pick(shapeItemKinds, t.node().b) }

func (t Type) Return() Type { return t.pick(callableKinds, t.node().b) }

func (t Type) Class() Type { return t.pick(constFetchKinds, t.node().a) }

func (t Type) Name() Type { return t.pick(nameKinds, t.node().b) }

func (t Type) part(i int) Type {
	n := t.node()
	if !conditionalKinds.has(n.kind) {
		return Type{d: t.d}
	}
	return Type{t.d, t.d.lists[n.list+uint32(i)]}
}

func (t Type) Subject() Type { return t.part(conditionSubject) }
func (t Type) Target() Type  { return t.part(conditionTarget) }
func (t Type) Then() Type    { return t.part(conditionThen) }
func (t Type) Else() Type    { return t.part(conditionElse) }

func (t Type) Elems() iter.Seq[Type] {
	return func(yield func(Type) bool) {
		n := t.node()
		if !listKinds.has(n.kind) {
			return
		}
		for _, id := range t.d.lists[n.list : n.list+n.count] {
			if !yield(Type{t.d, id}) {
				return
			}
		}
	}
}

func (t Type) Len() int {
	if !listKinds.has(t.Kind()) {
		return 0
	}
	return int(t.node().count)
}

func (t Type) Optional() bool { return t.has(flagOptional) }
func (t Type) ByRef() bool    { return t.has(flagByRef) }
func (t Type) Variadic() bool { return t.has(flagVariadic) }
func (t Type) Negated() bool  { return t.has(flagNegated) }
func (t Type) Unsealed() bool { return t.has(flagUnsealed) }

func (t Type) Variance() Variance { return t.node().variance }

const (
	conditionSubject = iota
	conditionTarget
	conditionThen
	conditionElse
)

func (t Type) String() string {
	var b strings.Builder
	t.format(&b)
	return b.String()
}

var compound = kinds(KindUnion, KindIntersection, KindConditional)

func (t Type) formatOperand(b *strings.Builder) {
	if compound.has(t.Kind()) && t.Kind() != KindConditional {
		b.WriteByte(token.CharLeftParen)
		t.format(b)
		b.WriteByte(token.CharRightParen)
		return
	}
	t.format(b)
}

func (t Type) formatList(b *strings.Builder) {
	i := 0
	for e := range t.Elems() {
		if i > 0 {
			b.WriteString(TextListSeparator)
		}
		e.format(b)
		i++
	}
}

func (t Type) format(b *strings.Builder) {
	if t.IsNil() {
		return
	}
	switch t.Kind() {
	case KindNullable:
		b.WriteByte(token.CharQuestion)
		t.Inner().formatOperand(b)
	case KindUnion, KindIntersection:
		sep := TextUnion
		if t.Kind() == KindIntersection {
			sep = TextIntersection
		}
		i := 0
		for e := range t.Elems() {
			if i > 0 {
				b.WriteString(sep)
			}
			e.formatOperand(b)
			i++
		}
	case KindGeneric:
		t.Base().format(b)
		b.WriteByte(token.CharLessThan)
		t.formatList(b)
		b.WriteByte(token.CharGreaterThan)
	case KindArray:
		t.Inner().formatOperand(b)
		b.WriteString(textArraySuffix)
	case KindOffset:
		t.Inner().formatOperand(b)
		b.WriteByte(token.CharLeftBracket)
		t.Key().format(b)
		b.WriteByte(token.CharRightBracket)
	case KindShape:
		t.Base().format(b)
		b.WriteByte(token.CharLeftBrace)
		t.formatList(b)
		b.WriteByte(token.CharRightBrace)
	case KindShapeItem:
		if key := t.Key(); !key.IsNil() {
			key.format(b)
			if t.Optional() {
				b.WriteByte(token.CharQuestion)
			}
			b.WriteString(TextTypeSeparator)
		}
		t.Value().format(b)
	case KindShapeRest:
		b.WriteString(token.TextEllipsis)
		if t.Len() > 0 {
			b.WriteByte(token.CharLessThan)
			t.formatList(b)
			b.WriteByte(token.CharGreaterThan)
		}
	case KindCallable:
		t.Base().format(b)
		b.WriteByte(token.CharLeftParen)
		t.formatList(b)
		b.WriteByte(token.CharRightParen)
		if r := t.Return(); !r.IsNil() {
			b.WriteString(TextTypeSeparator)
			r.formatOperand(b)
		}
	case KindParam:
		t.Inner().format(b)
		if !t.Inner().IsNil() && (t.ByRef() || t.Variadic() || !t.Name().IsNil()) {
			b.WriteByte(token.CharSpace)
		}
		if t.ByRef() {
			b.WriteByte(token.CharAmpersand)
		}
		if t.Variadic() {
			b.WriteString(token.TextEllipsis)
		}
		t.Name().format(b)
		if t.Optional() {
			b.WriteByte(token.CharEquals)
		}
	case KindConditional:
		b.WriteByte(token.CharLeftParen)
		t.Subject().format(b)
		b.WriteString(TextIs)
		if t.Negated() {
			b.WriteString(TextNot)
		}
		t.Target().format(b)
		b.WriteString(TextThen)
		t.Then().format(b)
		b.WriteString(TextElse)
		t.Else().format(b)
		b.WriteByte(token.CharRightParen)
	case KindConstFetch:
		if class := t.Class(); !class.IsNil() {
			class.format(b)
			b.WriteString(token.TextDoubleColon)
		}
		t.Name().format(b)
	case KindVariance:
		b.WriteString([...]string{Covariant: wordCovariant, Contravariant: wordContravariant}[t.Variance()])
		b.WriteByte(token.CharSpace)
		t.Inner().format(b)
	default:
		b.WriteString(t.Text())
	}
}
