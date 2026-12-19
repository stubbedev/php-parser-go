package codex

import (
	"iter"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type DocFlags uint8

const (
	Deprecated DocFlags = 1 << iota
	Internal
	Final
	Immutable
	Readonly
	Pure
)

type BodyFlags uint8

const ReadsArguments BodyFlags = 1 << iota

type Origin uint8

const (
	Declared Origin = iota
	PseudoProperty
	PseudoPropertyRead
	PseudoPropertyWrite
	PseudoMethod
)

type AssertKind uint8

const (
	Asserts AssertKind = iota
	AssertsIfTrue
	AssertsIfFalse
)

type InheritKind uint8

const (
	InheritExtends InheritKind = iota
	InheritImplements
	InheritUse
)

type text struct {
	at     uint32
	length uint32
}

type list struct {
	first uint32
	count uint32
}

type classRecord struct {
	name        text
	parent      text
	interfaces  list
	traits      list
	templates   list
	inherits    list
	mixins      list
	aliases     list
	adaptations list
	members     list
	backing     types.ID
	span        ast.Span
	nameSpan    ast.Span
	kind        symbols.ClassKind
	docFlags    DocFlags
	flags       symbols.Flags
}

type memberRecord struct {
	name          text
	params        list
	signature     uint32
	native        types.ID
	docType       types.ID
	value         types.ID
	span          ast.Span
	nameSpan      ast.Span
	kind          symbols.MemberKind
	visibility    symbols.Visibility
	setVisibility symbols.Visibility
	origin        Origin
	flags         symbols.Flags
	docFlags      DocFlags
	body          BodyFlags
}

type signatureRecord struct {
	templates list
	throws    list
	asserts   list
	selfOut   types.ID
}

type paramRecord struct {
	name        text
	native      types.ID
	docType     types.ID
	out         types.ID
	closureThis types.ID
	def         types.ID
	span        ast.Span
	flags       symbols.Flags
	_           uint16
}

type templateRecord struct {
	name     text
	bound    types.ID
	def      types.ID
	variance types.Variance
	_        [3]uint8
}

type inheritRecord struct {
	name text
	args list
	kind InheritKind
	_    [3]uint8
}

type aliasRecord struct {
	name text
	typ  types.ID
}

type adaptationRecord struct {
	trait      text
	method     text
	alias      text
	insteadOf  list
	visibility symbols.Visibility
	changes    bool
	_          [2]uint8
}

type assertRecord struct {
	target   text
	typ      types.ID
	kind     AssertKind
	negated  bool
	equality bool
	_        [1]uint8
}

type constantRecord struct {
	name     text
	value    types.ID
	docType  types.ID
	span     ast.Span
	nameSpan ast.Span
}

type issueRecord struct {
	message text
	span    ast.Span
}

type records struct {
	classes     []classRecord
	members     []memberRecord
	params      []paramRecord
	templates   []templateRecord
	inherits    []inheritRecord
	aliases     []aliasRecord
	adaptations []adaptationRecord
	asserts     []assertRecord
	functions   []memberRecord
	constants   []constantRecord
	issues      []issueRecord
	names       []text
	ids         []types.ID
	signatures  []signatureRecord
}

type File struct {
	records
	arena   types.Arena
	body    []byte
	text    string
	version token.Version
	mode    lexer.Mode
}

func (f *File) str(t text) string { return f.text[t.at : t.at+t.length] }

func (f *File) typ(id types.ID) types.Type {
	if id == 0 {
		return types.Type{}
	}
	return f.arena.Type(id)
}

func span[V any](l list, view func(i uint32) V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for i := l.first; i < l.first+l.count; i++ {
			if !yield(view(i)) {
				return
			}
		}
	}
}

func all[V any](n int, view func(i uint32) V) iter.Seq[V] {
	return span(list{count: uint32(n)}, view)
}

func (f *File) nameList(l list) iter.Seq[string] {
	return span(l, func(i uint32) string { return f.str(f.names[i]) })
}

func (f *File) typeList(l list) iter.Seq[types.Type] {
	return span(l, func(i uint32) types.Type { return f.typ(f.ids[i]) })
}

func (f *File) Arena() *types.Arena { return &f.arena }

func (f *File) Classes() iter.Seq[ClassLike] {
	return all(len(f.classes), func(i uint32) ClassLike { return ClassLike{f, i} })
}

func (f *File) Functions() iter.Seq[Member] {
	return all(len(f.functions), func(i uint32) Member { return Member{f, i, fileFunctions} })
}

func (f *File) Constants() iter.Seq[Constant] {
	return all(len(f.constants), func(i uint32) Constant { return Constant{f, i} })
}

func (f *File) Issues() iter.Seq[Issue] {
	return all(len(f.issues), func(i uint32) Issue { return Issue{f, i} })
}

type ClassLike struct {
	f *File
	i uint32
}

func (c ClassLike) r() *classRecord { return &c.f.classes[c.i] }

func (c ClassLike) File() *File                  { return c.f }
func (c ClassLike) Name() string                 { return c.f.str(c.r().name) }
func (c ClassLike) Kind() symbols.ClassKind      { return c.r().kind }
func (c ClassLike) Flags() symbols.Flags         { return c.r().flags }
func (c ClassLike) Doc() DocFlags                { return c.r().docFlags }
func (c ClassLike) Span() ast.Span               { return c.r().span }
func (c ClassLike) NameSpan() ast.Span           { return c.r().nameSpan }
func (c ClassLike) Parent() string               { return c.f.str(c.r().parent) }
func (c ClassLike) Interfaces() iter.Seq[string] { return c.f.nameList(c.r().interfaces) }
func (c ClassLike) Traits() iter.Seq[string]     { return c.f.nameList(c.r().traits) }
func (c ClassLike) Mixins() iter.Seq[types.Type] { return c.f.typeList(c.r().mixins) }
func (c ClassLike) Backing() types.Type          { return c.f.typ(c.r().backing) }

func (c ClassLike) Templates() iter.Seq[Template] {
	return span(c.r().templates, func(i uint32) Template { return Template{c.f, i} })
}

func (c ClassLike) Inherits() iter.Seq[Inherit] {
	return span(c.r().inherits, func(i uint32) Inherit { return Inherit{c.f, i} })
}

func (c ClassLike) Aliases() iter.Seq[Alias] {
	return span(c.r().aliases, func(i uint32) Alias { return Alias{c.f, i} })
}

func (c ClassLike) Adaptations() iter.Seq[Adaptation] {
	return span(c.r().adaptations, func(i uint32) Adaptation { return Adaptation{c.f, i} })
}

func (c ClassLike) Members() iter.Seq[Member] {
	return span(c.r().members, func(i uint32) Member { return Member{c.f, i, classMembers} })
}

type memberList uint8

const (
	classMembers memberList = iota
	fileFunctions
)

type Member struct {
	f    *File
	i    uint32
	from memberList
}

func (m Member) r() *memberRecord {
	if m.from == fileFunctions {
		return &m.f.functions[m.i]
	}
	return &m.f.members[m.i]
}

func (m Member) File() *File                       { return m.f }
func (m Member) Name() string                      { return m.f.str(m.r().name) }
func (m Member) Kind() symbols.MemberKind          { return m.r().kind }
func (m Member) Visibility() symbols.Visibility    { return m.r().visibility }
func (m Member) SetVisibility() symbols.Visibility { return m.r().setVisibility }
func (m Member) Origin() Origin                    { return m.r().origin }
func (m Member) Flags() symbols.Flags              { return m.r().flags }
func (m Member) Doc() DocFlags                     { return m.r().docFlags }
func (m Member) Body() BodyFlags                   { return m.r().body }
func (m Member) Span() ast.Span                    { return m.r().span }
func (m Member) NameSpan() ast.Span                { return m.r().nameSpan }
func (m Member) Native() types.Type                { return m.f.typ(m.r().native) }
func (m Member) DocType() types.Type               { return m.f.typ(m.r().docType) }
func (m Member) Value() types.Type                 { return m.f.typ(m.r().value) }
func (m Member) SelfOut() types.Type               { return m.f.typ(m.signature().selfOut) }
func (m Member) Throws() iter.Seq[types.Type]      { return m.f.typeList(m.signature().throws) }

func (m Member) signature() signatureRecord {
	if i := m.r().signature; i > 0 {
		return m.f.signatures[i-1]
	}
	return signatureRecord{}
}

func (m Member) Type() types.Type {
	if doc := m.DocType(); !doc.IsNil() {
		return doc
	}
	return m.Native()
}

func (m Member) Params() iter.Seq[Param] {
	return span(m.r().params, func(i uint32) Param { return Param{m.f, i} })
}

func (m Member) Templates() iter.Seq[Template] {
	return span(m.signature().templates, func(i uint32) Template { return Template{m.f, i} })
}

func (m Member) Assertions() iter.Seq[Assertion] {
	return span(m.signature().asserts, func(i uint32) Assertion { return Assertion{m.f, i} })
}

type Param struct {
	f *File
	i uint32
}

func (p Param) r() *paramRecord { return &p.f.params[p.i] }

func (p Param) Name() string            { return p.f.str(p.r().name) }
func (p Param) Flags() symbols.Flags    { return p.r().flags }
func (p Param) Span() ast.Span          { return p.r().span }
func (p Param) Native() types.Type      { return p.f.typ(p.r().native) }
func (p Param) DocType() types.Type     { return p.f.typ(p.r().docType) }
func (p Param) Out() types.Type         { return p.f.typ(p.r().out) }
func (p Param) ClosureThis() types.Type { return p.f.typ(p.r().closureThis) }
func (p Param) Default() types.Type     { return p.f.typ(p.r().def) }

func (p Param) Type() types.Type {
	if doc := p.DocType(); !doc.IsNil() {
		return doc
	}
	return p.Native()
}

type Template struct {
	f *File
	i uint32
}

func (t Template) r() *templateRecord { return &t.f.templates[t.i] }

func (t Template) Name() string             { return t.f.str(t.r().name) }
func (t Template) Bound() types.Type        { return t.f.typ(t.r().bound) }
func (t Template) Default() types.Type      { return t.f.typ(t.r().def) }
func (t Template) Variance() types.Variance { return t.r().variance }

type Inherit struct {
	f *File
	i uint32
}

func (h Inherit) r() *inheritRecord { return &h.f.inherits[h.i] }

func (h Inherit) Name() string               { return h.f.str(h.r().name) }
func (h Inherit) Kind() InheritKind          { return h.r().kind }
func (h Inherit) Args() iter.Seq[types.Type] { return h.f.typeList(h.r().args) }
func (h Inherit) NumArgs() int               { return int(h.r().args.count) }
func (h Inherit) Arg(i int) types.Type       { return h.f.typ(h.f.ids[h.r().args.first+uint32(i)]) }

type Alias struct {
	f *File
	i uint32
}

func (a Alias) Name() string     { return a.f.str(a.f.aliases[a.i].name) }
func (a Alias) Type() types.Type { return a.f.typ(a.f.aliases[a.i].typ) }

type Adaptation struct {
	f *File
	i uint32
}

func (a Adaptation) r() *adaptationRecord { return &a.f.adaptations[a.i] }

func (a Adaptation) Trait() string                          { return a.f.str(a.r().trait) }
func (a Adaptation) Method() string                         { return a.f.str(a.r().method) }
func (a Adaptation) Alias() string                          { return a.f.str(a.r().alias) }
func (a Adaptation) InsteadOf() iter.Seq[string]            { return a.f.nameList(a.r().insteadOf) }
func (a Adaptation) Visibility() (symbols.Visibility, bool) { return a.r().visibility, a.r().changes }

type Assertion struct {
	f *File
	i uint32
}

func (a Assertion) r() *assertRecord { return &a.f.asserts[a.i] }

func (a Assertion) Target() string   { return a.f.str(a.r().target) }
func (a Assertion) Type() types.Type { return a.f.typ(a.r().typ) }
func (a Assertion) Kind() AssertKind { return a.r().kind }
func (a Assertion) Negated() bool    { return a.r().negated }
func (a Assertion) Equality() bool   { return a.r().equality }

type Constant struct {
	f *File
	i uint32
}

func (c Constant) r() *constantRecord { return &c.f.constants[c.i] }

func (c Constant) Name() string        { return c.f.str(c.r().name) }
func (c Constant) Value() types.Type   { return c.f.typ(c.r().value) }
func (c Constant) DocType() types.Type { return c.f.typ(c.r().docType) }
func (c Constant) Span() ast.Span      { return c.r().span }
func (c Constant) NameSpan() ast.Span  { return c.r().nameSpan }

func (c Constant) Type() types.Type {
	if doc := c.DocType(); !doc.IsNil() {
		return doc
	}
	return c.Value()
}

type Issue struct {
	f *File
	i uint32
}

func (s Issue) Message() string { return s.f.str(s.f.issues[s.i].message) }
func (s Issue) Span() ast.Span  { return s.f.issues[s.i].span }
