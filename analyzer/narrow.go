package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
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
		return a.check.Subtract(a.arena, a.splitIterables(t), r.removed, &a.cases)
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
	if t := a.check.Intersect(a.arena, a.splitIterables(current), target); t.Kind() != types.KindNever {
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
	default:
		return
	}
	positive := (b.Op() == token.IsIdentical) == truthy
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
	a.bothRan(b, both, truthy)
	a.narrow(b.Left(), both, !truthy)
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
	}
	a.applyAssertions(c, s, want)
}
