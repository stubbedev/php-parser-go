package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	functionCount          = "count"
	functionSizeof         = "sizeof"
	functionGettype        = "gettype"
	functionGetClass       = "get_class"
	functionInArray        = "in_array"
	functionArrayKeyExists = "array_key_exists"
	functionKeyExists      = "key_exists"
	functionMethodExists   = "method_exists"
	functionPropertyExists = "property_exists"
	calledSuffix           = string(rune(token.CharLeftParen)) + string(rune(token.CharRightParen))
	typeNameNull           = "NULL"
	typeNameResource       = "resource"
	strictArgument         = 2
)

func (a *Analyzer) narrow(cond ast.Expr, s *scope, truthy bool) {
	switch cond.Kind() {
	case ast.KindUnary:
		if u := ast.Narrow[ast.Unary](cond); u.Op() == token.Bang {
			a.narrow(u.Operand(), s, !truthy)
		}
	case ast.KindBinary:
		a.narrowBinary(ast.Narrow[ast.Binary](cond), s, truthy)
	case ast.KindInstanceOf:
		a.narrowInstanceOf(ast.Narrow[ast.InstanceOf](cond), s, truthy)
	case ast.KindIsset:
		if !truthy {
			return
		}
		for _, v := range ast.Narrow[ast.Isset](cond).Vars().All() {
			a.isSet(v, s)
		}
	case ast.KindEmpty:
		if truthy {
			return
		}
		operand := ast.Narrow[ast.Empty](cond).Operand()
		a.define(operand, s)
		a.narrow(operand, s, true)
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		a.narrowCall(cond, s, truthy)
	case ast.KindAssign:
		a.narrow(ast.Narrow[ast.Assign](cond).Target(), s, truthy)
	case ast.KindVariable, ast.KindPropertyFetch:
		kind := types.MixedFalsy
		if truthy {
			kind = types.MixedTruthy
		}
		a.refine(cond, s, refinement{to: a.arena.Mixed(kind), exact: true})
		if v, ok := ast.As[ast.Variable](cond); ok {
			s.when(variableName(v, a.src.Text), truthy)
		}
	}
}

type refinement struct {
	to      types.Type
	removed types.Type
	exact   bool
}

func (a *Analyzer) refined(t types.Type, r refinement) types.Type {
	switch {
	case !r.removed.IsNil():
		if t.IsNil() {
			return t
		}
		return a.check.Subtract(a.arena, t, r.removed, &a.cases)
	case r.exact:
		if t.IsNil() {
			return t
		}
		return a.check.Intersect(a.arena, t, r.to)
	}
	return a.narrowTo(t, r.to)
}

func (a *Analyzer) refine(target ast.Expr, s *scope, r refinement) {
	if key, ok := a.pathOf(target); ok {
		a.quiet++
		current := a.expr(target, s)
		a.quiet--
		if changed := a.refined(current, r); !changed.IsNil() {
			s.narrowPath(key, changed)
		}
		return
	}
	v, ok := ast.As[ast.Variable](target)
	if !ok {
		return
	}
	name := variableName(v, a.src.Text)
	i := s.find(name)
	if i < 0 || name == thisVariable && s.vars[i].typ.IsNil() {
		return
	}
	if changed := a.refined(s.vars[i].typ, r); !changed.IsNil() {
		s.vars[i].typ = changed
	}
}

func (a *Analyzer) isSet(e ast.Expr, s *scope) {
	a.define(e, s)
	if d, ok := ast.As[ast.ArrayDimFetch](e); ok && d.Dim().Kind() == ast.KindLiteral {
		a.quiet++
		key := a.arena.CastKey(a.expr(d.Dim(), s))
		a.quiet--
		a.requireKey(d.Array(), key, s)
	}
	null := a.arena.Null()
	for ; pathable(e); e = inner(e) {
		key, _ := a.pathOf(e)
		outer := a.silence(silencedByIsset)
		a.quiet++
		current := a.expr(e, s)
		a.quiet--
		a.silent = outer
		s.narrowPath(key, a.refined(current, refinement{removed: null}))
	}
	if v, ok := ast.As[ast.Variable](e); ok {
		a.define(v.Expr(), s)
		a.refine(e, s, refinement{removed: null})
	}
}

func inner(e ast.Expr) ast.Expr {
	if p, ok := ast.As[ast.PropertyFetch](e); ok {
		return p.Object()
	}
	return ast.Narrow[ast.ArrayDimFetch](e).Array()
}

func (a *Analyzer) define(e ast.Expr, s *scope) {
	v, ok := ast.As[ast.Variable](e)
	if !ok {
		return
	}
	name := variableName(v, a.src.Text)
	if i := s.find(name); i >= 0 {
		s.vars[i].maybe = false
		return
	}
	if superglobals[name] {
		return
	}
	s.set(name, a.arena.Mixed(types.MixedAny))
}

func assigned(e ast.Expr) ast.Expr {
	if as, ok := ast.As[ast.Assign](e); ok && as.Op() == token.Equals {
		return as.Target()
	}
	return e
}

func (a *Analyzer) narrowable(e ast.Expr) bool {
	_, path := a.pathOf(e)
	return path || e.Kind() == ast.KindVariable
}

func (a *Analyzer) pathOf(e ast.Expr) (string, bool) {
	if !pathable(e) {
		return token.TextNone, false
	}
	return strings.TrimPrefix(e.Span().Text(a.src.Text), variablePrefix), true
}

func pathable(e ast.Expr) bool {
	var inner ast.Expr
	switch e.Kind() {
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](e)
		if p.Nullsafe() || p.Name().Kind() != ast.KindIdentifierExpr {
			return false
		}
		inner = p.Object()
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](e)
		if d.Dim().Kind() != ast.KindLiteral {
			return false
		}
		inner = d.Array()
	default:
		return false
	}
	return inner.Kind() == ast.KindVariable || pathable(inner)
}

func root(e ast.Expr) (ast.Variable, bool) {
	for {
		switch e.Kind() {
		case ast.KindVariable:
			return ast.Narrow[ast.Variable](e), true
		case ast.KindPropertyFetch:
			e = ast.Narrow[ast.PropertyFetch](e).Object()
		case ast.KindArrayDimFetch:
			e = ast.Narrow[ast.ArrayDimFetch](e).Array()
		default:
			return ast.Variable{}, false
		}
	}
}

func (a *Analyzer) narrowTo(current, target types.Type) types.Type {
	if isUnknown(current) {
		return target
	}
	if t := a.check.Intersect(a.arena, current, target); t.Kind() != types.KindNever {
		return t
	}
	return target
}

func (a *Analyzer) narrowBinary(b ast.Binary, s *scope, truthy bool) {
	switch b.Op() {
	case token.BooleanAnd, token.And:
		if truthy {
			a.bothRan(b, s, true)
		} else {
			a.eitherFailed(b, s, false)
		}
		return
	case token.BooleanOr, token.Or:
		if truthy {
			a.eitherFailed(b, s, true)
		} else {
			a.bothRan(b, s, false)
		}
		return
	case token.IsIdentical, token.IsNotIdentical:
	case token.IsEqual, token.IsNotEqual, token.LessThan, token.GreaterThan, token.IsSmallerOrEqual, token.IsGreaterOrEqual:
		a.narrowCount(b, s, truthy)
		return
	default:
		return
	}
	if a.narrowCount(b, s, truthy) {
		return
	}
	positive := (b.Op() == token.IsIdentical) == truthy
	if a.narrowKind(b.Left(), b.Right(), s, positive) || a.narrowKind(b.Right(), b.Left(), s, positive) {
		return
	}
	if !positive && (a.coalesced(b.Left(), b.Right(), s) || a.coalesced(b.Right(), b.Left(), s)) {
		return
	}
	for _, pair := range [...][2]ast.Expr{{assigned(b.Left()), b.Right()}, {assigned(b.Right()), b.Left()}} {
		if !a.narrowable(pair[0]) {
			continue
		}
		a.quiet++
		value := a.expr(pair[1], s)
		a.quiet--
		if !literal(value) {
			continue
		}
		if positive {
			a.refine(pair[0], s, refinement{to: value})
		} else {
			a.refine(pair[0], s, refinement{removed: value})
		}
		return
	}
}

var flipped = [token.NumKinds]token.Kind{
	token.LessThan: token.GreaterThan, token.GreaterThan: token.LessThan,
	token.IsSmallerOrEqual: token.IsGreaterOrEqual, token.IsGreaterOrEqual: token.IsSmallerOrEqual,
	token.IsIdentical: token.IsIdentical, token.IsNotIdentical: token.IsNotIdentical,
	token.IsEqual: token.IsEqual, token.IsNotEqual: token.IsNotEqual,
}

var negated = [token.NumKinds]token.Kind{
	token.LessThan: token.IsGreaterOrEqual, token.GreaterThan: token.IsSmallerOrEqual,
	token.IsSmallerOrEqual: token.GreaterThan, token.IsGreaterOrEqual: token.LessThan,
	token.IsIdentical: token.IsNotIdentical, token.IsNotIdentical: token.IsIdentical,
	token.IsEqual: token.IsNotEqual, token.IsNotEqual: token.IsEqual,
}

func (a *Analyzer) narrowCount(b ast.Binary, s *scope, truthy bool) bool {
	op, bound := b.Op(), b.Right()
	target, ok := a.counted(b.Left())
	if !ok {
		if target, ok = a.counted(b.Right()); !ok {
			return false
		}
		op, bound = flipped[op], b.Left()
	}
	if !truthy {
		op = negated[op]
	}
	a.quiet++
	n := a.expr(bound, s)
	a.quiet--
	if n.Kind() != types.KindIntLit {
		return true
	}
	limit := n.IntValue()
	switch {
	case op == token.GreaterThan && limit >= 0,
		op == token.IsGreaterOrEqual && limit >= 1,
		(op == token.IsIdentical || op == token.IsEqual) && limit >= 1,
		(op == token.IsNotIdentical || op == token.IsNotEqual) && limit == 0:
		a.refine(target, s, refinement{to: a.arena.Array(a.arena.ArrayKey(), a.arena.Mixed(types.MixedAny), types.NonEmptySize), exact: true})
	}
	return true
}

func (a *Analyzer) counted(e ast.Expr) (ast.Expr, bool) {
	name, args, ok := a.calledFunction(e)
	if !ok || name != functionCount && name != functionSizeof || args.Args().Len() == 0 {
		return ast.Expr{}, false
	}
	target := args.Args().At(0).Value()
	return target, a.narrowable(target)
}

func (a *Analyzer) narrowKind(probe, other ast.Expr, s *scope, positive bool) bool {
	target, of, ok := a.probed(probe)
	if !ok {
		return false
	}
	a.quiet++
	value := a.expr(other, s)
	a.quiet--
	var t types.Type
	switch {
	case of == probeType && value.Kind() == types.KindStringLit:
		build, known := typeNames[value.Literal()]
		if !known {
			return true
		}
		t = build(a.arena)
	case of == probeClass && (value.Kind() == types.KindStringLit || value.Kind() == types.KindClassStringLit):
		class := value.Literal()
		if value.Kind() == types.KindClassStringLit {
			class = value.Class()
		}
		k, exists := a.cb.Class(class)
		if !exists {
			return true
		}
		t = a.arena.Named(k.Name(), types.Exact)
		if !positive && k.Decl().Flags()&symbols.Final == 0 {
			return true
		}
	default:
		return true
	}
	if positive {
		a.refine(target, s, refinement{to: t, exact: true})
	} else {
		a.refine(target, s, refinement{removed: t})
	}
	return true
}

type probe uint8

const (
	probeType probe = iota
	probeClass
)

func (a *Analyzer) probed(e ast.Expr) (ast.Expr, probe, bool) {
	if c, ok := ast.As[ast.ClassConstFetch](e); ok && strings.EqualFold(c.Name().Span().Text(a.src.Text), token.TextClass) && a.narrowable(c.Class()) {
		return c.Class(), probeClass, true
	}
	name, args, ok := a.calledFunction(e)
	if !ok || args.Args().Len() == 0 {
		return ast.Expr{}, 0, false
	}
	target := args.Args().At(0).Value()
	if !a.narrowable(target) {
		return ast.Expr{}, 0, false
	}
	switch name {
	case functionGettype:
		return target, probeType, true
	case functionGetClass:
		return target, probeClass, true
	}
	return ast.Expr{}, 0, false
}

var typeNames = map[string]func(*types.Arena) types.Type{
	token.TextString:  func(a *types.Arena) types.Type { return a.String(0) },
	token.TextInteger: (*types.Arena).Int,
	token.TextDouble:  (*types.Arena).Float,
	token.TextBoolean: (*types.Arena).Bool,
	token.TextArray: func(a *types.Arena) types.Type {
		return a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty)
	},
	token.TextObject: (*types.Arena).Object,
	typeNameNull:     (*types.Arena).Null,
	typeNameResource: func(a *types.Arena) types.Type { return a.Resource(types.AnyResource) },
}

func (a *Analyzer) coalesced(side, other ast.Expr, s *scope) bool {
	c, ok := ast.As[ast.Binary](side)
	if !ok || c.Op() != token.Coalesce || !a.narrowable(c.Left()) {
		return false
	}
	a.quiet++
	fallback, value := a.expr(c.Right(), s), a.expr(other, s)
	a.quiet--
	if !literal(value) || !types.Equal(fallback, value) {
		return false
	}
	a.refine(c.Left(), s, refinement{removed: a.arena.Null()})
	a.refine(c.Left(), s, refinement{removed: value})
	return true
}

func (a *Analyzer) bothRan(b ast.Binary, s *scope, truthy bool) {
	a.narrow(b.Left(), s, truthy)
	a.quiet++
	a.expr(b.Right(), s)
	a.quiet--
	a.narrow(b.Right(), s, truthy)
}

func (a *Analyzer) eitherFailed(b ast.Binary, s *scope, truthy bool) {
	short := a.clone(s)
	a.narrow(b.Left(), short, truthy)
	both := a.clone(s)
	a.narrow(b.Left(), both, !truthy)
	a.quiet++
	a.expr(b.Right(), both)
	a.quiet--
	a.narrow(b.Right(), both, truthy)
	a.absorb(short, both)
	a.release(both)
	a.replace(s, short)
}

func literal(t types.Type) bool {
	switch t.Kind() {
	case types.KindNull, types.KindTrue, types.KindFalse, types.KindIntLit, types.KindStringLit, types.KindEnumCase:
		return true
	}
	return false
}

func (a *Analyzer) narrowInstanceOf(i ast.InstanceOf, s *scope, truthy bool) {
	ref, ok := codex.ClassOf(i.Class(), a.src)
	if !ok {
		return
	}
	class := a.arena.Named(ref.Name, types.Exact)
	if truthy {
		a.refine(i.Operand(), s, refinement{to: class})
	} else {
		a.refine(i.Operand(), s, refinement{removed: class})
	}
}

func (a *Analyzer) narrowCall(c ast.Expr, s *scope, truthy bool) {
	want := codex.AssertsIfFalse
	if truthy {
		want = codex.AssertsIfTrue
		a.narrowGuard(c, s)
		a.narrowMembership(c, s)
	}
	a.applyAssertions(c, s, want)
}

func (a *Analyzer) narrowMembership(c ast.Expr, s *scope) {
	name, args, ok := a.calledFunction(c)
	if !ok || args.Args().Len() < 2 {
		return
	}
	needle, haystack := args.Args().At(0).Value(), args.Args().At(1).Value()
	switch name {
	case functionInArray:
		if args.Args().Len() <= strictArgument || !a.narrowable(needle) {
			return
		}
		a.quiet++
		strict, values := a.expr(args.Args().At(strictArgument).Value(), s), a.expr(haystack, s)
		a.quiet--
		if strict.Kind() != types.KindTrue || !a.allOf(values, isArray) {
			return
		}
		if _, v := a.keyValue(values); settled(v) {
			a.refine(needle, s, refinement{to: v, exact: true})
		}
	case functionArrayKeyExists, functionKeyExists:
		a.quiet++
		key := a.arena.CastKey(a.expr(needle, s))
		a.quiet--
		a.requireKey(haystack, key, s)
	case functionPropertyExists:
		a.propertyExists(needle, haystack, s)
	case functionMethodExists:
		a.methodExists(needle, haystack, s)
	}
}

func (a *Analyzer) memberNamed(object, member ast.Expr, s *scope) (string, string, bool) {
	base, ok := a.objectPath(object)
	if !ok {
		return token.TextNone, token.TextNone, false
	}
	a.quiet++
	name := a.expr(member, s)
	a.quiet--
	if name.Kind() != types.KindStringLit {
		return token.TextNone, token.TextNone, false
	}
	return base, name.Literal(), true
}

func (a *Analyzer) objectPath(object ast.Expr) (string, bool) {
	if object.Kind() != ast.KindVariable && !pathable(object) {
		return token.TextNone, false
	}
	return strings.TrimPrefix(object.Span().Text(a.src.Text), variablePrefix), true
}

func (a *Analyzer) propertyExists(object, member ast.Expr, s *scope) {
	base, name, ok := a.memberNamed(object, member, s)
	if !ok {
		return
	}
	key := base + pathSeparator + name
	if s.find(key) >= 0 {
		return
	}
	a.quiet++
	t := a.onObjects(a.expr(object, s), false, object.Span(), access{kind: propertyAccess, name: name, at: object.Span()}, s)
	a.quiet--
	s.narrowPath(key, a.orMixed(t))
}

func (a *Analyzer) methodExists(object, member ast.Expr, s *scope) {
	if base, name, ok := a.memberNamed(object, member, s); ok {
		s.narrowPath(base+pathSeparator+name+calledSuffix, types.Type{})
	}
}

func (a *Analyzer) methodGuarded(object ast.Expr, name string, s *scope) bool {
	base, ok := a.objectPath(object)
	if !ok {
		return false
	}
	a.keyBuf = append(append(append(append(a.keyBuf[:0], base...), pathSeparator...), name...), calledSuffix...)
	return s.has(a.keyBuf)
}

func (a *Analyzer) requireKey(array ast.Expr, key types.Type, s *scope) {
	v, ok := ast.As[ast.Variable](array)
	if !ok || !literalKey(key) {
		return
	}
	name := variableName(v, a.src.Text)
	i := s.find(name)
	if i < 0 || s.vars[i].typ.IsNil() {
		return
	}
	s.vars[i].typ = a.arena.Map(s.vars[i].typ, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindShape {
			return types.Type{}, false
		}
		return a.required(atom, key)
	})
}

func (a *Analyzer) required(shape, key types.Type) (types.Type, bool) {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	changed := false
	for item := range shape.Elems() {
		if item.Optional() && types.Equal(item.Key(), key) {
			item, changed = a.arena.ShapeItem(item.Key(), item.Value(), false), true
		}
		a.typeBuf = append(a.typeBuf, item)
	}
	if !changed {
		return types.Type{}, false
	}
	items := a.typeBuf[mark:]
	return a.arena.Shape(types.ShapeSpec{Items: items, List: shape.IsList(), Unsealed: shape.Unsealed(), RestKey: shape.Key(), RestValue: shape.Value()}), true
}
