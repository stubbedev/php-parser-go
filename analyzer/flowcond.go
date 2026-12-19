package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

var conditionCodes = codes(RedundantCondition, ImpossibleCondition)

const undecided = types.AlwaysFalsy + 1

func (a *Analyzer) conclude(e ast.Expr, t types.Type, mark int) (types.Type, types.Truth) {
	var truth types.Truth
	switch e.Kind() {
	case ast.KindInstanceOf:
		truth = a.instanceTruth(ast.Narrow[ast.InstanceOf](e), mark)
		a.condition(e, truth)
	case ast.KindBinary:
		truth = a.binaryTruth(ast.Narrow[ast.Binary](e), mark)
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](e)
		if u.Op() != token.Bang {
			return t, undecided
		}
		a.condition(e, a.ownTruth(u.Operand(), mark))
		truth = negate(a.sideTruth(u.Operand(), mark))
		t = a.arena.Bool()
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		truth = a.callTruth(e, mark)
		a.condition(e, truth)
	case ast.KindTernary:
		a.condition(e, a.ownTruth(ast.Narrow[ast.Ternary](e).Cond(), mark))
		return t, undecided
	case ast.KindMatch:
		a.exhaustive(ast.Narrow[ast.Match](e), mark)
		return t, undecided
	case ast.KindThrow:
		if thrown, ok := a.evaluatedType(ast.Narrow[ast.Throw](e).Operand(), mark); ok {
			a.throw(e.Span(), thrown)
		}
		return t, types.MaybeTruthy
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return t, types.MaybeTruthy
	default:
		return t, undecided
	}
	return a.truthType(t, truth), truth
}

func truthOf(t types.Type) types.Truth {
	if !settled(t) {
		return types.MaybeTruthy
	}
	return types.Truthiness(t)
}

func (a *Analyzer) truthType(t types.Type, truth types.Truth) types.Type {
	switch truth {
	case types.AlwaysTruthy:
		return a.arena.True()
	case types.AlwaysFalsy:
		return a.arena.False()
	}
	return t
}

func (a *Analyzer) condition(e ast.Expr, truth types.Truth) {
	code := ImpossibleCondition
	switch {
	case truth == types.MaybeTruthy || !a.reports(conditionCodes) || a.inTrait():
		return
	case truth == types.AlwaysTruthy:
		if e.ID() == a.flow.last {
			return
		}
		code = RedundantCondition
	}
	a.report(named(code, e.Span(), e.Span().Text(a.src.Text)))
}

func (a *Analyzer) inTrait() bool {
	return a.fn.inClass && a.fn.class.Decl().Kind() == symbols.Trait
}

func (a *Analyzer) ownTruth(e ast.Expr, mark int) types.Truth {
	if a.checked(e) {
		return types.MaybeTruthy
	}
	return a.sideTruth(e, mark)
}

func (a *Analyzer) checked(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindInstanceOf, ast.KindTernary, ast.KindIsset, ast.KindEmpty:
		return true
	case ast.KindUnary:
		return ast.Narrow[ast.Unary](e).Op() == token.Bang
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](e).Op() {
		case token.IsEqual, token.IsNotEqual, token.IsIdentical, token.IsNotIdentical, token.LessThan, token.GreaterThan,
			token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.BooleanAnd, token.BooleanOr, token.And, token.Or:
			return true
		}
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		call, ok := a.asserting[e.ID()]
		return ok && call.asserts
	}
	return false
}

func settled(t types.Type) bool {
	if t.IsNil() {
		return false
	}
	for i := range t.NumAtoms() {
		switch t.Atom(i).Kind() {
		case types.KindNone, types.KindMixed, types.KindNever, types.KindVoid, types.KindTemplate, types.KindParamRef,
			types.KindConditional, types.KindOperator, types.KindClassConst, types.KindAlias:
			return false
		}
	}
	return true
}

func (a *Analyzer) known(t types.Type) bool {
	if !settled(t) {
		return false
	}
	for i := range t.NumAtoms() {
		if atom := t.Atom(i); atom.Kind() == types.KindNamed {
			if _, ok := a.cb.Class(atom.Class()); !ok {
				return false
			}
		}
	}
	return true
}

func (a *Analyzer) exact(t types.Type) types.Type {
	if !a.anyOf(t, late) {
		return t
	}
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindNamed || atom.Late() == types.Exact {
			return types.Type{}, false
		}
		return a.withElems(atom, func(args []types.Type) types.Type { return a.arena.Named(atom.Class(), types.Exact, args...) }), true
	})
}

func late(t types.Type) bool { return t.Kind() == types.KindNamed && t.Late() != types.Exact }

func stored(e ast.Expr) bool {
	switch assigned(e).Kind() {
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return true
	}
	return false
}

func (a *Analyzer) instanceTruth(i ast.InstanceOf, mark int) types.Truth {
	operand, ok := a.evaluatedType(i.Operand(), mark)
	if !ok || !a.known(operand) || stored(i.Operand()) {
		return types.MaybeTruthy
	}
	ref, ok := codex.ClassOf(i.Class(), a.src)
	if !ok {
		return types.MaybeTruthy
	}
	if _, ok := a.cb.Class(ref.Name); !ok {
		return types.MaybeTruthy
	}
	return a.relation(operand, a.arena.Named(ref.Name, types.Exact))
}

func (a *Analyzer) relation(t, against types.Type) types.Truth {
	t = a.exact(t)
	switch {
	case a.check.Contains(against, t):
		return types.AlwaysTruthy
	case a.check.Intersect(a.arena, t, against).Kind() == types.KindNever:
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func (a *Analyzer) binaryTruth(b ast.Binary, mark int) types.Truth {
	var truth types.Truth
	switch b.Op() {
	case token.IsIdentical:
		truth = a.identity(b, mark)
		a.condition(b.Expr(), truth)
	case token.IsNotIdentical:
		truth = negate(a.identity(b, mark))
		a.condition(b.Expr(), truth)
	case token.BooleanAnd, token.And:
		truth = a.logical(b, mark, types.AlwaysFalsy)
	case token.BooleanOr, token.Or:
		truth = a.logical(b, mark, types.AlwaysTruthy)
	}
	return truth
}

func isBoolean(t types.Type) bool {
	switch t.Kind() {
	case types.KindBool, types.KindTrue, types.KindFalse:
		return true
	}
	return false
}

func negate(t types.Truth) types.Truth {
	switch t {
	case types.AlwaysTruthy:
		return types.AlwaysFalsy
	case types.AlwaysFalsy:
		return types.AlwaysTruthy
	}
	return t
}

func (a *Analyzer) identity(b ast.Binary, mark int) types.Truth {
	l, lok := a.evaluatedType(b.Left(), mark)
	r, rok := a.evaluatedType(b.Right(), mark)
	if !lok || !rok || l == r && !literal(l) || shares(l, r) || shares(r, l) ||
		stored(b.Left()) || stored(b.Right()) || a.dynamic(b.Left()) || a.dynamic(b.Right()) || !a.known(l) || !a.known(r) {
		return types.MaybeTruthy
	}
	if literal(l) && types.Equal(l, r) {
		return types.AlwaysTruthy
	}
	if a.check.Intersect(a.arena, l, r).Kind() == types.KindNever {
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func shares(t, value types.Type) bool {
	if !t.IsUnion() || !literal(value) {
		return false
	}
	for i := range t.NumAtoms() {
		if types.Equal(t.Atom(i), value) {
			return true
		}
	}
	return false
}

func (a *Analyzer) dynamic(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindConstFetch:
		var buf [foldBuffer]byte
		switch string(token.AppendLowerASCII(buf[:0], e.Span().Text(a.src.Text))) {
		case token.TextTrue, token.TextFalse, token.TextNull:
			return false
		}
		return true
	case ast.KindClassConstFetch:
		ref, ok := codex.ClassOf(ast.Narrow[ast.ClassConstFetch](e).Class(), a.src)
		return !ok || ref.Late != types.Exact
	}
	return false
}

func (a *Analyzer) logical(b ast.Binary, mark int, decisive types.Truth) types.Truth {
	left, right := a.sideTruth(b.Left(), mark), a.sideTruth(b.Right(), mark)
	var truth types.Truth
	switch {
	case left == decisive || right == decisive:
		truth = decisive
	case left != types.MaybeTruthy && right != types.MaybeTruthy:
		truth = negate(decisive)
	default:
		return types.MaybeTruthy
	}
	if b.ID() != a.flow.statement && !a.reportedSide(b.Left(), left) && !a.reportedSide(b.Right(), right) {
		a.condition(b.Expr(), truth)
	}
	return truth
}

func (a *Analyzer) sideTruth(e ast.Expr, mark int) types.Truth {
	if ev, ok := a.evaluation(e, mark); ok {
		return ev.decided()
	}
	return types.MaybeTruthy
}

func (ev evaluation) decided() types.Truth {
	if ev.truth == undecided {
		return truthOf(ev.typ)
	}
	return ev.truth
}

func (a *Analyzer) reportedSide(e ast.Expr, truth types.Truth) bool {
	return truth != types.MaybeTruthy && !a.checked(e)
}

func (a *Analyzer) callTruth(e ast.Expr, mark int) types.Truth {
	call, ok := a.asserting[e.ID()]
	if !ok || !call.asserts || !a.allOf(a.branches(call.declared.member.Type()), isBoolean) {
		return types.MaybeTruthy
	}
	site := callSiteOf(e)
	typeMark := len(a.typeBuf)
	for _, arg := range site.args.Args().All() {
		t, _ := a.evaluatedType(arg.Value(), mark)
		a.typeBuf = append(a.typeBuf, t)
	}
	argTypes := a.typeBuf[typeMark:len(a.typeBuf):len(a.typeBuf)]
	assertedMark := len(a.flow.asserted)
	truth, seen := types.AlwaysTruthy, false
	for _, target := range a.asserted(call, site, argTypes, codex.AssertsIfTrue) {
		if target.kind != codex.AssertsIfTrue || target.equality {
			continue
		}
		seen = true
		arg := argTypes[target.index]
		if !a.known(arg) || !a.narrowable(target.arg) || stored(target.arg) {
			truth = types.MaybeTruthy
			continue
		}
		relation := a.relation(arg, target.typ)
		if target.negated {
			relation = negate(relation)
		}
		if relation == types.AlwaysFalsy {
			truth = types.AlwaysFalsy
			break
		}
		if relation == types.MaybeTruthy {
			truth = types.MaybeTruthy
		}
	}
	a.flow.asserted = a.flow.asserted[:assertedMark]
	a.typeBuf = a.typeBuf[:typeMark]
	if !seen {
		return types.MaybeTruthy
	}
	return truth
}
