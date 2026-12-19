package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const pathSeparator = token.TextObjectOperator

type variable struct {
	name  string
	typ   types.Type
	maybe bool
	path  bool
}

type scope struct {
	vars   []variable
	exited bool
}

func (s *scope) find(name string) int {
	return slices.IndexFunc(s.vars, func(v variable) bool { return v.name == name })
}

func (s *scope) get(name string) (variable, bool) {
	i := s.find(name)
	if i < 0 {
		return variable{}, false
	}
	return s.vars[i], true
}

func (s *scope) set(name string, t types.Type) {
	s.forget(name)
	s.put(variable{name: name, typ: t})
}

func (s *scope) setPath(key string, t types.Type) { s.put(variable{name: key, typ: t, path: true}) }

func (s *scope) put(v variable) {
	if i := s.find(v.name); i >= 0 {
		s.vars[i] = v
		return
	}
	s.vars = append(s.vars, v)
}

func (s *scope) forget(name string) {
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool { return v.path && strings.HasPrefix(v.name, name+pathSeparator) })
}

func (s *scope) unset(name string) {
	s.forget(name)
	if i := s.find(name); i >= 0 {
		s.vars = slices.Delete(s.vars, i, i+1)
	}
}

func (s *scope) clone() scope { return scope{vars: slices.Clone(s.vars), exited: s.exited} }

func merge(a *types.Arena, branches ...scope) scope {
	var live []scope
	for _, b := range branches {
		if !b.exited {
			live = append(live, b)
		}
	}
	if len(live) == 0 {
		return scope{exited: true}
	}
	out := live[0].clone()
	for _, b := range live[1:] {
		kept := out.vars[:0]
		for _, v := range out.vars {
			other, ok := b.get(v.name)
			switch {
			case ok:
				v = variable{name: v.name, typ: a.Union(v.typ, other.typ), maybe: v.maybe || other.maybe, path: v.path}
			case v.path:
				continue
			default:
				v.maybe = true
			}
			kept = append(kept, v)
		}
		out.vars = kept
		for _, v := range b.vars {
			if !v.path && out.find(v.name) < 0 {
				v.maybe = true
				out.vars = append(out.vars, v)
			}
		}
	}
	return out
}
