package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

type catching struct {
	caught types.Type
	scope  *scope
}

type throwSite struct {
	span ast.Span
	typ  types.Type
}

func (a *Analyzer) enterTry(t ast.Try) bool {
	if t.Catches().Len() == 0 {
		return false
	}
	mark := len(a.typeBuf)
	for _, c := range t.Catches().All() {
		for _, name := range c.Types().All() {
			if class, ok := a.className(name); ok {
				a.typeBuf = append(a.typeBuf, a.arena.Named(class, types.Exact))
			}
		}
	}
	states := a.fresh()
	states.exited = true
	a.flow.catches = append(a.flow.catches, catching{caught: a.arena.Union(a.typeBuf[mark:]...), scope: states})
	a.typeBuf = a.typeBuf[:mark]
	return true
}

func (a *Analyzer) leaveTry() *scope {
	n := len(a.flow.catches) - 1
	states := a.flow.catches[n].scope
	a.flow.catches = a.flow.catches[:n]
	a.mayThrow(states)
	return states
}

func (a *Analyzer) mayThrow(s *scope) {
	if n := len(a.flow.catches); n > a.flow.base {
		a.absorb(a.flow.catches[n-1].scope, s)
	}
}

func (a *Analyzer) throw(span ast.Span, thrown types.Type) {
	if a.quiet > 0 || !a.enabled.has(MissingThrowsDocblock) || !settled(thrown) {
		return
	}
	for _, c := range a.flow.catches[a.flow.base:] {
		if a.check.Contains(c.caught, thrown) {
			return
		}
	}
	a.flow.thrown = append(a.flow.thrown, throwSite{span: span, typ: thrown})
}

func (a *Analyzer) throwsOf(span ast.Span, m codex.Member) {
	if !a.enabled.has(MissingThrowsDocblock) {
		return
	}
	for t := range m.Throws() {
		a.throw(span, a.expand(a.arena.Import(t)))
	}
}

func (a *Analyzer) undeclaredThrows(mark int) {
	if len(a.flow.thrown) == mark || !a.reports(codes(MissingThrowsDocblock)) {
		return
	}
	member, ok := a.current()
	if !ok {
		return
	}
	typeMark := len(a.typeBuf)
	for t := range member.Throws() {
		a.typeBuf = append(a.typeBuf, a.expand(a.arena.Import(t)))
	}
	declared := a.typeBuf[typeMark:]
	for _, site := range a.flow.thrown[mark:] {
		if !a.declares(declared, site.typ) {
			a.report(typed(MissingThrowsDocblock, site.span, a.fn.subject.String(), site.typ))
		}
	}
	a.typeBuf = a.typeBuf[:typeMark]
}

func (a *Analyzer) declares(declared []types.Type, thrown types.Type) bool {
	for _, t := range declared {
		if a.check.Contains(t, thrown) {
			return true
		}
	}
	return false
}

func (a *Analyzer) current() (codex.Member, bool) {
	switch {
	case a.inClosure():
		return codex.Member{}, false
	case a.fn.inClass:
		look, ok := a.fn.class.Method(a.fn.subject.name)
		return look.Member(), ok
	}
	return a.cb.Function(a.fn.subject.name)
}
