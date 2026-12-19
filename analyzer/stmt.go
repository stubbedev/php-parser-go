package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

func (a *Analyzer) stmt(st ast.Stmt, s *scope) {
	if st.IsNil() || a.declaration(st.Node()) || s.exited {
		return
	}
	if a.rec != nil {
		a.rec.stmt(st, s)
	}
	mark := len(a.declared)
	a.declared = a.inlineVars(st, a.declared)
	for _, v := range a.declared[mark:] {
		s.set(v.variable, v.typ)
	}
	evaluated := len(a.flow.evaluated)
	a.dispatch(st, s)
	a.flow.evaluated = a.flow.evaluated[:evaluated]
	for _, v := range a.declared[mark:] {
		if current, ok := s.get(v.variable); ok && !isUnknown(current.typ) {
			s.set(v.variable, v.typ)
		}
	}
	a.declared = a.declared[:mark]
}

func (a *Analyzer) dispatch(st ast.Stmt, s *scope) {
	a.flow.statement = 0
	switch st.Kind() {
	case ast.KindExprStmt:
		e := ast.Narrow[ast.ExprStmt](st).Expr()
		a.flow.statement = e.ID()
		if t := a.expr(e, s); t.Kind() == types.KindNever && ends(e) {
			s.exited = true
		}
		a.applyAssertions(e, s, codex.Asserts)
		if name, args, ok := a.calledFunction(e); ok && name == functionAssert && args.Args().Len() > 0 {
			a.narrow(args.Args().At(0).Value(), s, true)
		}
	case ast.KindEcho:
		for _, e := range ast.Narrow[ast.Echo](st).Exprs().All() {
			a.echoed(e, s)
		}
	case ast.KindBlock:
		a.block(ast.Narrow[ast.Block](st).Stmts(), s)
	case ast.KindNamespace:
		a.block(ast.Narrow[ast.Namespace](st).Stmts(), s)
	case ast.KindDeclare:
		a.stmt(ast.Narrow[ast.Declare](st).Body(), s)
	case ast.KindIf:
		a.ifStmt(ast.Narrow[ast.If](st), s)
	case ast.KindWhile, ast.KindDoWhile, ast.KindFor, ast.KindForeach:
		a.loop(st, s)
	case ast.KindSwitch:
		a.switchStmt(ast.Narrow[ast.Switch](st), s)
	case ast.KindTry:
		a.try(ast.Narrow[ast.Try](st), s)
	case ast.KindReturn:
		a.returnStmt(ast.Narrow[ast.Return](st), s)
	case ast.KindBreak:
		a.jump(st.Kind(), ast.Narrow[ast.Break](st).Levels(), s)
	case ast.KindContinue:
		a.jump(st.Kind(), ast.Narrow[ast.Continue](st).Levels(), s)
	case ast.KindGlobal:
		for _, v := range ast.Narrow[ast.Global](st).Vars().All() {
			if variable, ok := ast.As[ast.Variable](v); ok {
				name := variableName(variable, a.src.Text)
				s.set(name, a.global(name))
			}
		}
	case ast.KindStatic:
		for _, v := range ast.Narrow[ast.Static](st).Vars().All() {
			if !v.Default().IsNil() {
				a.expr(v.Default(), s)
			}
			s.set(variableName(v.Var(), a.src.Text), a.arena.Mixed(types.MixedAny))
		}
	case ast.KindUnset:
		for _, v := range ast.Narrow[ast.Unset](st).Vars().All() {
			if variable, ok := ast.As[ast.Variable](v); ok {
				s.unset(variableName(variable, a.src.Text))
				continue
			}
			a.unsetOffset(v, s)
		}
	}
}

func (a *Analyzer) ifStmt(i ast.If, s *scope) {
	last := a.flow.last
	rest := a.clone(s)
	then := a.branch(i.Cond(), rest)
	a.stmt(i.Then(), then)
	n := i.ElseIfs().Len()
	elseLast := i.Else().IsNil() || throwsOnly(i.Else())
	for k, elseIf := range i.ElseIfs().All() {
		a.flow.last = last
		if k == n-1 && elseLast {
			a.flow.last = elseIf.Cond().ID()
		}
		branch := a.branch(elseIf.Cond(), rest)
		a.stmt(elseIf.Body(), branch)
		a.absorb(then, branch)
		a.release(branch)
	}
	a.stmt(i.Else(), rest)
	mark := len(a.learned)
	if subject, truthy, ok := a.subjectOf(i.Cond()); ok && n == 0 && !a.assigns(i.Then(), subject) && !a.assigns(i.Else(), subject) {
		a.learned = learn(a.learned, subject, truthy, then, rest)
		a.learned = learn(a.learned, subject, !truthy, rest, then)
	}
	a.absorb(then, rest)
	a.release(rest)
	a.replace(s, then)
	s.facts = append(s.facts, a.learned[mark:]...)
	a.learned = a.learned[:mark]
}

func (a *Analyzer) subjectOf(cond ast.Expr) (string, bool, bool) {
	truthy := true
	for {
		u, ok := ast.As[ast.Unary](cond)
		if !ok || u.Op() != token.Bang {
			break
		}
		cond, truthy = u.Operand(), !truthy
	}
	v, ok := ast.As[ast.Variable](cond)
	if !ok {
		return token.TextNone, false, false
	}
	name := variableName(v, a.src.Text)
	return name, truthy, name != thisVariable
}

func (a *Analyzer) assigns(st ast.Stmt, name string) bool {
	if st.IsNil() {
		return false
	}
	found := false
	ast.Walk(st.Node(), func(n ast.Node) bool {
		if found {
			return false
		}
		switch n.Kind() {
		case ast.KindAssign:
			v, ok := ast.As[ast.Variable](ast.Narrow[ast.Assign](n).Target())
			found = ok && variableName(v, a.src.Text) == name
		case ast.KindUnset, ast.KindList:
			found = true
		}
		return !found
	})
	return found
}

func (a *Analyzer) branch(cond ast.Expr, s *scope) *scope {
	if s.exited {
		return a.clone(s)
	}
	a.expr(cond, s)
	truth := a.truthAfter(cond)
	if !a.checked(cond) {
		a.condition(cond, truth)
	}
	then := a.clone(s)
	a.narrow(cond, then, true)
	a.narrow(cond, s, false)
	switch truth {
	case types.AlwaysTruthy:
		s.exited = true
	case types.AlwaysFalsy:
		then.exited = true
	}
	return then
}

func throwsOnly(st ast.Stmt) bool {
	b, ok := ast.As[ast.Block](st)
	if !ok {
		return throws(st)
	}
	return b.Stmts().Len() == 1 && throws(b.Stmts().At(0))
}

func (a *Analyzer) switchStmt(sw ast.Switch, s *scope) {
	conditions := a.expr(sw.Subject(), s).Kind() == types.KindTrue
	a.exits = append(a.exits, exit{})
	rest := a.clone(s)
	rest.exited = false
	after := a.fresh()
	after.exited = true
	hasDefault := false
	for _, c := range sw.Cases().All() {
		if !c.Cond().IsNil() {
			a.expr(c.Cond(), rest)
		}
		branch := a.clone(rest)
		switch {
		case c.Cond().IsNil():
			hasDefault = true
		case conditions:
			a.narrow(c.Cond(), branch, true)
			a.narrow(c.Cond(), rest, false)
		}
		a.absorb(branch, after)
		a.block(c.Stmts(), branch)
		a.replace(after, branch)
	}
	if !hasDefault {
		a.absorb(after, rest)
	}
	a.release(rest)
	a.replace(s, after)
	a.leave(s)
}

func (a *Analyzer) try(t ast.Try, s *scope) {
	catching := a.enterTry(t)
	body := a.clone(s)
	a.block(t.Body().Stmts(), body)
	states := body
	if catching {
		states = a.leaveTry()
	}
	after := a.clone(body)
	finally := !t.Finally().IsNil()
	var final *scope
	if finally {
		final = a.clone(s)
		final.exited = false
		a.absorbLive(final, body)
		a.absorb(final, states)
	}
	for _, c := range t.Catches().All() {
		branch := a.thrownFrom(s, body, states)
		if !c.Var().IsNil() {
			branch.set(variableName(c.Var(), a.src.Text), a.caught(c))
		}
		a.block(c.Body().Stmts(), branch)
		a.absorb(after, branch)
		if finally {
			a.absorbLive(final, branch)
		}
		a.release(branch)
	}
	if catching {
		a.release(states)
	}
	a.release(body)
	if finally {
		a.block(t.Finally().Stmts(), final)
		exited := final.exited
		a.release(final)
		a.quiet++
		a.block(t.Finally().Stmts(), after)
		a.quiet--
		after.exited = after.exited || exited
	}
	a.replace(s, after)
}

func (a *Analyzer) thrownFrom(entry, body, states *scope) *scope {
	if states != body && !states.exited {
		return a.clone(states)
	}
	branch := a.clone(entry)
	branch.exited = false
	a.absorb(branch, body)
	branch.exited = false
	return branch
}

func (a *Analyzer) caught(c ast.Catch) types.Type {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for _, name := range c.Types().All() {
		if class, ok := a.className(name); ok {
			a.typeBuf = append(a.typeBuf, a.arena.Named(class, types.Exact))
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func (a *Analyzer) returnStmt(r ast.Return, s *scope) {
	if r.Value().IsNil() {
		a.flow.returned = append(a.flow.returned, a.arena.Void())
		s.exited = true
		return
	}
	t := a.expr(r.Value(), s)
	a.flow.returned = append(a.flow.returned, t)
	s.exited = true
	if a.fn.returns.IsNil() || !a.reports(returnCodes) || a.generator() {
		return
	}
	declared := a.declaredReturn()
	issue := Issue{Span: r.Span(), subject: a.fn.subject, types: [2]types.Type{t, declared}}
	switch a.accepts(declared, t) {
	case acceptsNone:
		issue.Code = InvalidReturnStatement
	case acceptsSome:
		issue.Code = PossiblyInvalidReturnStatement
	default:
		return
	}
	a.report(issue)
}

func (a *Analyzer) declaredReturn() types.Type {
	if a.fn.declared.IsNil() {
		a.fn.declared = a.expand(a.branches(a.fn.returns))
	}
	return a.fn.declared
}

func (a *Analyzer) branches(t types.Type) types.Type {
	return a.arena.Map(t, a.conditionalBranches)
}

func (a *Analyzer) conditionalBranches(atom types.Type) (types.Type, bool) {
	if atom.Kind() != types.KindConditional {
		return types.Type{}, false
	}
	return a.arena.Union(a.branches(atom.Then()), a.branches(atom.Else())), true
}

func ends(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindThrow, ast.KindExit, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		return true
	}
	return false
}
