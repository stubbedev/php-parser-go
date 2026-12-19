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
	declared := a.inlineVars(st)
	for _, v := range declared {
		s.set(v.variable, v.typ)
	}
	defer func() {
		for _, v := range declared {
			if current, ok := s.get(v.variable); ok && !isUnknown(current.typ) {
				s.set(v.variable, v.typ)
			}
		}
	}()
	switch st.Kind() {
	case ast.KindExprStmt:
		e := ast.Narrow[ast.ExprStmt](st).Expr()
		if t := a.expr(e, s); t.Kind() == types.KindNever && ends(e) {
			s.exited = true
		}
		a.applyAssertions(e, s, codex.Asserts)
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
		a.loop(s, func(body *scope) {
			a.narrow(w.Cond(), body, true)
			a.stmt(w.Body(), body)
			a.expr(w.Cond(), body)
		})
	case ast.KindDoWhile:
		d := ast.Narrow[ast.DoWhile](st)
		a.loop(s, func(body *scope) {
			a.stmt(d.Body(), body)
			a.expr(d.Cond(), body)
		})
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
	then := s.clone()
	a.narrow(i.Cond(), &then, true)
	a.stmt(i.Then(), &then)
	rest := s.clone()
	a.narrow(i.Cond(), &rest, false)
	branches := []scope{then}
	for _, elseIf := range i.ElseIfs().All() {
		a.expr(elseIf.Cond(), &rest)
		branch := rest.clone()
		a.narrow(elseIf.Cond(), &branch, true)
		a.stmt(elseIf.Body(), &branch)
		branches = append(branches, branch)
		a.narrow(elseIf.Cond(), &rest, false)
	}
	a.stmt(i.Else(), &rest)
	*s = merge(a.arena, append(branches, rest)...)
}

func (a *Analyzer) loop(s *scope, run func(*scope)) {
	first := s.clone()
	a.quiet++
	run(&first)
	a.quiet--
	first.exited = false
	widened := merge(a.arena, *s, first)
	widened.exited = false
	run(&widened)
	widened.exited = false
	*s = merge(a.arena, *s, widened)
}

func (a *Analyzer) forStmt(f ast.For, s *scope) {
	for _, e := range f.Init().All() {
		a.expr(e, s)
	}
	for _, e := range f.Cond().All() {
		a.expr(e, s)
	}
	a.loop(s, func(body *scope) {
		for _, e := range f.Cond().All() {
			a.narrow(e, body, true)
		}
		a.stmt(f.Body(), body)
		for _, e := range f.Loop().All() {
			a.expr(e, body)
		}
	})
}

func (a *Analyzer) foreach(f ast.Foreach, s *scope) {
	key, value := a.iterate(a.expr(f.Subject(), s))
	a.loop(s, func(body *scope) {
		if !f.Key().IsNil() {
			a.assign(f.Key(), key, body)
		}
		a.assign(f.Value(), value, body)
		a.stmt(f.Body(), body)
	})
}

func (a *Analyzer) switchStmt(sw ast.Switch, s *scope) {
	a.expr(sw.Subject(), s)
	var branches []scope
	hasDefault := false
	for _, c := range sw.Cases().All() {
		branch := s.clone()
		if c.Cond().IsNil() {
			hasDefault = true
		} else {
			a.expr(c.Cond(), &branch)
		}
		a.block(c.Stmts(), &branch)
		branch.exited = false
		branches = append(branches, branch)
	}
	if !hasDefault {
		branches = append(branches, s.clone())
	}
	*s = merge(a.arena, branches...)
}

func (a *Analyzer) try(t ast.Try, s *scope) {
	body := s.clone()
	a.block(t.Body().Stmts(), &body)
	branches := []scope{body}
	for _, c := range t.Catches().All() {
		before := s.clone()
		before.exited = false
		branch := merge(a.arena, before, body)
		branch.exited = false
		caught := make([]types.Type, 0, c.Types().Len())
		for _, name := range c.Types().All() {
			if class, ok := a.className(name); ok {
				caught = append(caught, a.arena.Named(class, types.Exact))
			}
		}
		if !c.Var().IsNil() {
			branch.set(variableName(c.Var(), a.src.Text), a.arena.Union(caught...))
		}
		a.block(c.Body().Stmts(), &branch)
		branches = append(branches, branch)
	}
	after := merge(a.arena, branches...)
	if t.Finally().IsNil() {
		*s = after
		return
	}
	incoming := make([]scope, 0, len(branches)+1)
	for _, b := range append(branches, s.clone()) {
		b.exited = false
		incoming = append(incoming, b)
	}
	final := merge(a.arena, incoming...)
	a.block(t.Finally().Stmts(), &final)
	final.exited = final.exited || after.exited
	*s = final
}

func (a *Analyzer) returnStmt(r ast.Return, s *scope) {
	t := a.arena.Void()
	if !r.Value().IsNil() {
		t = a.expr(r.Value(), s)
	}
	s.exited = true
	if a.fn.generator || a.fn.returns.IsNil() {
		return
	}
	declared := a.cb.Expand(a.arena, a.branches(a.fn.returns))
	if declared.Kind() == types.KindVoid && r.Value().IsNil() {
		return
	}
	switch a.accepts(declared, t) {
	case acceptsNone:
		a.report(InvalidReturnStatement, r.Span(), msgInvalidReturn, a.fn.name, t, declared)
	case acceptsSome:
		a.report(PossiblyInvalidReturnStatement, r.Span(), msgInvalidReturn, a.fn.name, t, declared)
	}
}

func (a *Analyzer) branches(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindConditional {
			return types.Type{}, false
		}
		return a.arena.Union(a.branches(atom.Then()), a.branches(atom.Else())), true
	})
}

func ends(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindThrow, ast.KindExit, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		return true
	}
	return false
}
