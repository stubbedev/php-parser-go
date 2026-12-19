package codex

import (
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	intBase        = 0
	numberBits     = 64
	maxShapeItems  = 64
	textUnderscore = string(rune(token.CharUnderscore))
)

func (s *scanner) value(e ast.Expr) types.ID {
	if e.IsNil() {
		return 0
	}
	t := s.valueType(e)
	return t.ID()
}

func (s *scanner) valueType(e ast.Expr) types.Type {
	a := s.arena
	switch e.Kind() {
	case ast.KindLiteral:
		return LiteralType(a, ast.Narrow[ast.Literal](e), s.src)
	case ast.KindInterpolatedString:
		return a.String(0)
	case ast.KindMagicConst:
		return MagicConstType(a, ast.Narrow[ast.MagicConst](e).Token())
	case ast.KindConstFetch:
		return s.constFetch(ast.Narrow[ast.ConstFetch](e))
	case ast.KindClassConstFetch:
		return s.classConstFetch(ast.Narrow[ast.ClassConstFetch](e))
	case ast.KindArray:
		return s.array(ast.Narrow[ast.Array](e))
	case ast.KindUnary:
		return s.unary(ast.Narrow[ast.Unary](e))
	case ast.KindBinary:
		return s.binary(ast.Narrow[ast.Binary](e))
	case ast.KindNew:
		if ref, ok := ClassOf(ast.Narrow[ast.New](e).Class(), s.source()); ok {
			return a.Named(ref.Name, types.Exact)
		}
	}
	return types.Type{}
}

func MagicConstType(a *types.Arena, k token.Kind) types.Type {
	if k == token.LineConst {
		return a.IntRange(types.Range{Min: 1, HasMin: true})
	}
	return a.String(0)
}

func LiteralType(a *types.Arena, lit ast.Literal, src string) types.Type {
	text := lit.Span().Text(src)
	switch lit.Token() {
	case token.IntegerLiteral:
		if v, err := strconv.ParseInt(text, intBase, numberBits); err == nil {
			return a.IntLit(v)
		}
		return a.Float()
	case token.FloatLiteral:
		if v, err := strconv.ParseFloat(strings.ReplaceAll(text, textUnderscore, token.TextNone), numberBits); err == nil {
			return a.FloatLit(v)
		}
		return a.Float()
	case token.ConstantString:
		if v, ok := lexer.Unquote(text); ok {
			return a.StringLit(v)
		}
		return a.String(0)
	}
	return types.Type{}
}

func (s *scanner) constFetch(fetch ast.ConstFetch) types.Type {
	a := s.arena
	text := fetch.Name().Span().Text(s.src)
	switch {
	case strings.EqualFold(text, token.TextTrue):
		return a.True()
	case strings.EqualFold(text, token.TextFalse):
		return a.False()
	case strings.EqualFold(text, token.TextNull):
		return a.Null()
	}
	if r, ok := s.names.Lookup(fetch.Name().ID()); ok {
		return a.ClassConst(token.TextNone, r.Effective())
	}
	return a.ClassConst(token.TextNone, text)
}

func (s *scanner) source() Source {
	return Source{s.src, s.names, Enclosing{Self: s.scope.self, Parent: s.scope.parent}}
}

type Enclosing struct {
	Self   string
	Parent string
}

type ClassRef struct {
	Name string
	Late types.Late
}

func ClassOf(e ast.Expr, src Source) (ClassRef, bool) {
	if fetch, ok := ast.As[ast.ConstFetch](e); ok {
		return ClassNamed(fetch.Name(), src)
	}
	if name, ok := ast.As[ast.Name](e); ok {
		return ClassNamed(name, src)
	}
	return ClassRef{}, false
}

func ClassNamed(name ast.Name, src Source) (ClassRef, bool) {
	if r, ok := src.Names.Lookup(name.ID()); ok {
		return ClassRef{Name: r.Name}, true
	}
	in := src.In
	var buf [keyBuffer]byte
	switch string(token.AppendLowerASCII(buf[:0], name.Span().Text(src.Text))) {
	case token.TextSelf:
		return ClassRef{Name: in.Self}, in.Self != token.TextNone
	case token.TextStatic:
		return ClassRef{Name: in.Self, Late: types.Static}, in.Self != token.TextNone
	case token.TextParent:
		return ClassRef{Name: in.Parent}, in.Parent != token.TextNone
	}
	return ClassRef{}, false
}

func (s *scanner) classConstFetch(fetch ast.ClassConstFetch) types.Type {
	ref, ok := ClassOf(fetch.Class(), s.source())
	class := ref.Name
	if !ok {
		return types.Type{}
	}
	constant := fetch.Name().Span().Text(s.src)
	if strings.EqualFold(constant, token.TextClass) {
		return s.arena.ClassStringLit(class)
	}
	return s.arena.ClassConst(class, constant)
}

func (s *scanner) unary(u ast.Unary) types.Type {
	operand := s.valueType(u.Operand())
	switch u.Op() {
	case token.Minus:
		switch operand.Kind() {
		case types.KindIntLit:
			return s.arena.IntLit(-operand.IntValue())
		case types.KindFloatLit:
			return s.arena.FloatLit(-operand.FloatValue())
		}
	case token.Plus:
		if operand.Kind() == types.KindIntLit || operand.Kind() == types.KindFloatLit {
			return operand
		}
	case token.Bang:
		return s.arena.Bool()
	}
	return types.Type{}
}

func (s *scanner) binary(b ast.Binary) types.Type {
	if b.Op() != token.Dot {
		return types.Type{}
	}
	left, right := s.valueType(b.Left()), s.valueType(b.Right())
	if left.Kind() == types.KindStringLit && right.Kind() == types.KindStringLit {
		return s.arena.StringLit(left.Literal() + right.Literal())
	}
	if types.Truthiness(left) == types.AlwaysTruthy || types.Truthiness(right) == types.AlwaysTruthy {
		return s.arena.String(types.NonEmpty)
	}
	return s.arena.String(0)
}

func (s *scanner) array(arr ast.Array) types.Type {
	a := s.arena
	items := arr.Items()
	if items.Len() > maxShapeItems {
		return s.generalArray(items)
	}
	shape := make([]types.Type, 0, items.Len())
	next, list := int64(0), true
	for _, item := range items.All() {
		if item.IsNil() || item.Unpack() || item.ByRef() {
			return s.generalArray(items)
		}
		key := a.IntLit(next)
		if k := item.Key(); !k.IsNil() {
			key = a.CastKey(s.valueType(k))
			if key.IsNil() {
				return s.generalArray(items)
			}
		}
		if key.Kind() == types.KindIntLit {
			list = list && key.IntValue() == next
			next = max(next, key.IntValue()+1)
		} else {
			list = false
		}
		shape = append(shape, a.ShapeItem(key, s.orMixed(s.valueType(item.Value())), false))
	}
	return a.Shape(types.ShapeSpec{Items: shape, List: list && len(shape) > 0})
}

func (s *scanner) orMixed(t types.Type) types.Type {
	if t.IsNil() {
		return s.arena.Mixed(types.MixedAny)
	}
	return t
}

func (s *scanner) generalArray(items ast.Nodes[ast.ArrayItem]) types.Type {
	a := s.arena
	var key, value types.Type
	list, size := true, types.MaybeEmpty
	for _, item := range items.All() {
		if item.IsNil() {
			continue
		}
		if item.Unpack() {
			list = false
			key, value = a.Union(key, a.ArrayKey()), a.Union(value, a.Mixed(types.MixedAny))
			continue
		}
		size = types.NonEmptySize
		k := a.IntRange(types.Range{HasMin: true})
		if !item.Key().IsNil() {
			list = false
			if k = a.CastKey(s.valueType(item.Key())); k.IsNil() {
				k = a.ArrayKey()
			}
		}
		key, value = a.Union(key, k), a.Union(value, s.orMixed(s.valueType(item.Value())))
	}
	if list {
		return a.List(s.orMixed(value), size)
	}
	return a.Array(s.orMixed(key), s.orMixed(value), size)
}
