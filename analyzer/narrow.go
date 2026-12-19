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
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		a.narrowCall(cond, s, truthy)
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
		if changed := change(current); !changed.IsNil() {
			s.setPath(key, changed)
		}
		return
	}
	v, ok := ast.As[ast.Variable](target)
	if !ok {
		return
	}
	name := variableName(v, a.src.Text)
	current, defined := s.get(name)
	if !defined {
		return
	}
	if changed := change(current.typ); !changed.IsNil() {
		s.put(variable{name: name, typ: changed, maybe: current.maybe})
	}
}

func assigned(e ast.Expr) ast.Expr {
	if as, ok := ast.As[ast.Assign](e); ok && as.Op() == token.Equals {
		return as.Target()
	}
	return e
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
		a.refine(pair[0], s, func(t types.Type) types.Type {
			if positive {
				return a.narrowTo(t, value)
			}
			return a.filter(t, func(atom types.Type) bool { return !types.Equal(atom, value) })
		})
		return
	}
}

func (a *Analyzer) bothRan(b ast.Binary, s *scope, truthy bool) {
	a.narrow(b.Left(), s, truthy)
	a.quiet++
	a.expr(b.Right(), s)
	a.quiet--
	a.narrow(b.Right(), s, truthy)
}

func (a *Analyzer) eitherFailed(b ast.Binary, s *scope, truthy bool) {
	short := s.clone()
	a.narrow(b.Left(), &short, truthy)
	both := s.clone()
	a.bothRan(b, &both, truthy)
	a.narrow(b.Left(), &both, !truthy)
	a.narrow(b.Right(), &both, truthy)
	*s = merge(a.arena, short, both)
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

func (a *Analyzer) narrowCall(c ast.Expr, s *scope, truthy bool) {
	want := codex.AssertsIfFalse
	if truthy {
		want = codex.AssertsIfTrue
	}
	a.applyAssertions(c, s, want)
}

type asserting struct {
	member codex.Member
	params []parameter
	args   ast.ArgList
}

func (a *Analyzer) asserting(e ast.Expr, s *scope) (asserting, bool) {
	a.quiet++
	defer func() { a.quiet-- }()
	switch e.Kind() {
	case ast.KindCall:
		c := ast.Narrow[ast.Call](e)
		fetch, ok := ast.As[ast.ConstFetch](c.Callee())
		if !ok {
			return asserting{}, false
		}
		fn, _, found := a.function(fetch.Name())
		if !found {
			return asserting{}, false
		}
		var params []parameter
		for p := range fn.Params() {
			params = append(params, parameter{name: p.Name(), typ: p.Type(), flags: p.Flags()})
		}
		return asserting{fn, params, c.Args()}, true
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](e)
		name, ok := memberName(m.Name(), a.src.Text)
		if !ok {
			return asserting{}, false
		}
		probe := s.clone()
		return a.methodAsserting(a.receivers(a.expr(m.Object(), &probe)), name, m.Args())
	case ast.KindStaticCall:
		c := ast.Narrow[ast.StaticCall](e)
		ref, ok := codex.ClassOf(c.Class(), a.src)
		name, named := memberName(c.Name(), a.src.Text)
		if !ok || !named {
			return asserting{}, false
		}
		return a.methodAsserting([]types.Type{a.arena.Named(ref.Name, types.Exact)}, name, c.Args())
	}
	return asserting{}, false
}

func (a *Analyzer) methodAsserting(receivers []types.Type, name string, args ast.ArgList) (asserting, bool) {
	for _, r := range receivers {
		if r.Kind() != types.KindNamed {
			continue
		}
		if k, ok := a.cb.Class(r.Class()); ok {
			if look, ok := k.Method(name); ok {
				return asserting{look.Member(), a.lookupParams(look), args}, true
			}
		}
	}
	return asserting{}, false
}

func (a *Analyzer) applyAssertions(e ast.Expr, s *scope, want codex.AssertKind) {
	call, ok := a.asserting(e, s)
	if !ok {
		return
	}
	var binds []bound
	probe := s.clone()
	a.quiet++
	for i, arg := range call.args.Args().All() {
		name := token.TextNone
		if !arg.Name().IsNil() {
			name = arg.Name().Span().Text(a.src.Text)
		}
		if p, ok := (callee{params: call.params}).paramFor(i, name); ok {
			a.infer(p.typ, a.expr(arg.Value(), &probe), &binds)
		}
	}
	a.quiet--
	for assertion := range call.member.Assertions() {
		if assertion.Kind() != want {
			continue
		}
		for i, p := range call.params {
			if p.name != assertion.Target() || i >= call.args.Args().Len() {
				continue
			}
			asserted := a.cb.Expand(a.arena, a.bind(assertion.Type(), binds, callee{}))
			negated := assertion.Negated()
			a.refine(call.args.Args().At(i).Value(), s, func(t types.Type) types.Type {
				if negated {
					return a.filter(t, func(atom types.Type) bool { return !a.check.Contains(asserted, atom) })
				}
				return a.narrowTo(t, asserted)
			})
		}
	}
}
