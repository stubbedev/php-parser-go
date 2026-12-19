package codex

import (
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/intern"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	memberSeparator = token.TextDoubleColon
	variablePrefix  = string(rune(token.CharDollar))
	defineArgs      = 2
)

type named struct {
	name string
	typ  types.Type
}

type scope struct {
	self, parent string
	templates    []named
	fnTemplates  []named
	aliases      []named
}

type scanner struct {
	src      string
	names    *names.Table
	arena    *types.Arena
	f        File
	text     []byte
	interned intern.Set
	doc      phpdoc.Doc
	paramDoc phpdoc.Doc
	scope    scope
	visit    func(ast.Node) bool

	baseClasses   int
	baseFunctions int
}

var scanners = sync.Pool{New: func() any {
	s := &scanner{interned: intern.New()}
	s.visit = s.node
	return s
}}

func Scan(tree *ast.File, src string, table *names.Table) *File {
	s := scanners.Get().(*scanner)
	defer s.release()
	s.src, s.names, s.arena = src, table, types.NewArena()
	ast.Walk(tree.Program(), s.visit)
	return s.finish()
}

func (s *scanner) finish() *File {
	s.arena.Freeze()
	return &File{
		arena: s.arena, classes: slices.Clone(s.f.classes), members: slices.Clone(s.f.members),
		params: slices.Clone(s.f.params), templates: slices.Clone(s.f.templates), inherits: slices.Clone(s.f.inherits),
		aliases: slices.Clone(s.f.aliases), adaptations: slices.Clone(s.f.adaptations), asserts: slices.Clone(s.f.asserts),
		functions: slices.Clone(s.f.functions), constants: slices.Clone(s.f.constants), issues: slices.Clone(s.f.issues),
		names: slices.Clone(s.f.names), ids: slices.Clone(s.f.ids), text: string(s.text),
	}
}

func (s *scanner) release() {
	s.interned.Reset()
	s.src, s.names, s.arena = token.TextNone, nil, nil
	s.f = File{
		classes: s.f.classes[:0], members: s.f.members[:0], params: s.f.params[:0], templates: s.f.templates[:0],
		inherits: s.f.inherits[:0], aliases: s.f.aliases[:0], adaptations: s.f.adaptations[:0], asserts: s.f.asserts[:0],
		functions: s.f.functions[:0], constants: s.f.constants[:0], issues: s.f.issues[:0], names: s.f.names[:0], ids: s.f.ids[:0],
	}
	s.text = s.text[:0]
	s.baseClasses, s.baseFunctions = 0, 0
	s.clearScope()
	scanners.Put(s)
}

func (s *scanner) clearScope() {
	s.scope = scope{templates: s.scope.templates[:0], fnTemplates: s.scope.fnTemplates[:0], aliases: s.scope.aliases[:0]}
}

func (s *scanner) node(n ast.Node) bool {
	if decl, ok := symbols.ClassDeclOf(n); ok {
		if !decl.Name.IsNil() {
			s.class(decl)
		}
		return true
	}
	switch n.Kind() {
	case ast.KindFunctionDecl:
		s.function(ast.Narrow[ast.FunctionDecl](n))
	case ast.KindConst:
		s.constants(ast.Narrow[ast.Const](n))
	case ast.KindCall:
		s.define(ast.Narrow[ast.Call](n))
	}
	return true
}

func (s *scanner) intern(v string) text {
	start := len(s.text)
	var at uint32
	s.text, at = s.interned.Dedupe(append(s.text, v...), start)
	return text{at: at, length: uint32(len(v))}
}

func (s *scanner) str(t text) string { return string(s.text[t.at : t.at+t.length]) }

func (s *scanner) since(first, end int) list {
	return list{first: uint32(first), count: uint32(end - first)}
}

func (s *scanner) issue(at ast.Span, message string) {
	s.f.issues = append(s.f.issues, issueRecord{message: s.intern(message), span: at})
}

func (s *scanner) declared(id ast.Identifier) string {
	if r, ok := s.names.Lookup(id.ID()); ok {
		return r.Name
	}
	return id.Span().Text(s.src)
}

func (s *scanner) resolved(n ast.Name) string {
	if r, ok := s.names.Lookup(n.ID()); ok {
		return r.Name
	}
	return n.Span().Text(s.src)
}

func (s *scanner) nameList(ns ast.Nodes[ast.Name]) list {
	first := len(s.f.names)
	for _, n := range ns.All() {
		s.f.names = append(s.f.names, s.intern(s.resolved(n)))
	}
	return s.since(first, len(s.f.names))
}

func (s *scanner) class(d symbols.ClassDecl) {
	name := s.declared(d.Name)
	r := classRecord{kind: d.Kind, name: s.intern(name), span: d.Span, nameSpan: d.Name.Span()}
	_, _, r.flags = symbols.Modifiers(d.Modifiers)
	s.clearScope()
	s.scope.self = name
	if !d.Parent.IsNil() {
		s.scope.parent = s.resolved(d.Parent)
		r.parent = s.intern(s.scope.parent)
	}
	interfaces := d.Implements
	if d.Kind == symbols.Interface {
		interfaces = d.Extends
	}
	r.interfaces = s.nameList(interfaces)
	r.backing = s.native(d.Backing)
	if doc, ok := s.parse(&s.doc, d.Doc); ok {
		r.docFlags = docFlags(doc)
		r.templates = s.templates(doc, name, &s.scope.templates)
		r.aliases = s.aliases(doc)
		r.inherits = s.inherits(doc)
		r.mixins = s.typeTags(doc, phpdoc.TagMixin)
	}
	r.traits, r.adaptations = s.traitUses(d.Members)
	first := len(s.f.members)
	for _, m := range d.Members.All() {
		s.member(m)
	}
	if doc, ok := s.parse(&s.doc, d.Doc); ok {
		s.pseudoMembers(doc)
	}
	r.members = s.since(first, len(s.f.members))
	s.f.classes = append(s.f.classes, r)
	s.clearScope()
}

func (s *scanner) traitUses(members ast.Nodes[ast.Member]) (list, list) {
	first := len(s.f.names)
	for _, m := range members.All() {
		if use, ok := ast.As[ast.TraitUse](m); ok {
			for _, n := range use.Traits().All() {
				s.f.names = append(s.f.names, s.intern(s.resolved(n)))
			}
		}
	}
	traits := s.since(first, len(s.f.names))
	firstAdaptation := len(s.f.adaptations)
	for _, m := range members.All() {
		use, ok := ast.As[ast.TraitUse](m)
		if !ok {
			continue
		}
		for _, a := range use.Adaptations().All() {
			r := adaptationRecord{method: s.intern(a.Method().Span().Text(s.src)), insteadOf: s.nameList(a.InsteadOf())}
			if !a.Trait().IsNil() {
				r.trait = s.intern(s.resolved(a.Trait()))
			}
			if !a.Alias().IsNil() {
				r.alias = s.intern(a.Alias().Span().Text(s.src))
			}
			if mod := a.Modifier(); !mod.IsNil() {
				r.visibility, r.changes = symbols.VisibilityOf(mod.Token())
			}
			s.f.adaptations = append(s.f.adaptations, r)
		}
	}
	return traits, s.since(firstAdaptation, len(s.f.adaptations))
}

func (s *scanner) member(m ast.Member) {
	switch m.Kind() {
	case ast.KindMethod:
		s.method(ast.Narrow[ast.Method](m))
	case ast.KindProperty:
		s.property(ast.Narrow[ast.Property](m))
	case ast.KindClassConst:
		s.classConst(ast.Narrow[ast.ClassConst](m))
	case ast.KindEnumCase:
		c := ast.Narrow[ast.EnumCase](m)
		r := memberRecord{kind: symbols.Case, name: s.intern(c.Name().Span().Text(s.src)), span: c.Span(), nameSpan: c.Name().Span(), value: s.value(c.Value())}
		if doc, ok := s.parse(&s.doc, c.Doc()); ok {
			r.docFlags = docFlags(doc)
		}
		s.f.members = append(s.f.members, r)
	}
}

var argumentReaders = map[string]bool{token.TextFuncGetArgs: true, token.TextFuncGetArg: true, token.TextFuncNumArgs: true}

func (s *scanner) bodyFlags(body ast.Block) BodyFlags {
	var flags BodyFlags
	if body.IsNil() {
		return flags
	}
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl:
			return false
		case ast.KindCall:
			if fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee()); ok && argumentReaders[strings.ToLower(fetch.Name().Span().Text(s.src))] {
				flags |= ReadsArguments
			}
		}
		return flags == 0
	})
	return flags
}

type signature struct {
	name    ast.Identifier
	owner   string
	doc     ast.Span
	params  ast.Nodes[ast.Param]
	returns ast.Type
	byRef   bool
}

func (s *scanner) callable(sig signature) memberRecord {
	r := memberRecord{kind: symbols.Method, name: s.intern(sig.name.Span().Text(s.src)), nameSpan: sig.name.Span()}
	if sig.byRef {
		r.flags |= symbols.ByRef
	}
	s.scope.fnTemplates = s.scope.fnTemplates[:0]
	doc, hasDoc := s.parse(&s.doc, sig.doc)
	if hasDoc {
		r.templates = s.templates(doc, sig.owner, &s.scope.fnTemplates)
	}
	r.params = s.params(sig.params, doc, hasDoc)
	r.native = s.native(sig.returns)
	if !hasDoc {
		return r
	}
	r.docFlags, r.throws, r.asserts = docFlags(doc), s.typeTags(doc, phpdoc.TagThrows), s.assertions(doc)
	if t, ok := s.bestTag(doc, phpdoc.TagReturn, textAnyName); ok {
		r.docType = s.docType(t.Type)
	}
	if t, ok := s.bestTag(doc, phpdoc.TagSelfOut, textAnyName); ok {
		r.selfOut = s.docType(t.Type)
	}
	return r
}

func (s *scanner) method(m ast.Method) {
	name := m.Name().Span().Text(s.src)
	r := s.callable(signature{
		name: m.Name(), owner: s.scope.self + memberSeparator + name, doc: m.Doc(),
		params: m.Params(), returns: m.ReturnType(), byRef: m.ByRef(),
	})
	r.span, r.body = m.Span(), s.bodyFlags(m.Body())
	var flags symbols.Flags
	r.visibility, r.setVisibility, flags = symbols.Modifiers(m.Modifiers())
	r.flags |= flags
	s.f.members = append(s.f.members, r)
	s.scope.fnTemplates = s.scope.fnTemplates[:0]
	if !strings.EqualFold(name, token.TextConstructor) {
		return
	}
	for i, p := range m.Params().All() {
		if p.Modifiers().Len() > 0 {
			s.promoted(p, s.f.params[r.params.first+uint32(i)])
		}
	}
}

func (s *scanner) promoted(p ast.Param, param paramRecord) {
	vis, set, flags := symbols.Modifiers(p.Modifiers())
	r := memberRecord{
		kind: symbols.Property, name: param.name, span: p.Span(), nameSpan: p.Var().Span(),
		native: param.native, docType: param.docType, value: param.def,
		visibility: vis, setVisibility: set, flags: flags | symbols.Promoted,
	}
	if doc, ok := s.parse(&s.paramDoc, p.Doc()); ok {
		r.docFlags = docFlags(doc)
		if t, ok := s.bestTag(doc, phpdoc.TagVar, textAnyName); ok {
			r.docType = s.docType(t.Type)
		}
	}
	s.f.members = append(s.f.members, r)
}

func (s *scanner) function(f ast.FunctionDecl) {
	if f.Name().IsNil() {
		return
	}
	name := s.declared(f.Name())
	r := s.callable(signature{name: f.Name(), owner: name, doc: f.Doc(), params: f.Params(), returns: f.ReturnType(), byRef: f.ByRef()})
	r.name, r.span, r.body = s.intern(name), f.Span(), s.bodyFlags(f.Body())
	s.f.functions = append(s.f.functions, r)
	s.scope.fnTemplates = s.scope.fnTemplates[:0]
}

func (s *scanner) params(ps ast.Nodes[ast.Param], doc *phpdoc.Doc, hasDoc bool) list {
	first := len(s.f.params)
	for _, p := range ps.All() {
		name := strings.TrimPrefix(p.Var().Span().Text(s.src), variablePrefix)
		_, _, flags := symbols.Modifiers(p.Modifiers())
		r := paramRecord{name: s.intern(name), span: p.Span(), native: s.native(p.Type()), def: s.value(p.Default())}
		if p.Modifiers().Len() > 0 {
			flags |= symbols.Promoted
		}
		if p.ByRef() {
			flags |= symbols.ByRef
		}
		if p.Variadic() {
			flags |= symbols.Variadic | symbols.Optional
		}
		if !p.Default().IsNil() {
			flags |= symbols.Optional
		}
		r.flags = flags &^ (symbols.Readonly | symbols.Final)
		if r.native != 0 && r.def != 0 && s.arena.Type(r.def).Kind() == types.KindNull {
			r.native = s.arena.Union(s.arena.Type(r.native), s.arena.Null()).ID()
		}
		if hasDoc {
			if t, ok := s.bestTag(doc, phpdoc.TagParam, name); ok {
				r.docType = s.docType(t.Type)
			}
			if t, ok := s.bestTag(doc, phpdoc.TagParamOut, name); ok {
				r.out = s.docType(t.Type)
			}
		}
		s.f.params = append(s.f.params, r)
	}
	return s.since(first, len(s.f.params))
}

func (s *scanner) property(p ast.Property) {
	vis, set, flags := symbols.Modifiers(p.Modifiers())
	native := s.native(p.Type())
	var docType types.ID
	var docs DocFlags
	if doc, ok := s.parse(&s.doc, p.Doc()); ok {
		docs = docFlags(doc)
		if t, ok := s.bestTag(doc, phpdoc.TagVar, textAnyName); ok {
			docType = s.docType(t.Type)
		}
	}
	for _, item := range p.Items().All() {
		s.f.members = append(s.f.members, memberRecord{
			kind: symbols.Property, name: s.intern(strings.TrimPrefix(item.Var().Span().Text(s.src), variablePrefix)),
			span: p.Span(), nameSpan: item.Var().Span(), native: native, docType: docType, value: s.value(item.Default()),
			visibility: vis, setVisibility: set, flags: flags, docFlags: docs,
		})
	}
}

func (s *scanner) classConst(c ast.ClassConst) {
	vis, set, flags := symbols.Modifiers(c.Modifiers())
	native := s.native(c.Type())
	var docType types.ID
	var docs DocFlags
	if doc, ok := s.parse(&s.doc, c.Doc()); ok {
		docs = docFlags(doc)
		if t, ok := s.bestTag(doc, phpdoc.TagVar, textAnyName); ok {
			docType = s.docType(t.Type)
		}
	}
	for _, item := range c.Items().All() {
		s.f.members = append(s.f.members, memberRecord{
			kind: symbols.Constant, name: s.intern(item.Name().Span().Text(s.src)), span: c.Span(), nameSpan: item.Name().Span(),
			native: native, docType: docType, value: s.value(item.Value()), visibility: vis, setVisibility: set, flags: flags, docFlags: docs,
		})
	}
}

func (s *scanner) constants(c ast.Const) {
	var docType types.ID
	if doc, ok := s.parse(&s.doc, c.Doc()); ok {
		if t, ok := s.bestTag(doc, phpdoc.TagVar, textAnyName); ok {
			docType = s.docType(t.Type)
		}
	}
	for _, item := range c.Items().All() {
		if item.IsNil() || item.Name().IsNil() {
			continue
		}
		s.f.constants = append(s.f.constants, constantRecord{
			name: s.intern(s.declared(item.Name())), value: s.value(item.Value()), docType: docType, span: c.Span(), nameSpan: item.Name().Span(),
		})
	}
}

func (s *scanner) define(c ast.Call) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok || c.Args().Args().Len() < defineArgs {
		return
	}
	r, ok := s.names.Lookup(fetch.Name().ID())
	if !ok || !strings.EqualFold(r.Effective(), token.TextDefine) {
		return
	}
	args := c.Args().Args()
	name := s.value(args.At(0).Value())
	if name == 0 || s.arena.Type(name).Kind() != types.KindStringLit {
		return
	}
	s.f.constants = append(s.f.constants, constantRecord{
		name:  s.intern(strings.TrimPrefix(s.arena.Type(name).Literal(), string(rune(token.CharBackslash)))),
		value: s.value(args.At(1).Value()), span: c.Span(), nameSpan: args.At(0).Value().Span(),
	})
}
