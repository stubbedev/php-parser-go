package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classIterator          = "Iterator"
	classIteratorAggregate = "IteratorAggregate"
	classGenerator         = "Generator"
)

var iterableClasses = [...]string{types.ClassTraversable, classIterator, classIteratorAggregate, classGenerator}

func generic(c codex.ClassLike) bool {
	for t := range c.Templates() {
		if t.Default().IsNil() {
			return true
		}
	}
	return false
}

func (a *Analyzer) inheritedGenerics(k codex.Class, head ast.Span) {
	if !a.enabled.has(MissingTemplateParameter) {
		return
	}
	decl := k.Decl()
	if parent := decl.Parent(); parent != token.TextNone {
		a.inheritsGeneric(decl, parent, head)
	}
	for name := range decl.Interfaces() {
		a.inheritsGeneric(decl, name, head)
	}
}

func (a *Analyzer) inheritsGeneric(decl codex.ClassLike, name string, head ast.Span) {
	g, ok := a.cb.Class(name)
	if !ok || !generic(g.Decl()) {
		return
	}
	for h := range decl.Inherits() {
		if h.NumArgs() > 0 && strings.EqualFold(h.Name(), g.Name()) {
			return
		}
	}
	a.report(named(MissingTemplateParameter, head, g.Name()))
}

func (a *Analyzer) memberGenerics(k codex.Class, m codex.Member, at ast.Span) {
	if !a.enabled.has(MissingTemplateParameter) {
		return
	}
	switch m.Kind() {
	case symbols.Method:
		look, ok := k.Method(m.Name())
		if !ok || look.Member().Span() != m.Span() {
			a.signatureGenerics(m, at)
			return
		}
		for i := range m.NumParams() {
			a.typeGenerics(look.ParamType(a.arena, i), subject{class: m.Name(), name: m.Param(i).Name()}, at)
		}
		a.typeGenerics(look.Type(a.arena), subject{class: m.Name()}, at)
	case symbols.Property:
		look, ok := k.Property(m.Name())
		if !ok || look.Member().Span() != m.Span() {
			a.typeGenerics(m.Type(), subject{class: m.Name()}, at)
			return
		}
		a.typeGenerics(look.Type(a.arena), subject{class: m.Name()}, at)
	}
}

func (a *Analyzer) functionGenerics(fn codex.Member) {
	if a.enabled.has(MissingTemplateParameter) {
		a.signatureGenerics(fn, memberHead(fn))
	}
	a.knownClasses(fn, memberHead(fn))
}

func (a *Analyzer) signatureGenerics(m codex.Member, at ast.Span) {
	for i := range m.NumParams() {
		p := m.Param(i)
		a.typeGenerics(p.Type(), subject{class: m.Name(), name: p.Name()}, at)
	}
	a.typeGenerics(m.Type(), subject{class: m.Name()}, at)
}

func (a *Analyzer) typeGenerics(t types.Type, where subject, at ast.Span) {
	if t.IsNil() {
		return
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.bareGenerics(t, a.typeBuf)
	for i, g := range a.typeBuf[mark:] {
		if !seenClass(a.typeBuf[mark:mark+i], g.Class()) {
			a.report(Issue{Code: MissingTemplateParameter, Span: at, subject: where, name: g.Class()})
		}
	}
}

func seenClass(ts []types.Type, class string) bool {
	for _, t := range ts {
		if strings.EqualFold(t.Class(), class) {
			return true
		}
	}
	return false
}

func (a *Analyzer) bareGenerics(t types.Type, out []types.Type) []types.Type {
	switch t.Kind() {
	case types.KindNamed:
		if t.Len() == 0 && t.Late() == types.Exact && !iterableClass(t.Class()) {
			if g, ok := a.cb.Class(t.Class()); ok && generic(g.Decl()) {
				out = append(out, t)
			}
		}
		for i := range t.Len() {
			out = a.bareGenerics(t.At(i), out)
		}
	case types.KindUnion:
		for i := range t.NumAtoms() {
			if atom := t.Atom(i); !a.subsumed(t, atom) {
				out = a.bareGenerics(atom, out)
			}
		}
	case types.KindIntersection:
		for i := range t.Len() {
			out = a.bareGenerics(t.At(i), out)
		}
	case types.KindArray, types.KindIterable:
		out = a.bareGenerics(t.Key(), out)
		out = a.bareGenerics(t.Value(), out)
	case types.KindList:
		out = a.bareGenerics(t.Value(), out)
	case types.KindShape:
		for i := range t.Len() {
			out = a.bareGenerics(t.At(i).Value(), out)
		}
	case types.KindCallable:
		for i := range t.Len() {
			out = a.bareGenerics(t.At(i).ParamType(), out)
		}
		if t.HasSignature() {
			out = a.bareGenerics(t.Return(), out)
		}
	case types.KindConditional:
		out = a.bareGenerics(t.Target(), out)
		out = a.bareGenerics(t.Then(), out)
		out = a.bareGenerics(t.Else(), out)
	}
	return out
}

func (a *Analyzer) subsumed(union, atom types.Type) bool {
	for i := range union.NumAtoms() {
		if a.subclassOf(atom, union.Atom(i)) {
			return true
		}
	}
	return false
}

func (a *Analyzer) subclassOf(atom, other types.Type) bool {
	return atom.Kind() == types.KindNamed && other.Kind() == types.KindNamed && !strings.EqualFold(other.Class(), atom.Class()) &&
		a.cb.Extends(atom.Class(), other.Class())
}

func iterableClass(name string) bool {
	for _, c := range iterableClasses {
		if strings.EqualFold(c, name) {
			return true
		}
	}
	return false
}
