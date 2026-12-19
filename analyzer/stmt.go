package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

func (a *Analyzer) block(stmts ast.Nodes[ast.Stmt], s *scope) {
	for _, st := range stmts.All() {
		a.stmt(st, s)
	}
}

func (a *Analyzer) stmt(st ast.Stmt, s *scope) {
	if st.IsNil() || a.declaration(st.Node()) {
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
	a.dispatch(st, s)
	for _, v := range a.declared[mark:] {
		if current, ok := s.get(v.variable); ok && !isUnknown(current.typ) {
			s.set(v.variable, v.typ)
		}
	}
	a.declared = a.declared[:mark]
}

func (a *Analyzer) dispatch(st ast.Stmt, s *scope) {
	switch st.Kind() {
	case ast.KindExprStmt:
		e := ast.Narrow[ast.ExprStmt](st).Expr()
		if t := a.expr(e, s); t.Kind() == types.KindNever && ends(e) {
			s.exited = true
		}
		a.applyAssertions(e, s, codex.Asserts)
		if name, args, ok := a.calledFunction(e); ok && name == functionAssert && args.Args().Len() > 0 {
			a.narrow(args.Args().At(0).Value(), s, true)
		}
	case ast.KindEcho:
		for _, e := range ast.Narrow[ast.Echo](st).Exprs().All() {
			a.expr(e, s)
		}
	case ast.KindBlock:
		a.block(ast.Narrow[ast.Block](st).Stmts(), s)
	case ast.KindNamespace:
		a.block(ast.Narrow[ast.Namespace](st).Stmts(), s)
	case ast.KindDeclare:
		a.stmt(ast.Narrow[ast.Declare](st).Body(), s)
	case ast.KindIf:
		a.ifStmt(ast.Narrow[ast.If](st), s)
	case ast.KindWhile:
		w := ast.Narrow[ast.While](st)
		a.expr(w.Cond(), s)
		a.loop(s, w.Cond(), func(body *scope) {
			a.narrow(w.Cond(), body, true)
			a.stmt(w.Body(), body)
			a.expr(w.Cond(), body)
		})
	case ast.KindDoWhile:
		a.doWhile(ast.Narrow[ast.DoWhile](st), s)
	case ast.KindFor:
		a.forStmt(ast.Narrow[ast.For](st), s)
	case ast.KindForeach:
		a.foreach(ast.Narrow[ast.Foreach](st), s)
	case ast.KindSwitch:
		a.switchStmt(ast.Narrow[ast.Switch](st), s)
	case ast.KindTry:
		a.try(ast.Narrow[ast.Try](st), s)
	case ast.KindReturn:
		a.returnStmt(ast.Narrow[ast.Return](st), s)
	case ast.KindBreak:
		a.jump(ast.Narrow[ast.Break](st).Levels(), s)
	case ast.KindContinue:
		a.jump(ast.Narrow[ast.Continue](st).Levels(), s)
	case ast.KindGlobal:
		for _, v := range ast.Narrow[ast.Global](st).Vars().All() {
			if variable, ok := ast.As[ast.Variable](v); ok {
				s.set(variableName(variable, a.src.Text), a.arena.Mixed(types.MixedAny))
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
			a.expr(v, s)
		}
	}
}

func (a *Analyzer) ifStmt(i ast.If, s *scope) {
	a.expr(i.Cond(), s)
	then := a.clone(s)
	a.narrow(i.Cond(), then, true)
	a.stmt(i.Then(), then)
	rest := a.clone(s)
	a.narrow(i.Cond(), rest, false)
	for _, elseIf := range i.ElseIfs().All() {
		a.expr(elseIf.Cond(), rest)
		branch := a.clone(rest)
		a.narrow(elseIf.Cond(), branch, true)
		a.stmt(elseIf.Body(), branch)
		a.absorb(then, branch)
		a.release(branch)
		a.narrow(elseIf.Cond(), rest, false)
	}
	a.stmt(i.Else(), rest)
	a.absorb(then, rest)
	a.release(rest)
	a.replace(s, then)
}

func (a *Analyzer) loop(s *scope, cond ast.Expr, run func(*scope)) {
	widened := a.iterations(s, run)
	a.absorb(s, widened)
	a.release(widened)
	if !cond.IsNil() {
		a.quiet++
		a.narrow(cond, s, false)
		a.quiet--
	}
	a.leave(s)
}

func (a *Analyzer) doWhile(d ast.DoWhile, s *scope) {
	a.exits = append(a.exits, exit{})
	first := a.clone(s)
	a.quiet++
	a.stmt(d.Body(), first)
	a.expr(d.Cond(), first)
	a.narrow(d.Cond(), first, true)
	a.quiet--
	first.exited = false
	widened := a.clone(s)
	a.absorb(widened, first)
	a.release(first)
	widened.exited = false
	a.stmt(d.Body(), widened)
	a.expr(d.Cond(), widened)
	a.quiet++
	a.narrow(d.Cond(), widened, false)
	a.quiet--
	a.replace(s, widened)
	a.leave(s)
}

func (a *Analyzer) iterations(s *scope, run func(*scope)) *scope {
	a.exits = append(a.exits, exit{})
	first := a.clone(s)
	a.quiet++
	run(first)
	a.quiet--
	first.exited = false
	widened := a.clone(s)
	a.absorb(widened, first)
	a.release(first)
	widened.exited = false
	run(widened)
	return widened
}

type exit struct {
	scope *scope
}

func (a *Analyzer) leave(s *scope) {
	if e := a.exits[len(a.exits)-1]; e.scope != nil {
		a.absorb(s, e.scope)
		a.release(e.scope)
	}
	a.exits = a.exits[:len(a.exits)-1]
}

func (a *Analyzer) jump(levels ast.Expr, s *scope) {
	depth := 1
	if !levels.IsNil() {
		if l := a.expr(levels, s); l.Kind() == types.KindIntLit {
			depth = int(l.IntValue())
		}
	}
	if i := len(a.exits) - depth; i >= a.fn.exits && depth > 0 {
		e := &a.exits[i]
		switch {
		case e.scope != nil:
			a.absorb(e.scope, s)
		case !s.exited:
			e.scope = a.clone(s)
		}
	}
	s.exited = true
}

func (a *Analyzer) forStmt(f ast.For, s *scope) {
	a.exprs(f.Init(), s)
	a.exprs(f.Cond(), s)
	var cond ast.Expr
	if n := f.Cond().Len(); n > 0 {
		cond = f.Cond().At(n - 1)
	}
	a.loop(s, cond, func(body *scope) {
		for _, e := range f.Cond().All() {
			a.narrow(e, body, true)
		}
		a.stmt(f.Body(), body)
		a.exprs(f.Loop(), body)
	})
}

func (a *Analyzer) foreach(f ast.Foreach, s *scope) {
	key, value := a.iterate(a.expr(f.Subject(), s))
	a.loop(s, ast.Expr{}, func(body *scope) {
		if !f.Key().IsNil() {
			a.assign(f.Key(), key, body)
		}
		a.assign(f.Value(), value, body)
		a.stmt(f.Body(), body)
	})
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
	body := a.clone(s)
	a.block(t.Body().Stmts(), body)
	after := a.clone(body)
	finally := !t.Finally().IsNil()
	var final *scope
	if finally {
		final = a.clone(s)
		final.exited = false
		a.absorbLive(final, body)
	}
	for _, c := range t.Catches().All() {
		branch := a.clone(s)
		branch.exited = false
		a.absorb(branch, body)
		branch.exited = false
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
		s.exited = true
		return
	}
	t := a.expr(r.Value(), s)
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
