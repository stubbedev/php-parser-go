package analyzer

import (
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
			a.refine(v, s, func(t types.Type) types.Type { return a.without(t, types.KindNull) })
		}
	case ast.KindCall:
		a.narrowCall(ast.Narrow[ast.Call](cond), s, truthy)
	case ast.KindAssign:
		if as := ast.Narrow[ast.Assign](cond); as.Op() == token.Equals {
			a.narrow(as.Target(), s, truthy)
		}
	case ast.KindVariable, ast.KindPropertyFetch:
		want := types.AlwaysFalsy
		if !truthy {
			want = types.AlwaysTruthy
		}
		a.refine(cond, s, func(t types.Type) types.Type {
			return a.filter(t, func(atom types.Type) bool { return types.Truthiness(atom) != want })
		})
	}
}

func (a *Analyzer) refine(target ast.Expr, s *scope, change func(types.Type) types.Type) {
	if key, ok := a.pathKey(target); ok {
		a.quiet++
		current := a.expr(target, s)
		a.quiet--
		if !isUnknown(current) {
			s.setPath(key, change(current))
		}
		return
	}
	v, ok := ast.As[ast.Variable](target)
	if !ok {
		return
	}
	name := variableName(v, a.src.Text)
	current, defined := s.get(name)
	if !defined || isUnknown(current.typ) {
		return
	}
	s.put(variable{name: name, typ: change(current.typ), maybe: current.maybe})
}

func (a *Analyzer) narrowable(e ast.Expr) bool {
	_, path := a.pathKey(e)
	return path || e.Kind() == ast.KindVariable
}

func (a *Analyzer) pathKey(e ast.Expr) (string, bool) {
	p, ok := ast.As[ast.PropertyFetch](e)
	if !ok || p.Nullsafe() {
		return token.TextNone, false
	}
	v, ok := ast.As[ast.Variable](p.Object())
	if !ok {
		return token.TextNone, false
	}
	name, ok := memberName(p.Name(), a.src.Text)
	return variableName(v, a.src.Text) + pathSeparator + name, ok
}

func (a *Analyzer) narrowTo(current, target types.Type) types.Type {
	if isUnknown(current) {
		return target
	}
	kept := a.filter(current, func(atom types.Type) bool { return a.check.Contains(target, atom) })
	if kept.Kind() != types.KindNever {
		return kept
	}
	return target
}

func (a *Analyzer) narrowBinary(b ast.Binary, s *scope, truthy bool) {
	switch b.Op() {
	case token.BooleanAnd, token.And:
		if truthy {
			a.narrow(b.Left(), s, true)
			a.narrow(b.Right(), s, true)
		}
		return
	case token.BooleanOr, token.Or:
		if !truthy {
			a.narrow(b.Left(), s, false)
			a.narrow(b.Right(), s, false)
		}
		return
	case token.IsIdentical, token.IsNotIdentical:
	default:
		return
	}
	positive := (b.Op() == token.IsIdentical) == truthy
	for _, pair := range [...][2]ast.Expr{{b.Left(), b.Right()}, {b.Right(), b.Left()}} {
		if !a.narrowable(pair[0]) {
			continue
		}
		a.quiet++
		value := a.expr(pair[1], s)
		a.quiet--
		if !literal(value) {
			continue
		}
		a.refine(pair[0], s, func(t types.Type) types.Type {
			if positive {
				return a.narrowTo(t, value)
			}
			return a.filter(t, func(atom types.Type) bool { return !types.Equal(atom, value) })
		})
		return
	}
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
	a.refine(i.Operand(), s, func(t types.Type) types.Type {
		if truthy {
			return a.narrowTo(t, class)
		}
		return a.filter(t, func(atom types.Type) bool { return !a.check.Contains(class, atom) })
	})
}

func (a *Analyzer) narrowCall(c ast.Call, s *scope, truthy bool) {
	want := codex.AssertsIfFalse
	if truthy {
		want = codex.AssertsIfTrue
	}
	a.applyAssertions(c, s, want)
}

func (a *Analyzer) applyAssertions(c ast.Call, s *scope, want codex.AssertKind) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return
	}
	a.quiet++
	fn, _, found := a.function(fetch.Name())
	a.quiet--
	if !found {
		return
	}
	for assertion := range fn.Assertions() {
		if assertion.Kind() != want {
			continue
		}
		i := 0
		for p := range fn.Params() {
			if p.Name() == assertion.Target() && i < c.Args().Args().Len() {
				asserted := assertion.Type()
				a.refine(c.Args().Args().At(i).Value(), s, func(t types.Type) types.Type {
					if assertion.Negated() {
						return a.filter(t, func(atom types.Type) bool { return !a.check.Contains(asserted, atom) })
					}
					return a.narrowTo(t, asserted)
				})
			}
			i++
		}
	}
}
