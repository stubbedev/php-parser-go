package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

var compoundOps = [token.NumKinds]token.Kind{
	token.PlusEqual: token.Plus, token.MinusEqual: token.Minus, token.MulEqual: token.Asterisk, token.DivEqual: token.Slash,
	token.ConcatEqual: token.Dot, token.ModEqual: token.Percent, token.AndEqual: token.Ampersand, token.OrEqual: token.BitwiseOr,
	token.XorEqual: token.BitwiseXor, token.ShiftLeftEqual: token.ShiftLeft, token.ShiftRightEqual: token.ShiftRight,
	token.CoalesceEqual: token.Coalesce, token.PowEqual: token.Pow,
}

var casts = [token.NumKinds]func(*types.Arena) types.Type{
	token.IntCast:    (*types.Arena).Int,
	token.FloatCast:  (*types.Arena).Float,
	token.StringCast: func(a *types.Arena) types.Type { return a.String(0) },
	token.BoolCast:   (*types.Arena).Bool,
	token.ArrayCast: func(a *types.Arena) types.Type {
		return a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty)
	},
	token.ObjectCast: (*types.Arena).Object,
	token.UnsetCast:  (*types.Arena).Null,
	token.VoidCast:   (*types.Arena).Void,
}

func (a *Analyzer) exprs(es ast.Nodes[ast.Expr], s *scope) {
	for _, e := range es.All() {
		a.expr(e, s)
	}
}

func (a *Analyzer) expr(e ast.Expr, s *scope) types.Type {
	if e.IsNil() {
		return types.Type{}
	}
	ar := a.arena
	switch e.Kind() {
	case ast.KindLiteral:
		return codex.LiteralType(ar, ast.Narrow[ast.Literal](e), a.src.Text)
	case ast.KindInterpolatedString:
		a.exprs(ast.Narrow[ast.InterpolatedString](e).Parts(), s)
		return ar.String(0)
	case ast.KindMagicConst:
		return codex.MagicConstType(ar, ast.Narrow[ast.MagicConst](e).Token())
	case ast.KindVariable:
		return a.variable(ast.Narrow[ast.Variable](e), s)
	case ast.KindVariableVariable:
		a.expr(ast.Narrow[ast.VariableVariable](e).Name(), s)
	case ast.KindAssign:
		return a.assignExpr(ast.Narrow[ast.Assign](e), s)
	case ast.KindArray:
		return a.array(ast.Narrow[ast.Array](e), s)
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		return a.binary(b.Op(), b.Left(), b.Right(), s)
	case ast.KindUnary:
		return a.unary(ast.Narrow[ast.Unary](e), s)
	case ast.KindPostfix:
		return a.expr(ast.Narrow[ast.Postfix](e).Operand(), s)
	case ast.KindTernary:
		return a.ternary(ast.Narrow[ast.Ternary](e), s)
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](e)
		a.expr(c.Operand(), s)
		if build := casts[c.Token()]; build != nil {
			return build(ar)
		}
	case ast.KindInstanceOf:
		i := ast.Narrow[ast.InstanceOf](e)
		a.expr(i.Operand(), s)
		a.classExpr(i.Class(), s)
		return ar.Bool()
	case ast.KindIsset:
		a.quiet++
		a.exprs(ast.Narrow[ast.Isset](e).Vars(), s)
		a.quiet--
		return ar.Bool()
	case ast.KindEmpty:
		a.quiet++
		a.expr(ast.Narrow[ast.Empty](e).Operand(), s)
		a.quiet--
		return ar.Bool()
	case ast.KindInclude:
		a.expr(ast.Narrow[ast.Include](e).Operand(), s)
	case ast.KindEval:
		a.expr(ast.Narrow[ast.Eval](e).Operand(), s)
	case ast.KindExit:
		a.args(ast.Narrow[ast.Exit](e).Args(), s)
		return ar.Never()
	case ast.KindPrint:
		a.expr(ast.Narrow[ast.Print](e).Operand(), s)
		return ar.IntLit(1)
	case ast.KindClone:
		c := ast.Narrow[ast.Clone](e)
		a.args(c.Args(), s)
		return a.expr(c.Operand(), s)
	case ast.KindThrow:
		a.expr(ast.Narrow[ast.Throw](e).Operand(), s)
		return ar.Never()
	case ast.KindYield:
		y := ast.Narrow[ast.Yield](e)
		a.expr(y.Key(), s)
		a.expr(y.Value(), s)
	case ast.KindYieldFrom:
		a.expr(ast.Narrow[ast.YieldFrom](e).Operand(), s)
	case ast.KindCall:
		return a.call(ast.Narrow[ast.Call](e), s)
	case ast.KindNew:
		return a.newExpr(ast.Narrow[ast.New](e), s)
	case ast.KindMethodCall:
		return a.methodCall(ast.Narrow[ast.MethodCall](e), s)
	case ast.KindStaticCall:
		return a.staticCall(ast.Narrow[ast.StaticCall](e), s)
	case ast.KindPropertyFetch:
		return a.propertyFetch(ast.Narrow[ast.PropertyFetch](e), s)
	case ast.KindStaticPropertyFetch:
		return a.staticPropertyFetch(ast.Narrow[ast.StaticPropertyFetch](e), s)
	case ast.KindClassConstFetch:
		return a.classConstFetch(ast.Narrow[ast.ClassConstFetch](e), s)
	case ast.KindConstFetch:
		return a.constFetch(ast.Narrow[ast.ConstFetch](e))
	case ast.KindArrayDimFetch:
		return a.dimFetch(ast.Narrow[ast.ArrayDimFetch](e), s)
	case ast.KindClosure:
		return a.closure(ast.Narrow[ast.Closure](e), s)
	case ast.KindArrowFunction:
		return a.arrow(ast.Narrow[ast.ArrowFunction](e), s)
	case ast.KindMatch:
		return a.match(ast.Narrow[ast.Match](e), s)
	}
	return types.Type{}
}

func (a *Analyzer) variable(v ast.Variable, s *scope) types.Type {
	name := variableName(v, a.src.Text)
	got, ok := s.get(name)
	switch {
	case !ok && name == thisVariable:
		return types.Type{}
	case !ok:
		a.report(UndefinedVariable, v.Span(), msgUndefinedVariable, name)
		return types.Type{}
	case got.maybe:
		a.report(PossiblyUndefinedVariable, v.Span(), msgPossiblyUndefinedVariable, name)
	}
	return got.typ
}

func (a *Analyzer) assignExpr(as ast.Assign, s *scope) types.Type {
	op := as.Op()
	if op == token.Equals {
		value := a.expr(as.Value(), s)
		a.assign(as.Target(), value, s)
		return value
	}
	if op == token.CoalesceEqual {
		a.quiet++
		current := a.expr(as.Target(), s)
		a.quiet--
		value := a.arena.Union(a.without(current, types.KindNull), a.expr(as.Value(), s))
		a.assign(as.Target(), value, s)
		return value
	}
	value := a.binary(compoundOps[op], as.Target(), as.Value(), s)
	a.assign(as.Target(), value, s)
	return value
}

func (a *Analyzer) assign(target ast.Expr, value types.Type, s *scope) {
	switch target.Kind() {
	case ast.KindVariable:
		s.set(variableName(ast.Narrow[ast.Variable](target), a.src.Text), value)
	case ast.KindArray, ast.KindList:
		a.destructure(target, value, s)
	case ast.KindPropertyFetch:
		a.expr(target, s)
		if key, ok := a.pathKey(target); ok {
			s.setPath(key, value)
		}
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](target)
		v, ok := ast.As[ast.Variable](d.Array())
		if !ok {
			a.expr(target, s)
			return
		}
		name := variableName(v, a.src.Text)
		current, _ := s.get(name)
		key := a.arena.IntRange(types.Range{HasMin: true})
		if !d.Dim().IsNil() {
			key = a.arena.CastKey(a.expr(d.Dim(), s))
		}
		s.set(name, a.withElement(current.typ, key, value))
	default:
		a.expr(target, s)
	}
}

func (a *Analyzer) withElement(array, key, value types.Type) types.Type {
	ar := a.arena
	if key.IsNil() {
		key = ar.ArrayKey()
	}
	if value.IsNil() {
		value = ar.Mixed(types.MixedAny)
	}
	if array.IsNil() || array.Kind() == types.KindNull {
		return ar.Array(key, value, types.NonEmptySize)
	}
	k, v := a.keyValue(array)
	return ar.Array(ar.Union(k, key), ar.Union(v, value), types.NonEmptySize)
}

func (a *Analyzer) destructure(target ast.Expr, value types.Type, s *scope) {
	var items ast.Nodes[ast.ArrayItem]
	if arr, ok := ast.As[ast.Array](target); ok {
		items = arr.Items()
	} else {
		items = ast.Narrow[ast.List](target).Items()
	}
	_, element := a.keyValue(value)
	for i, item := range items.All() {
		if item.IsNil() {
			continue
		}
		t := element
		if value.Kind() == types.KindShape {
			key := a.arena.IntLit(int64(i))
			if !item.Key().IsNil() {
				key = a.arena.CastKey(a.expr(item.Key(), s))
			}
			if found, ok := shapeItem(value, key); ok {
				t = found
			}
		}
		a.assign(item.Value(), t, s)
	}
}

func (a *Analyzer) array(arr ast.Array, s *scope) types.Type {
	ar := a.arena
	items := make([]types.Type, 0, arr.Items().Len())
	var keys, values []types.Type
	next, shaped := int64(0), true
	for _, item := range arr.Items().All() {
		if item.IsNil() {
			continue
		}
		value := a.orMixed(a.expr(item.Value(), s))
		if item.Unpack() {
			shaped = false
			k, v := a.keyValue(value)
			keys, values = append(keys, k), append(values, v)
			continue
		}
		key := ar.IntLit(next)
		if !item.Key().IsNil() {
			key = ar.CastKey(a.expr(item.Key(), s))
		}
		if key.Kind() == types.KindIntLit {
			next = max(next, key.IntValue()+1)
		} else if key.Kind() != types.KindStringLit {
			shaped = false
		}
		keys, values = append(keys, a.orArrayKey(key)), append(values, value)
		items = append(items, ar.ShapeItem(key, value, false))
	}
	if shaped {
		return ar.Shape(types.ShapeSpec{Items: items, List: isList(items) && len(items) > 0})
	}
	size := types.MaybeEmpty
	if len(items) > 0 {
		size = types.NonEmptySize
	}
	return ar.Array(ar.Union(keys...), ar.Union(values...), size)
}

func isList(items []types.Type) bool {
	for i, item := range items {
		if item.Key().Kind() != types.KindIntLit || item.Key().IntValue() != int64(i) {
			return false
		}
	}
	return true
}

func (a *Analyzer) orMixed(t types.Type) types.Type {
	if t.IsNil() {
		return a.arena.Mixed(types.MixedAny)
	}
	return t
}

func (a *Analyzer) orArrayKey(t types.Type) types.Type {
	if t.IsNil() {
		return a.arena.ArrayKey()
	}
	return t
}

func (a *Analyzer) binary(op token.Kind, left, right ast.Expr, s *scope) types.Type {
	ar := a.arena
	switch op {
	case token.Coalesce:
		a.quiet++
		l := a.expr(left, s)
		a.quiet--
		return ar.Union(a.without(l, types.KindNull), a.expr(right, s))
	case token.BooleanAnd, token.And:
		a.expr(left, s)
		rest := s.clone()
		a.narrow(left, &rest, true)
		a.expr(right, &rest)
		return ar.Bool()
	case token.BooleanOr, token.Or:
		a.expr(left, s)
		rest := s.clone()
		a.narrow(left, &rest, false)
		a.expr(right, &rest)
		return ar.Bool()
	}
	l, r := a.expr(left, s), a.expr(right, s)
	switch op {
	case token.Dot:
		if types.Truthiness(l) == types.AlwaysTruthy || types.Truthiness(r) == types.AlwaysTruthy {
			return ar.String(types.NonEmpty)
		}
		return ar.String(0)
	case token.Plus, token.Minus, token.Asterisk, token.Pow:
		return a.arithmetic(op, l, r)
	case token.Slash:
		return ar.Union(ar.Int(), ar.Float())
	case token.Percent, token.Ampersand, token.BitwiseOr, token.BitwiseXor, token.ShiftLeft, token.ShiftRight:
		return ar.Int()
	case token.Spaceship:
		return ar.IntRange(types.Range{Min: -1, Max: 1, HasMin: true, HasMax: true})
	case token.IsEqual, token.IsNotEqual, token.IsIdentical, token.IsNotIdentical, token.LessThan, token.GreaterThan,
		token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.Xor:
		return ar.Bool()
	}
	return types.Type{}
}

func (a *Analyzer) arithmetic(op token.Kind, l, r types.Type) types.Type {
	ar := a.arena
	if isUnknown(l) || isUnknown(r) {
		return types.Type{}
	}
	if op == token.Plus && a.allOf(l, isArray) && a.allOf(r, isArray) {
		kl, vl := a.keyValue(l)
		kr, vr := a.keyValue(r)
		return ar.Array(ar.Union(kl, kr), ar.Union(vl, vr), types.MaybeEmpty)
	}
	switch {
	case a.allOf(l, isInt) && a.allOf(r, isInt):
		return ar.Int()
	case a.allOf(l, isNumber) && a.allOf(r, isNumber) && (a.anyOf(l, isFloat) || a.anyOf(r, isFloat)):
		return ar.Float()
	}
	return ar.Union(ar.Int(), ar.Float())
}

func (a *Analyzer) unary(u ast.Unary, s *scope) types.Type {
	operand := a.expr(u.Operand(), s)
	ar := a.arena
	switch u.Op() {
	case token.Bang:
		switch types.Truthiness(operand) {
		case types.AlwaysTruthy:
			return ar.False()
		case types.AlwaysFalsy:
			return ar.True()
		}
		return ar.Bool()
	case token.Minus:
		switch operand.Kind() {
		case types.KindIntLit:
			return ar.IntLit(-operand.IntValue())
		case types.KindFloatLit:
			return ar.FloatLit(-operand.FloatValue())
		}
		return a.arithmetic(token.Minus, operand, operand)
	case token.Plus:
		return a.arithmetic(token.Plus, operand, ar.IntLit(0))
	case token.Tilde:
		return ar.Int()
	}
	return operand
}

func (a *Analyzer) ternary(t ast.Ternary, s *scope) types.Type {
	cond := a.expr(t.Cond(), s)
	whenTrue, whenFalse := s.clone(), s.clone()
	a.narrow(t.Cond(), &whenTrue, true)
	a.narrow(t.Cond(), &whenFalse, false)
	then := a.without(cond, types.KindNull)
	if !t.Then().IsNil() {
		then = a.expr(t.Then(), &whenTrue)
	}
	return a.arena.Union(then, a.expr(t.Else(), &whenFalse))
}

func (a *Analyzer) match(m ast.Match, s *scope) types.Type {
	a.expr(m.Subject(), s)
	var arms []types.Type
	for _, arm := range m.Arms().All() {
		a.exprs(arm.Conds(), s)
		branch := s.clone()
		arms = append(arms, a.expr(arm.Body(), &branch))
	}
	return a.arena.Union(arms...)
}

func (a *Analyzer) dimFetch(d ast.ArrayDimFetch, s *scope) types.Type {
	array := a.expr(d.Array(), s)
	key := a.expr(d.Dim(), s)
	if array.IsNil() {
		return types.Type{}
	}
	var parts []types.Type
	for i := range array.NumAtoms() {
		atom := array.Atom(i)
		switch atom.Kind() {
		case types.KindShape:
			if found, ok := shapeItem(atom, a.arena.CastKey(key)); ok {
				parts = append(parts, found)
				continue
			}
			_, v := a.keyValue(atom)
			parts = append(parts, v)
		case types.KindArray, types.KindList, types.KindIterable:
			_, v := a.keyValue(atom)
			parts = append(parts, v)
		case types.KindString, types.KindStringLit:
			parts = append(parts, a.arena.String(0))
		default:
			return types.Type{}
		}
	}
	return a.arena.Union(parts...)
}

func shapeItem(shape, key types.Type) (types.Type, bool) {
	if key.IsNil() {
		return types.Type{}, false
	}
	for i := range shape.Len() {
		item := shape.At(i)
		if types.Equal(item.Key(), key) {
			return item.Value(), true
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) closure(c ast.Closure, s *scope) types.Type {
	var inner scope
	if this, ok := s.get(thisVariable); ok && !c.Static() {
		inner.set(thisVariable, this.typ)
	}
	for _, use := range c.Uses().All() {
		name := variableName(use.Var(), a.src.Text)
		if v, ok := s.get(name); ok {
			inner.set(name, v.typ)
		} else if !use.ByRef() {
			a.report(UndefinedVariable, use.Var().Span(), msgUndefinedVariable, name)
		}
	}
	params := a.params(c.Params(), &inner)
	returns := a.native(c.ReturnType())
	f := a.fn
	f.returns, f.name = returns, token.TextFunction
	a.body(f, c.Body(), &inner)
	return a.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: a.orMixed(returns)})
}

func (a *Analyzer) arrow(f ast.ArrowFunction, s *scope) types.Type {
	inner := s.clone()
	inner.exited = false
	params := a.params(f.Params(), &inner)
	returns := a.native(f.ReturnType())
	if returns.IsNil() {
		returns = a.expr(f.Body(), &inner)
	} else {
		a.expr(f.Body(), &inner)
	}
	return a.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: a.orMixed(returns)})
}

func (a *Analyzer) params(ps ast.Nodes[ast.Param], s *scope) []types.Type {
	out := make([]types.Type, 0, ps.Len())
	for _, p := range ps.All() {
		t := a.native(p.Type())
		name := variableName(p.Var(), a.src.Text)
		s.set(name, a.paramType(t, variadic(p)))
		out = append(out, a.arena.Param(types.ParamSpec{
			Type: a.orMixed(t), Name: name, ByRef: p.ByRef(), Variadic: p.Variadic(), Optional: !p.Default().IsNil() || p.Variadic(),
		}))
	}
	return out
}

func (a *Analyzer) native(t ast.Type) types.Type {
	if t.IsNil() {
		return types.Type{}
	}
	out, _ := codex.NativeType(a.arena, t, a.src)
	return out
}
