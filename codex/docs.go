package codex

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/packed"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	errNotAClass = "%s does not name a class"
	textAnyName  = token.TextNone
)

var docFlagOf = [...]DocFlags{
	phpdoc.TagDeprecated: Deprecated, phpdoc.TagInternal: Internal, phpdoc.TagFinal: Final,
	phpdoc.TagImmutable: Immutable, phpdoc.TagReadonly: Readonly, phpdoc.TagPure: Pure,
}

var prefixRank = [...]uint8{phpdoc.NoPrefix: 0, phpdoc.Phan: 1, phpdoc.Psalm: 2, phpdoc.PHPStan: 3}

var assertKinds = [...]struct {
	tag  phpdoc.TagKind
	kind AssertKind
}{{phpdoc.TagAssert, Asserts}, {phpdoc.TagAssertIfTrue, AssertsIfTrue}, {phpdoc.TagAssertIfFalse, AssertsIfFalse}}

var inheritKinds = [...]struct {
	tag  phpdoc.TagKind
	kind InheritKind
}{{phpdoc.TagExtends, InheritExtends}, {phpdoc.TagImplements, InheritImplements}, {phpdoc.TagUse, InheritUse}}

var pseudoProperties = [...]struct {
	tag    phpdoc.TagKind
	origin Origin
}{{phpdoc.TagProperty, PseudoProperty}, {phpdoc.TagPropertyRead, PseudoPropertyRead}, {phpdoc.TagPropertyWrite, PseudoPropertyWrite}}

func (s *scanner) parse(doc *phpdoc.Doc, at ast.Span) (*phpdoc.Doc, bool) {
	if at.End == at.Start {
		return nil, false
	}
	doc.Parse(s.src, at)
	for _, e := range doc.Errors {
		s.issue(e.Span, e.Message)
	}
	return doc, true
}

func docFlags(doc *phpdoc.Doc) DocFlags {
	var flags DocFlags
	for i := range doc.Tags {
		if k := doc.Tags[i].Kind; int(k) < len(docFlagOf) {
			flags |= docFlagOf[k]
		}
	}
	return flags
}

func (s *scanner) variableName(t *phpdoc.Tag) string {
	return strings.TrimPrefix(t.Variable.Text(s.src), variablePrefix)
}

func (s *scanner) bestTag(doc *phpdoc.Doc, kind phpdoc.TagKind, variable string) (*phpdoc.Tag, bool) {
	var best *phpdoc.Tag
	for t := range doc.TagsOf(kind) {
		if t.Type.IsNil() || variable != textAnyName && s.variableName(t) != variable {
			continue
		}
		if best == nil || prefixRank[t.Prefix] > prefixRank[best.Prefix] {
			best = t
		}
	}
	return best, best != nil
}

func (s *scanner) docType(t phpdoc.Type) types.ID {
	out, err := s.arena.FromDoc(t, s)
	if err != nil {
		s.issue(t.Span(), err.Error())
		return 0
	}
	return out.ID()
}

func (s *scanner) typeOrMixed(t phpdoc.Type) types.Type {
	if t.IsNil() {
		return types.Type{}
	}
	if id := s.docType(t); id != 0 {
		return s.arena.Type(id)
	}
	return types.Type{}
}

type templateOwner struct {
	class  string
	member string
}

func (s *scanner) ownerText(o templateOwner) string {
	s.owner = append(s.owner[:0], o.class...)
	if o.class != token.TextNone && o.member != token.TextNone {
		s.owner = append(s.owner, memberSeparator...)
	}
	s.owner = append(s.owner, o.member...)
	return packed.Text(s.owner)
}

func (s *scanner) templates(doc *phpdoc.Doc, o templateOwner, into *[]named) list {
	first := len(s.f.templates)
	for t := range doc.TagsOf(phpdoc.TagTemplate) {
		name := t.Ident.Text(s.src)
		bound := s.typeOrMixed(t.Bound)
		r := templateRecord{name: s.intern(name), bound: bound.ID(), def: s.typeOrMixed(t.Default).ID(), variance: types.Variance(t.Variance)}
		*into = append(*into, named{name, s.arena.Template(name, s.ownerText(o), bound)})
		s.f.templates = append(s.f.templates, r)
	}
	return s.since(first, len(s.f.templates))
}

func (s *scanner) aliases(doc *phpdoc.Doc) list {
	for t := range doc.TagsOf(phpdoc.TagTypeAlias) {
		name := t.Ident.Text(s.src)
		s.scope.aliases = append(s.scope.aliases, named{name, s.arena.Alias(s.scope.self, name)})
	}
	for t := range doc.TagsOf(phpdoc.TagImportType) {
		from := s.typeOrMixed(t.From)
		if from.Kind() != types.KindNamed {
			s.issue(t.From.Span(), fmt.Sprintf(errNotAClass, t.From.Text()))
			continue
		}
		name, local := t.Ident.Text(s.src), t.Ident.Text(s.src)
		if t.Alias.End > t.Alias.Start {
			local = t.Alias.Text(s.src)
		}
		s.scope.aliases = append(s.scope.aliases, named{local, s.arena.Alias(from.Class(), name)})
	}
	first := len(s.f.aliases)
	for t := range doc.TagsOf(phpdoc.TagTypeAlias) {
		s.f.aliases = append(s.f.aliases, aliasRecord{name: s.intern(t.Ident.Text(s.src)), typ: s.docType(t.Type)})
	}
	return s.since(first, len(s.f.aliases))
}

func (s *scanner) inherits(doc *phpdoc.Doc) list {
	first := len(s.f.inherits)
	for _, k := range inheritKinds {
		for t := range doc.TagsOf(k.tag) {
			named := s.typeOrMixed(t.Type)
			if named.Kind() != types.KindNamed {
				s.issue(t.Type.Span(), fmt.Sprintf(errNotAClass, t.Type.Text()))
				continue
			}
			args := len(s.f.ids)
			for arg := range named.Elems() {
				s.f.ids = append(s.f.ids, arg.ID())
			}
			s.f.inherits = append(s.f.inherits, inheritRecord{name: s.intern(named.Class()), args: s.since(args, len(s.f.ids)), kind: k.kind})
		}
	}
	return s.since(first, len(s.f.inherits))
}

func (s *scanner) typeTags(doc *phpdoc.Doc, kind phpdoc.TagKind) list {
	first := len(s.f.ids)
	for t := range doc.TagsOf(kind) {
		if id := s.docType(t.Type); id != 0 {
			s.f.ids = append(s.f.ids, id)
		}
	}
	return s.since(first, len(s.f.ids))
}

func (s *scanner) assertions(doc *phpdoc.Doc) list {
	first := len(s.f.asserts)
	for _, k := range assertKinds {
		for t := range doc.TagsOf(k.tag) {
			id := s.docType(t.Type)
			if id == 0 {
				continue
			}
			s.f.asserts = append(s.f.asserts, assertRecord{
				target: s.intern(s.variableName(t)), typ: id, kind: k.kind, negated: t.Flags&phpdoc.TagNegated != 0,
				equality: t.Flags&phpdoc.TagEquality != 0,
			})
		}
	}
	return s.since(first, len(s.f.asserts))
}

func (s *scanner) pseudoMembers(doc *phpdoc.Doc) {
	for _, p := range pseudoProperties {
		for t := range doc.TagsOf(p.tag) {
			s.f.members = append(s.f.members, memberRecord{
				kind: symbols.Property, name: s.intern(s.variableName(t)), span: t.Span, nameSpan: t.Variable,
				docType: s.docType(t.Type), origin: p.origin,
			})
		}
	}
	for t := range doc.TagsOf(phpdoc.TagMethod) {
		s.pseudoMethod(t)
	}
}

func (s *scanner) pseudoMethod(t *phpdoc.Tag) {
	r := memberRecord{kind: symbols.Method, name: s.intern(t.Ident.Text(s.src)), span: t.Span, nameSpan: t.Ident, origin: PseudoMethod}
	if t.Flags&phpdoc.TagStatic != 0 {
		r.flags |= symbols.Static
	}
	first := len(s.f.params)
	for p := range t.Type.Elems() {
		param := paramRecord{name: s.intern(strings.TrimPrefix(p.Name().Text(), variablePrefix)), span: p.Span()}
		if inner := p.Inner(); !inner.IsNil() {
			param.docType = s.docType(inner)
		}
		for _, f := range [...]struct {
			set  bool
			flag symbols.Flags
		}{{p.ByRef(), symbols.ByRef}, {p.Variadic(), symbols.Variadic | symbols.Optional}, {p.Optional(), symbols.Optional}} {
			if f.set {
				param.flags |= f.flag
			}
		}
		s.f.params = append(s.f.params, param)
	}
	r.params = s.since(first, len(s.f.params))
	if ret := t.Type.Return(); !ret.IsNil() {
		r.docType = s.docType(ret)
	}
	s.f.members = append(s.f.members, r)
}

func (s *scanner) Class(name string, at uint32) string { return s.names.Class(name, at) }

func (s *scanner) Self() string { return s.scope.self }

func (s *scanner) Parent() string { return s.scope.parent }

func (s *scanner) Template(name string) (types.Type, bool) {
	for _, group := range [...][]named{s.scope.fnTemplates, s.scope.templates} {
		if t, ok := find(group, name); ok {
			return t, true
		}
	}
	return types.Type{}, false
}

func (s *scanner) Alias(name string) (types.Type, bool) { return find(s.scope.aliases, name) }

func find(group []named, name string) (types.Type, bool) {
	for _, n := range slices.Backward(group) {
		if n.name == name {
			return n.typ, true
		}
	}
	return types.Type{}, false
}
