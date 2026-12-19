package analyzer

import (
	"math"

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
	token.ObjectCast: func(a *types.Arena) types.Type { return a.Named(classStdClass, types.Exact) },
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
	t := a.settle(e, s)
	if a.rec != nil {
		a.rec.expr(e, t)
	}
	return t
}

func (a *Analyzer) exprType(e ast.Expr, s *scope) types.Type {
	ar := a.arena
	switch e.Kind() {
	case ast.KindLiteral:
		return codex.LiteralType(ar, ast.Narrow[ast.Literal](e), a.src.Text)
	case ast.KindInterpolatedString:
		a.interpolated(ast.Narrow[ast.InterpolatedString](e).Parts(), s)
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
		return a.binary(binaryOp(b.Op()), b.Left(), b.Right(), s)
	case ast.KindUnary:
		return a.unary(ast.Narrow[ast.Unary](e), s)
	case ast.KindPostfix:
		return a.expr(ast.Narrow[ast.Postfix](e).Operand(), s)
	case ast.KindTernary:
		return a.ternary(ast.Narrow[ast.Ternary](e), s)
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](e)
		operand := a.expr(c.Operand(), s)
		if c.Token() == token.StringCast {
			a.convertsToString(operand, conversionCast, c.Span())
		}
		if build := casts[c.Token()]; build != nil {
			return build(ar)
		}
	case ast.KindInstanceOf:
		i := ast.Narrow[ast.InstanceOf](e)
		a.expr(i.Operand(), s)
		a.class(i.Class(), s)
		return ar.Bool()
	case ast.KindIsset:
		outer := a.silence(silencedByIsset)
		a.exprs(ast.Narrow[ast.Isset](e).Vars(), s)
		a.silent = outer
		return ar.Bool()
	case ast.KindEmpty:
		outer := a.silence(silencedByIsset)
		a.expr(ast.Narrow[ast.Empty](e).Operand(), s)
		a.silent = outer
		return ar.Bool()
	case ast.KindInclude:
		a.expr(ast.Narrow[ast.Include](e).Operand(), s)
	case ast.KindEval:
		a.expr(ast.Narrow[ast.Eval](e).Operand(), s)
	case ast.KindExit:
		a.args(ast.Narrow[ast.Exit](e).Args(), s)
		return ar.Never()
	case ast.KindPrint:
		p := ast.Narrow[ast.Print](e)
		a.convertsToString(a.expr(p.Operand(), s), token.Print.Text(), p.Span())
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
		key := a.expr(y.Key(), s)
		a.yielded(y, key, a.expr(y.Value(), s))
	case ast.KindYieldFrom:
		a.expr(ast.Narrow[ast.YieldFrom](e).Operand(), s)
	case ast.KindCall:
		return a.written(a.call(ast.Narrow[ast.Call](e), s), s)
	case ast.KindNew:
		return a.written(a.newExpr(ast.Narrow[ast.New](e), s), s)
	case ast.KindMethodCall:
		return a.written(a.methodCall(ast.Narrow[ast.MethodCall](e), s), s)
	case ast.KindStaticCall:
		return a.written(a.staticCall(ast.Narrow[ast.StaticCall](e), s), s)
	case ast.KindPropertyFetch:
		return a.propertyFetch(ast.Narrow[ast.PropertyFetch](e), s)
	case ast.KindStaticPropertyFetch:
		return a.staticPropertyFetch(ast.Narrow[ast.StaticPropertyFetch](e), s)
	case ast.KindClassConstFetch:
		return a.classConstFetch(ast.Narrow[ast.ClassConstFetch](e), s)
	case ast.KindConstFetch:
		return a.constFetch(ast.Narrow[ast.ConstFetch](e), s)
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

func (a *Analyzer) written(result types.Type, s *scope) types.Type {
	for _, w := range a.outs {
		s.set(w.variable, w.typ)
	}
	a.outs = a.outs[:0]
	return result
}

func (a *Analyzer) global(name string) types.Type {
	for _, e := range a.hooks.globals {
		if t, ok := e.Global(a.arena, name); ok {
			return t
		}
	}
	return a.arena.Mixed(types.MixedAny)
}

func (a *Analyzer) variable(v ast.Variable, s *scope) types.Type {
	name := variableName(v, a.src.Text)
	got, ok := s.get(name)
	switch {
	case !ok && name == thisVariable:
		return types.Type{}
	case !ok && superglobals[name]:
		return a.arena.Array(a.arena.ArrayKey(), a.arena.Mixed(types.MixedAny), types.MaybeEmpty)
	case !ok && s.extracted():
		return types.Type{}
	case !ok:
		a.report(named(UndefinedVariable, v.Span(), name))
		return types.Type{}
	case got.maybe:
		a.report(named(PossiblyUndefinedVariable, v.Span(), name))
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
		outer := a.silence(silencedByIsset)
		current := a.expr(as.Target(), s)
		a.silent = outer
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
		a.assignProperty(ast.Narrow[ast.PropertyFetch](target), value, s)
	case ast.KindStaticPropertyFetch:
		a.assignStaticProperty(ast.Narrow[ast.StaticPropertyFetch](target), value, s)
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](target)
		v, ok := ast.As[ast.Variable](d.Array())
		if !ok {
			outer := a.silence(offsetCodes)
			container := a.expr(d.Array(), s)
			key := a.expr(d.Dim(), s)
			a.silent = outer
			a.offsetWrite(d, container, key, value)
			if a.rec != nil {
				a.rec.expr(target, value)
			}
			if r, ok := root(target); ok {
				s.forget(variableName(r, a.src.Text))
			}
			return
		}
		name := variableName(v, a.src.Text)
		current, _ := s.get(name)
		if d.Dim().IsNil() {
			a.offsetWrite(d, current.typ, types.Type{}, value)
			s.set(name, a.appended(current.typ, value))
			return
		}
		key := a.expr(d.Dim(), s)
		a.offsetWrite(d, current.typ, key, value)
		s.set(name, a.withElement(current.typ, a.arena.CastKey(key), value))
	default:
		a.expr(target, s)
	}
}

func (a *Analyzer) withElement(array, key, value types.Type) types.Type {
	ar := a.arena
	if key.IsNil() {
		key = ar.Mixed(types.MixedAny)
	}
	if value.IsNil() {
		value = ar.Mixed(types.MixedAny)
	}
	if literalKey(key) && (array.IsNil() || array.Kind() == types.KindNull) {
		return a.withItem(ar.Shape(types.ShapeSpec{}), key, value)
	}
	if array.IsNil() || array.Kind() == types.KindNull {
		return ar.Array(key, value, types.NonEmptySize)
	}
	if a.allOf(array, isObject) {
		return array
	}
	if array.Kind() == types.KindShape && !array.Unsealed() && literalKey(key) {
		return a.withItem(array, key, value)
	}
	k, v := a.keyValue(array)
	return ar.Array(ar.Union(k, key), ar.Union(v, value), types.NonEmptySize)
}

func literalKey(t types.Type) bool {
	return t.Kind() == types.KindIntLit || t.Kind() == types.KindStringLit
}

func (a *Analyzer) withItem(shape, key, value types.Type) types.Type {
	items := make([]types.Type, 0, shape.Len()+1)
	replaced := false
	for i := range shape.Len() {
		item := shape.At(i)
		if types.Equal(item.Key(), key) {
			item, replaced = a.arena.ShapeItem(key, value, false), true
		}
		items = append(items, item)
	}
	if !replaced {
		items = append(items, a.arena.ShapeItem(key, value, false))
	}
	return a.arena.Shape(types.ShapeSpec{Items: items, List: isList(items)})
}

func (a *Analyzer) appended(array, value types.Type) types.Type {
	if plainArray(array) {
		return a.arena.Array(a.arena.ArrayKey(), a.arena.Mixed(types.MixedAny), types.NonEmptySize)
	}
	if array.IsNil() || array.Kind() == types.KindNull || a.allOf(array, func(t types.Type) bool { return t.IsList() }) {
		var values []types.Type
		for i := range array.NumAtoms() {
			if atom := array.Atom(i); atom.IsList() {
				_, v := a.keyValue(atom)
				values = append(values, v)
			}
		}
		return a.arena.List(a.arena.Union(append(values, a.orMixed(value))...), types.NonEmptySize)
	}
	return a.withElement(array, a.arena.IntRange(types.Range{HasMin: true}), value)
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
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	next, shaped, implicit, items := int64(0), true, true, 0
	for _, item := range arr.Items().All() {
		if item.IsNil() {
			continue
		}
		value := a.orMixed(a.expr(item.Value(), s))
		if item.Unpack() {
			shaped, implicit = false, implicit && a.allOf(value, func(t types.Type) bool { return t.IsList() })
			k, v := a.keyValue(value)
			a.typeBuf = append(a.typeBuf, types.Type{}, k, v)
			continue
		}
		key := ar.IntLit(next)
		if !item.Key().IsNil() {
			key, implicit = ar.CastKey(a.expr(item.Key(), s)), false
		}
		if key.Kind() == types.KindIntLit {
			next = max(next, key.IntValue()+1)
		} else if key.Kind() != types.KindStringLit {
			shaped = false
		}
		a.typeBuf = append(a.typeBuf, ar.ShapeItem(key, value, false), a.orMixed(key), value)
		items++
	}
	entries := len(a.typeBuf) - mark
	if shaped {
		shape := a.entryColumn(mark, entries, entryItem)
		return ar.Shape(types.ShapeSpec{Items: shape, List: isList(shape) && len(shape) > 0})
	}
	size := types.MaybeEmpty
	if items > 0 {
		size = types.NonEmptySize
	}
	if implicit {
		return ar.List(a.orMixed(ar.Union(a.entryColumn(mark, entries, entryValue)...)), size)
	}
	key := a.orMixed(ar.Union(a.entryColumn(mark, entries, entryKey)...))
	return ar.Array(key, a.orMixed(ar.Union(a.entryColumn(mark, entries, entryValue)...)), size)
}

const (
	entryItem = iota
	entryKey
	entryValue
	arrayEntry
)

func (a *Analyzer) entryColumn(mark, n, column int) []types.Type {
	end := len(a.typeBuf)
	for at := mark + column; at < mark+n; at += arrayEntry {
		a.typeBuf = append(a.typeBuf, a.typeBuf[at])
	}
	return a.typeBuf[end:]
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
		outer := a.silence(silencedByIsset)
		l := a.expr(left, s)
		a.silent = outer
		r := a.expr(right, s)
		if isUnknown(l) {
			return types.Type{}
		}
		return ar.Union(a.without(l, types.KindNull), r)
	case token.BooleanAnd, token.And:
		a.shortCircuit(left, right, true, s)
		return ar.Bool()
	case token.BooleanOr, token.Or:
		a.shortCircuit(left, right, false, s)
		return ar.Bool()
	}
	l, r := a.expr(left, s), a.expr(right, s)
	a.operands(op, l, r, ast.Span{Start: left.Span().Start, End: right.Span().End})
	switch op {
	case token.Dot:
		return ar.Concat(l, r)
	case token.Plus, token.Minus, token.Asterisk, token.Pow:
		return a.arithmetic(op, l, r)
	case token.Slash:
		return ar.Union(ar.Int(), ar.Float())
	case token.Ampersand, token.BitwiseOr, token.BitwiseXor:
		return a.bitwise(op, l, r)
	case token.Percent, token.ShiftLeft, token.ShiftRight:
		return ar.Int()
	case token.Spaceship:
		return ar.IntRange(types.Range{Min: -1, Max: 1, HasMin: true, HasMax: true})
	case token.IsEqual, token.IsNotEqual, token.IsIdentical, token.IsNotIdentical, token.LessThan, token.GreaterThan,
		token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.Xor:
		return ar.Bool()
	}
	return types.Type{}
}

func binaryOp(op token.Kind) token.Kind {
	switch op {
	case token.AmpersandFollowedByVarOrVararg, token.AmpersandNotFollowedByVarOrVararg:
		return token.Ampersand
	}
	return op
}

const maxFolded = 64

var bitwiseOps = [token.NumKinds]func(x, y int64) int64{
	token.Ampersand:  func(x, y int64) int64 { return x & y },
	token.BitwiseOr:  func(x, y int64) int64 { return x | y },
	token.BitwiseXor: func(x, y int64) int64 { return x ^ y },
}

func (a *Analyzer) bitwise(op token.Kind, l, r types.Type) types.Type {
	switch {
	case a.allOf(l, isString) && a.allOf(r, isString):
		return a.arena.String(0)
	case isUnknown(l) || isUnknown(r) || a.anyOf(l, isString) || a.anyOf(r, isString):
		return types.Type{}
	case !a.allOf(l, isIntLit) || !a.allOf(r, isIntLit) || l.NumAtoms()*r.NumAtoms() > maxFolded:
		if mask, ok := maskOf(l, r); ok && op == token.Ampersand {
			return a.arena.IntRange(types.Range{Min: 0, Max: mask, HasMin: true, HasMax: true})
		}
		return a.arena.Int()
	}
	apply := bitwiseOps[op]
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for i := range l.NumAtoms() {
		for j := range r.NumAtoms() {
			a.typeBuf = append(a.typeBuf, a.arena.IntLit(apply(l.Atom(i).IntValue(), r.Atom(j).IntValue())))
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func isIntLit(t types.Type) bool { return t.Kind() == types.KindIntLit }

func isString(t types.Type) bool {
	return t.Kind() == types.KindString || t.Kind() == types.KindStringLit
}

func maskOf(l, r types.Type) (int64, bool) {
	for _, t := range [...]types.Type{l, r} {
		if t.Kind() == types.KindIntLit && t.IntValue() >= 0 {
			return t.IntValue(), true
		}
	}
	return 0, false
}

func (a *Analyzer) shortCircuit(left, right ast.Expr, continueWhen bool, s *scope) {
	a.expr(left, s)
	rest := a.clone(s)
	a.narrow(left, rest, continueWhen)
	a.expr(right, rest)
	a.absorb(s, rest)
	a.release(rest)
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
		if op == token.Plus || op == token.Minus {
			return a.rangeSum(op, l, r)
		}
		return ar.Int()
	case a.allOf(l, isNumber) && a.allOf(r, isNumber) && (a.anyOf(l, isFloat) || a.anyOf(r, isFloat)):
		return ar.Float()
	}
	return ar.Union(ar.Int(), ar.Float())
}

func (a *Analyzer) rangeSum(op token.Kind, l, r types.Type) types.Type {
	if !bounded(l) && !bounded(r) {
		return a.arena.Int()
	}
	x, y := bounds(l), bounds(r)
	if op == token.Minus {
		y = types.Range{Min: -y.Max, HasMin: y.HasMax && y.Max != math.MinInt64, Max: -y.Min, HasMax: y.HasMin && y.Min != math.MinInt64}
	}
	sum := types.Range{HasMin: x.HasMin && y.HasMin, HasMax: x.HasMax && y.HasMax}
	if sum.HasMin {
		sum.Min, sum.HasMin = addChecked(x.Min, y.Min)
	}
	if sum.HasMax {
		sum.Max, sum.HasMax = addChecked(x.Max, y.Max)
	}
	return a.arena.IntRange(sum)
}

func bounded(t types.Type) bool {
	for i := range t.NumAtoms() {
		if r := t.Atom(i).Range(); t.Atom(i).Kind() == types.KindInt && (r.HasMin || r.HasMax) {
			return true
		}
	}
	return false
}

func bounds(t types.Type) types.Range {
	var hull types.Range
	for i := range t.NumAtoms() {
		r := t.Atom(i).Range()
		if i == 0 {
			hull = r
			continue
		}
		hull.Min, hull.HasMin = min(hull.Min, r.Min), hull.HasMin && r.HasMin
		hull.Max, hull.HasMax = max(hull.Max, r.Max), hull.HasMax && r.HasMax
	}
	return hull
}

func addChecked(x, y int64) (int64, bool) {
	sum := x + y
	return sum, (x >= 0) != (y >= 0) || (sum >= 0) == (x >= 0)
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
		if operand.Kind() == types.KindIntLit {
			return ar.IntLit(^operand.IntValue())
		}
		return ar.Int()
	}
	return operand
}

func (a *Analyzer) ternary(t ast.Ternary, s *scope) types.Type {
	cond := a.expr(t.Cond(), s)
	whenTrue, whenFalse := a.clone(s), a.clone(s)
	a.narrow(t.Cond(), whenTrue, true)
	a.narrow(t.Cond(), whenFalse, false)
	then := cond
	if !cond.IsNil() {
		then = a.check.Intersect(a.arena, cond, a.arena.Mixed(types.MixedTruthy))
	}
	if !t.Then().IsNil() {
		then = a.expr(t.Then(), whenTrue)
	}
	otherwise := a.expr(t.Else(), whenFalse)
	a.absorb(whenTrue, whenFalse)
	a.release(whenFalse)
	a.replace(s, whenTrue)
	return a.join(then, otherwise)
}

func (a *Analyzer) match(m ast.Match, s *scope) types.Type {
	conditions := a.expr(m.Subject(), s).Kind() == types.KindTrue
	rest := a.clone(s)
	mark := len(a.typeBuf)
	for _, arm := range m.Arms().All() {
		a.exprs(arm.Conds(), rest)
		branch := a.clone(rest)
		if conditions && arm.Conds().Len() == 1 {
			a.narrow(arm.Conds().At(0), branch, true)
			a.narrow(arm.Conds().At(0), rest, false)
		}
		t := a.expr(arm.Body(), branch)
		a.typeBuf = append(a.typeBuf, t)
		a.release(branch)
	}
	a.release(rest)
	t := a.arena.Union(a.typeBuf[mark:]...)
	a.typeBuf = a.typeBuf[:mark]
	return t
}

func (a *Analyzer) dimFetch(d ast.ArrayDimFetch, s *scope) types.Type {
	array := a.expr(d.Array(), s)
	key := a.expr(d.Dim(), s)
	if path, ok := a.pathOf(d.Expr()); ok {
		if i := s.find(path); i >= 0 {
			return s.vars[i].typ
		}
	}
	a.offsetRead(d, array, key)
	if array.IsNil() {
		return types.Type{}
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for i := range array.NumAtoms() {
		atom := array.Atom(i)
		switch atom.Kind() {
		case types.KindShape:
			cast := a.arena.CastKey(key)
			if found, ok := shapeItem(atom, cast); ok {
				a.typeBuf = append(a.typeBuf, found)
				continue
			}
			if literalKey(cast) && !atom.Unsealed() {
				continue
			}
			_, v := a.keyValue(atom)
			a.typeBuf = append(a.typeBuf, v)
		case types.KindArray, types.KindList, types.KindIterable:
			_, v := a.keyValue(atom)
			a.typeBuf = append(a.typeBuf, v)
		case types.KindString, types.KindStringLit:
			a.typeBuf = append(a.typeBuf, a.arena.String(0))
		case types.KindNamed:
			t, ok := a.offsetCall(atom, methodOffsetGet, d, key, types.Type{})
			if !ok {
				return types.Type{}
			}
			a.typeBuf = append(a.typeBuf, t)
		default:
			return types.Type{}
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

var offsetCallCodes = codes(InvalidArgument, PossiblyInvalidArgument, TooFewArguments, TooManyArguments)

func (a *Analyzer) offsetCall(object types.Type, method string, d ast.ArrayDimFetch, key, value types.Type) (types.Type, bool) {
	k, ok := a.cb.Class(object.Class())
	if !ok || !k.Extends(classArrayAccess) {
		return types.Type{}, false
	}
	look, ok := k.Method(method)
	if !ok {
		return types.Type{}, false
	}
	if key.IsNil() {
		key = a.arena.Null()
	}
	keySpan := d.Span()
	if !d.Dim().IsNil() {
		keySpan = d.Dim().Span()
	}
	mark := len(a.argBuf)
	a.argBuf = append(a.argBuf, argument{typ: key, span: keySpan})
	if !value.IsNil() {
		a.argBuf = append(a.argBuf, argument{typ: value, span: d.Span()})
	}
	args := a.argBuf[mark:len(a.argBuf):len(a.argBuf)]
	defer a.dropArguments(args)
	outer := a.silence(offsetCallCodes)
	defer func() { a.silent = outer }()
	return a.callLookup(MethodCall, k, look, object, args, d.Span()), true
}

func (a *Analyzer) offsetWrite(d ast.ArrayDimFetch, container, key, value types.Type) {
	for i := range container.NumAtoms() {
		if atom := container.Atom(i); atom.Kind() == types.KindNamed {
			a.offsetCall(atom, methodOffsetSet, d, key, value)
		}
	}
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

func (a *Analyzer) takeThis(s *scope) (types.Type, bool) {
	bound := a.closureThis
	a.closureThis = types.Type{}
	if !bound.IsNil() {
		return bound, true
	}
	this, ok := s.get(thisVariable)
	return this.typ, ok
}

func (a *Analyzer) closure(c ast.Closure, s *scope) types.Type {
	this, bound := a.takeThis(s)
	inner := a.fresh()
	if bound && !c.Static() {
		inner.set(thisVariable, this)
	}
	for _, use := range c.Uses().All() {
		name := variableName(use.Var(), a.src.Text)
		v, ok := s.get(name)
		switch {
		case use.ByRef():
			inner.set(name, types.Type{})
		case ok:
			inner.set(name, v.typ)
		default:
			a.report(named(UndefinedVariable, use.Var().Span(), name))
		}
	}
	for _, use := range c.Uses().All() {
		if use.ByRef() {
			s.set(variableName(use.Var(), a.src.Text), types.Type{})
		}
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	params := a.signature(c.Params(), inner)
	returns := a.native(c.ReturnType())
	f := a.fn
	f.returns, f.subject = returns, subject{name: token.TextFunction}
	a.body(f, c.Body(), inner)
	a.release(inner)
	return a.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: a.orMixed(a.inferred(returns))})
}

func (a *Analyzer) arrow(f ast.ArrowFunction, s *scope) types.Type {
	this, bound := a.takeThis(s)
	inner := a.clone(s)
	inner.exited = false
	if bound && !f.Static() {
		inner.set(thisVariable, this)
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	params := a.signature(f.Params(), inner)
	returns := a.native(f.ReturnType())
	if returns.IsNil() {
		returns = a.expr(f.Body(), inner)
	} else {
		a.expr(f.Body(), inner)
	}
	a.release(inner)
	return a.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: a.orMixed(returns)})
}

func (a *Analyzer) signature(ps ast.Nodes[ast.Param], s *scope) []types.Type {
	mark := len(a.typeBuf)
	for _, p := range ps.All() {
		t := a.native(p.Type())
		name := variableName(p.Var(), a.src.Text)
		s.set(name, a.paramType(t, variadic(p)))
		a.typeBuf = append(a.typeBuf, a.arena.Param(types.ParamSpec{
			Type: a.orMixed(t), Name: name, ByRef: p.ByRef(), Variadic: p.Variadic(), Optional: !p.Default().IsNil() || p.Variadic(),
		}))
	}
	return a.typeBuf[mark:len(a.typeBuf):len(a.typeBuf)]
}

func (a *Analyzer) native(t ast.Type) types.Type {
	if t.IsNil() {
		return types.Type{}
	}
	out, _ := codex.NativeType(a.arena, t, a.src)
	return out
}
