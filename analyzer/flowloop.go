package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	widenAfter = 2
	maxPasses  = 6
)

type exit struct {
	scope *scope
	next  *scope
	loop  bool
	key   types.Type
	value types.Type
}

func (a *Analyzer) loop(st ast.Stmt, s *scope) {
	e := exit{loop: true}
	switch st.Kind() {
	case ast.KindFor:
		a.exprs(ast.Narrow[ast.For](st).Init(), s)
	case ast.KindForeach:
		e.key, e.value = a.iterate(a.expr(ast.Narrow[ast.Foreach](st).Subject(), s))
	}
	a.exits = append(a.exits, e)
	head := a.clone(s)
	a.quiet++
	back, out := a.pass(st, head)
	a.quiet--
	a.release(out)
	next := a.rejoin(s, back)
	a.release(head)
	head = next
	for round := 1; ; round++ {
		issues, thrown := len(a.issues), len(a.flow.thrown)
		back, out = a.pass(st, head)
		next = a.rejoin(s, back)
		if round >= widenAfter {
			a.widen(next, head)
		}
		if round == maxPasses || a.same(head, next) {
			a.release(next)
			break
		}
		a.issues, a.flow.thrown = a.issues[:issues], a.flow.thrown[:thrown]
		a.release(out)
		a.release(head)
		head = next
	}
	a.release(head)
	a.replace(s, out)
	a.leave(s)
	if f, ok := ast.As[ast.Foreach](st); ok && f.ByRef() {
		a.writeBack(f, e.value, s)
	}
}

func (a *Analyzer) writeBack(f ast.Foreach, element types.Type, s *scope) {
	subject, ok := ast.As[ast.Variable](f.Subject())
	if !ok {
		return
	}
	value, ok := ast.As[ast.Variable](f.Value())
	if !ok {
		return
	}
	array, ok := s.get(variableName(subject, a.src.Text))
	if !ok || !a.allOf(array.typ, isArray) {
		return
	}
	written, _ := s.get(variableName(value, a.src.Text))
	size := types.MaybeEmpty
	if a.allOf(array.typ, types.Type.NonEmpty) {
		size = types.NonEmptySize
	}
	key, _ := a.keyValue(array.typ)
	elements := a.join(element, written.typ)
	if a.allOf(array.typ, types.Type.IsList) {
		s.set(variableName(subject, a.src.Text), a.arena.List(a.orMixed(elements), size))
		return
	}
	s.set(variableName(subject, a.src.Text), a.arena.Array(key, a.orMixed(elements), size))
}

func (a *Analyzer) rejoin(entry, back *scope) *scope {
	next := a.clone(entry)
	a.absorb(next, back)
	a.release(back)
	return next
}

func (a *Analyzer) pass(st ast.Stmt, head *scope) (*scope, *scope) {
	switch st.Kind() {
	case ast.KindWhile:
		w := ast.Narrow[ast.While](st)
		at := a.clone(head)
		body := a.enter(w.Cond(), at)
		a.stmt(w.Body(), body)
		a.continued(body)
		return body, at
	case ast.KindFor:
		f := ast.Narrow[ast.For](st)
		at := a.clone(head)
		n := f.Cond().Len()
		if n == 0 {
			at.exited = true
			body := a.clone(head)
			a.forBody(f, body)
			return body, at
		}
		for k := range n - 1 {
			a.expr(f.Cond().At(k), at)
		}
		body := a.enter(f.Cond().At(n-1), at)
		a.forBody(f, body)
		return body, at
	case ast.KindForeach:
		f := ast.Narrow[ast.Foreach](st)
		e := &a.exits[len(a.exits)-1]
		body := a.clone(head)
		if !f.Key().IsNil() {
			a.assign(f.Key(), e.key, body)
		}
		a.assign(f.Value(), e.value, body)
		a.stmt(f.Body(), body)
		a.continued(body)
		return body, a.clone(head)
	}
	d := ast.Narrow[ast.DoWhile](st)
	body := a.clone(head)
	a.stmt(d.Body(), body)
	a.continued(body)
	back := a.enter(d.Cond(), body)
	return back, body
}

func (a *Analyzer) forBody(f ast.For, body *scope) {
	a.stmt(f.Body(), body)
	a.continued(body)
	a.exprs(f.Loop(), body)
}

func (a *Analyzer) enter(cond ast.Expr, s *scope) *scope {
	if s.exited {
		return a.clone(s)
	}
	a.expr(cond, s)
	truth := a.truthAfter(cond)
	if !a.checked(cond) && cond.Kind() != ast.KindConstFetch && cond.Kind() != ast.KindLiteral {
		a.condition(cond, truth)
	}
	body := a.clone(s)
	a.narrow(cond, body, true)
	a.quiet++
	a.narrow(cond, s, false)
	a.quiet--
	switch truth {
	case types.AlwaysTruthy:
		s.exited = true
	case types.AlwaysFalsy:
		body.exited = true
	}
	return body
}

func (a *Analyzer) continued(back *scope) {
	e := &a.exits[len(a.exits)-1]
	if e.next == nil {
		return
	}
	a.absorb(back, e.next)
	a.release(e.next)
	e.next = nil
}

func (a *Analyzer) same(x, y *scope) bool {
	if len(x.vars) != len(y.vars) || x.exited != y.exited {
		return false
	}
	for _, v := range x.vars {
		if i := y.find(v.name); i < 0 || y.vars[i] != v {
			return false
		}
	}
	return true
}

func (a *Analyzer) widen(next, head *scope) {
	for i := range next.vars {
		if j := head.find(next.vars[i].name); j >= 0 && head.vars[j].typ != next.vars[i].typ && !next.vars[i].typ.IsNil() {
			next.vars[i].typ = a.arena.Generalize(next.vars[i].typ)
		}
	}
}

func (a *Analyzer) leave(s *scope) {
	e := a.exits[len(a.exits)-1]
	if e.scope != nil {
		a.absorb(s, e.scope)
		a.release(e.scope)
	}
	if e.next != nil {
		a.release(e.next)
	}
	a.exits = a.exits[:len(a.exits)-1]
}

func (a *Analyzer) jump(kind ast.Kind, levels ast.Expr, s *scope) {
	depth := 1
	if !levels.IsNil() {
		if l := a.expr(levels, s); l.Kind() == types.KindIntLit {
			depth = int(l.IntValue())
		}
	}
	if i := len(a.exits) - depth; i >= a.fn.exits && depth > 0 {
		e := &a.exits[i]
		if kind == ast.KindContinue && e.loop {
			a.collect(&e.next, s)
		} else {
			a.collect(&e.scope, s)
		}
	}
	s.exited = true
}

func (a *Analyzer) collect(dst **scope, s *scope) {
	switch {
	case s.exited:
	case *dst == nil:
		*dst = a.clone(s)
	default:
		a.absorb(*dst, s)
	}
}
