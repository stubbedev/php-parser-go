package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	extractedKey  = "\\extract\\"
	pathSeparator = token.TextObjectOperator
	dimOpen       = string(rune(token.CharLeftBracket))
)

type variable struct {
	name  string
	typ   types.Type
	alias uint32
	maybe bool
	path  bool
}

type fact struct {
	subject  string
	variable string
	typ      types.Type
	truthy   bool
}

type scope struct {
	vars   []variable
	facts  []fact
	exited bool
}

func (s *scope) find(name string) int {
	for i := range s.vars {
		if s.vars[i].name == name {
			return i
		}
	}
	return -1
}

func (s *scope) has(key []byte) bool {
	for i := range s.vars {
		if s.vars[i].name == string(key) {
			return true
		}
	}
	return false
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
	s.unlink(name)
	i := s.find(name)
	if i < 0 {
		s.vars = append(s.vars, variable{name: name, typ: t})
		return
	}
	alias := s.vars[i].alias
	s.vars[i] = variable{name: name, typ: t, alias: alias}
	if alias == 0 {
		return
	}
	for j := range s.vars {
		if j != i && s.vars[j].alias == alias {
			s.vars[j].typ, s.vars[j].maybe = t, false
		}
	}
}

func (s *scope) setPath(key string, t types.Type) {
	s.forget(key)
	s.put(variable{name: key, typ: t, path: true})
}

func (s *scope) narrowPath(key string, t types.Type) { s.put(variable{name: key, typ: t, path: true}) }

func (s *scope) put(v variable) {
	if i := s.find(v.name); i >= 0 {
		s.vars[i] = v
		return
	}
	s.vars = append(s.vars, v)
}

func (s *scope) forget(name string) {
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool {
		return v.path && strings.HasPrefix(v.name, name) && within(v.name[len(name):])
	})
}

func within(rest string) bool {
	return strings.HasPrefix(rest, pathSeparator) || strings.HasPrefix(rest, dimOpen)
}

func (s *scope) extracted() bool { return s.find(extractedKey) >= 0 }

func (s *scope) extract() { s.put(variable{name: extractedKey, path: true}) }

func (s *scope) unlink(name string) {
	if len(s.facts) == 0 {
		return
	}
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.subject == name || f.variable == name })
}

func learn(facts []fact, subject string, truthy bool, then, otherwise *scope) []fact {
	if then.exited || otherwise.exited {
		return facts
	}
	for _, v := range then.vars {
		if v.path || v.maybe {
			continue
		}
		if other, ok := otherwise.get(v.name); !ok || other.maybe {
			facts = append(facts, fact{subject: subject, variable: v.name, typ: v.typ, truthy: truthy})
		}
	}
	return facts
}

func (s *scope) when(subject string, truthy bool) {
	for _, f := range s.facts {
		if f.subject != subject || f.truthy != truthy {
			continue
		}
		if i := s.find(f.variable); i >= 0 && s.vars[i].maybe {
			s.vars[i].typ, s.vars[i].maybe = f.typ, false
		}
	}
}

func (s *scope) unset(name string) {
	s.forget(name)
	s.unlink(name)
	if i := s.find(name); i >= 0 {
		s.vars = slices.Delete(s.vars, i, i+1)
	}
}

func (a *Analyzer) fresh() *scope {
	n := len(a.spare)
	if n == 0 {
		return &scope{}
	}
	s := a.spare[n-1]
	a.spare = a.spare[:n-1]
	s.vars, s.facts, s.exited = s.vars[:0], s.facts[:0], false
	return s
}

func (a *Analyzer) clone(s *scope) *scope {
	c := a.fresh()
	c.vars, c.facts, c.exited = append(c.vars, s.vars...), append(c.facts, s.facts...), s.exited
	return c
}

func (a *Analyzer) release(s *scope) { a.spare = append(a.spare, s) }

func (a *Analyzer) replace(s, with *scope) {
	s.vars, with.vars = with.vars, s.vars
	s.facts, with.facts = with.facts, s.facts
	s.exited = with.exited
	a.release(with)
}

func (a *Analyzer) absorb(dst, src *scope) {
	switch {
	case src.exited:
		return
	case dst.exited:
		dst.vars, dst.facts, dst.exited = append(dst.vars[:0], src.vars...), append(dst.facts[:0], src.facts...), false
		return
	}
	if len(dst.facts) > 0 {
		dst.facts = slices.DeleteFunc(dst.facts, func(f fact) bool { return !slices.Contains(src.facts, f) })
	}
	kept := dst.vars[:0]
	for _, v := range dst.vars {
		other, ok := src.get(v.name)
		switch {
		case ok:
			v.typ = a.join(v.typ, other.typ)
			v.maybe = v.maybe || other.maybe
			if v.alias != other.alias {
				v.alias = 0
			}
		case v.path:
			continue
		default:
			v.maybe = true
		}
		kept = append(kept, v)
	}
	dst.vars = kept
	for _, v := range src.vars {
		if !v.path && dst.find(v.name) < 0 {
			v.maybe = true
			dst.vars = append(dst.vars, v)
		}
	}
}

func (a *Analyzer) join(x, y types.Type) types.Type {
	switch {
	case x == y:
		return x
	case x.IsNil() || y.IsNil():
		return types.Type{}
	}
	return a.arena.Union(x, y)
}

func (a *Analyzer) absorbLive(dst, src *scope) {
	exited := src.exited
	src.exited = false
	a.absorb(dst, src)
	src.exited = exited
}
