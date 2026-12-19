package symbols

import (
	"iter"
	"strings"
	"unsafe"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type ClassKind uint8

const (
	Class ClassKind = iota
	Interface
	Trait
	Enum
	numClassKinds
)

var classKindNames = [numClassKinds]string{Class: token.TextClass, Interface: token.TextInterface, Trait: token.TextTrait, Enum: token.TextEnum}

func (k ClassKind) String() string { return classKindNames[k] }

type MemberKind uint8

const (
	Method MemberKind = iota
	Property
	Constant
	Case
	numMemberKinds
)

const (
	nameMethod   = "method"
	nameProperty = "property"
	nameConstant = "constant"
)

var memberKindNames = [numMemberKinds]string{Method: nameMethod, Property: nameProperty, Constant: nameConstant, Case: token.TextCase}

func (k MemberKind) String() string { return memberKindNames[k] }

type Visibility uint8

const (
	Public Visibility = iota
	Protected
	Private
	numVisibilities
)

var visibilityNames = [numVisibilities]string{Public: token.TextPublic, Protected: token.TextProtected, Private: token.TextPrivate}

func (v Visibility) String() string { return visibilityNames[v] }

type PathBase uint8

const (
	Dynamic PathBase = iota
	FromFile
	FromWorkingDir
	FromIncludePath
	Absolute
	Composite
	numPathBases
)

const (
	nameDynamic         = "dynamic"
	nameFromFile        = "from file"
	nameFromWorkingDir  = "from working dir"
	nameFromIncludePath = "from include path"
	nameAbsolute        = "absolute"
	nameComposite       = "composite"
)

var pathBaseNames = [numPathBases]string{
	Dynamic: nameDynamic, FromFile: nameFromFile, FromWorkingDir: nameFromWorkingDir, FromIncludePath: nameFromIncludePath, Absolute: nameAbsolute, Composite: nameComposite,
}

func (b PathBase) String() string { return pathBaseNames[b] }

type Flags uint16

const (
	Abstract Flags = 1 << iota
	Final
	Readonly
	Static
	ByRef
	Variadic
	Promoted
	Optional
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
	name       text
	extends    list
	implements list
	traits     list
	members    list
	backing    text
	span       ast.Span
	nameSpan   ast.Span
	doc        ast.Span
	kind       ClassKind
	_          uint8
	flags      Flags
}

type memberRecord struct {
	name          text
	typ           text
	params        list
	span          ast.Span
	nameSpan      ast.Span
	doc           ast.Span
	value         ast.Span
	kind          MemberKind
	visibility    Visibility
	setVisibility Visibility
	_             uint8
	flags         Flags
	_             uint16
}

type paramRecord struct {
	name       text
	typ        text
	span       ast.Span
	value      ast.Span
	visibility Visibility
	_          uint8
	flags      Flags
}

type functionRecord struct {
	name     text
	typ      text
	params   list
	span     ast.Span
	nameSpan ast.Span
	doc      ast.Span
	flags    Flags
	_        uint16
}

type partRecord struct {
	text text
	kind consteval.PartKind
	_    [3]uint8
}

type constantRecord struct {
	parts    list
	name     text
	span     ast.Span
	nameSpan ast.Span
	doc      ast.Span
	value    ast.Span
}

type includeRecord struct {
	parts list
	path  text
	span  ast.Span
	kind  token.Kind
	base  PathBase
	_     [2]uint8
}

type aliasRecord struct {
	name     text
	original text
	span     ast.Span
}

type records struct {
	classes   []classRecord
	members   []memberRecord
	params    []paramRecord
	functions []functionRecord
	constants []constantRecord
	includes  []includeRecord
	aliases   []aliasRecord
	parts     []partRecord
	names     []text
}

type Table struct {
	block   unsafe.Pointer
	text    string
	layout  layout
	version token.Version
	mode    lexer.Mode
}

func section[T any](t *Table, at int, n uint32) []T {
	if n == 0 {
		return nil
	}
	return unsafe.Slice((*T)(unsafe.Add(t.block, at)), n) //nolint:gosec // the block holds n records of T at this offset, as the layout cut it
}

func (t *Table) classes() []classRecord { return section[classRecord](t, 0, t.layout.classes) }

func (t *Table) members() []memberRecord {
	return section[memberRecord](t, t.layout.membersAt(), t.layout.members)
}

func (t *Table) params() []paramRecord {
	return section[paramRecord](t, t.layout.paramsAt(), t.layout.params)
}

func (t *Table) functions() []functionRecord {
	return section[functionRecord](t, t.layout.functionsAt(), t.layout.functions)
}

func (t *Table) constants() []constantRecord {
	return section[constantRecord](t, t.layout.constantsAt(), t.layout.constants)
}

func (t *Table) includes() []includeRecord {
	return section[includeRecord](t, t.layout.includesAt(), t.layout.includes)
}

func (t *Table) aliases() []aliasRecord {
	return section[aliasRecord](t, t.layout.aliasesAt(), t.layout.aliases)
}

func (t *Table) parts() []partRecord {
	return section[partRecord](t, t.layout.partsAt(), t.layout.parts)
}

func (t *Table) names() []text { return section[text](t, t.layout.namesAt(), t.layout.names) }

func (t *Table) records() records {
	return records{
		classes: t.classes(), members: t.members(), params: t.params(), functions: t.functions(), constants: t.constants(),
		includes: t.includes(), aliases: t.aliases(), parts: t.parts(), names: t.names(),
	}
}

func (t *Table) str(s text) string { return t.text[s.at : s.at+s.length] }

func (t *Table) strs(l list) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, s := range t.names()[l.first : l.first+l.count] {
			if !yield(t.str(s)) {
				return
			}
		}
	}
}

func (t *Table) partsOf(l list) []consteval.Part {
	if l.count == 0 {
		return nil
	}
	out := make([]consteval.Part, l.count)
	for i, p := range t.parts()[l.first : l.first+l.count] {
		out[i] = consteval.Part{Kind: p.kind, Text: t.str(p.text)}
	}
	return out
}

func each[V any](n uint32, view func(i uint32) V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for i := range n {
			if !yield(view(i)) {
				return
			}
		}
	}
}

func eachIn[V any](l list, view func(i uint32) V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for i := l.first; i < l.first+l.count; i++ {
			if !yield(view(i)) {
				return
			}
		}
	}
}

func (t *Table) Classes() iter.Seq[ClassSymbol] {
	return each(t.layout.classes, func(i uint32) ClassSymbol { return ClassSymbol{t, i} })
}

func (t *Table) Functions() iter.Seq[FunctionSymbol] {
	return each(t.layout.functions, func(i uint32) FunctionSymbol { return FunctionSymbol{t, i} })
}

func (t *Table) Constants() iter.Seq[ConstantSymbol] {
	return each(t.layout.constants, func(i uint32) ConstantSymbol { return ConstantSymbol{t, i} })
}

func (t *Table) Includes() iter.Seq[IncludeSymbol] {
	return each(t.layout.includes, func(i uint32) IncludeSymbol { return IncludeSymbol{t, i} })
}

func (t *Table) Aliases() iter.Seq[AliasSymbol] {
	return each(t.layout.aliases, func(i uint32) AliasSymbol { return AliasSymbol{t, i} })
}

func (t *Table) ClassAt(i uint32) ClassSymbol       { return ClassSymbol{t, i} }
func (t *Table) FunctionAt(i uint32) FunctionSymbol { return FunctionSymbol{t, i} }
func (t *Table) ConstantAt(i uint32) ConstantSymbol { return ConstantSymbol{t, i} }
func (t *Table) AliasAt(i uint32) AliasSymbol       { return AliasSymbol{t, i} }

func (t *Table) Class(name string) (ClassSymbol, bool) {
	for c := range t.Classes() {
		if strings.EqualFold(c.Name(), name) {
			return c, true
		}
	}
	return ClassSymbol{}, false
}

type ClassSymbol struct {
	t *Table
	i uint32
}

func (c ClassSymbol) r() *classRecord { return &c.t.classes()[c.i] }

func (c ClassSymbol) Name() string                 { return c.t.str(c.r().name) }
func (c ClassSymbol) Kind() ClassKind              { return c.r().kind }
func (c ClassSymbol) Flags() Flags                 { return c.r().flags }
func (c ClassSymbol) Span() ast.Span               { return c.r().span }
func (c ClassSymbol) NameSpan() ast.Span           { return c.r().nameSpan }
func (c ClassSymbol) Doc() ast.Span                { return c.r().doc }
func (c ClassSymbol) BackingType() string          { return c.t.str(c.r().backing) }
func (c ClassSymbol) Extends() iter.Seq[string]    { return c.t.strs(c.r().extends) }
func (c ClassSymbol) Implements() iter.Seq[string] { return c.t.strs(c.r().implements) }
func (c ClassSymbol) Traits() iter.Seq[string]     { return c.t.strs(c.r().traits) }

func (c ClassSymbol) Members() iter.Seq[MemberSymbol] {
	return eachIn(c.r().members, func(i uint32) MemberSymbol { return MemberSymbol{c.t, i} })
}

type MemberSymbol struct {
	t *Table
	i uint32
}

func (m MemberSymbol) r() *memberRecord { return &m.t.members()[m.i] }

func (m MemberSymbol) Name() string              { return m.t.str(m.r().name) }
func (m MemberSymbol) Kind() MemberKind          { return m.r().kind }
func (m MemberSymbol) Visibility() Visibility    { return m.r().visibility }
func (m MemberSymbol) SetVisibility() Visibility { return m.r().setVisibility }
func (m MemberSymbol) Flags() Flags              { return m.r().flags }
func (m MemberSymbol) Type() string              { return m.t.str(m.r().typ) }
func (m MemberSymbol) Span() ast.Span            { return m.r().span }
func (m MemberSymbol) NameSpan() ast.Span        { return m.r().nameSpan }
func (m MemberSymbol) Doc() ast.Span             { return m.r().doc }
func (m MemberSymbol) Value() ast.Span           { return m.r().value }

func (m MemberSymbol) Params() iter.Seq[ParamSymbol] {
	return eachIn(m.r().params, func(i uint32) ParamSymbol { return ParamSymbol{m.t, i} })
}

type ParamSymbol struct {
	t *Table
	i uint32
}

func (p ParamSymbol) r() *paramRecord { return &p.t.params()[p.i] }

func (p ParamSymbol) Name() string           { return p.t.str(p.r().name) }
func (p ParamSymbol) Type() string           { return p.t.str(p.r().typ) }
func (p ParamSymbol) Flags() Flags           { return p.r().flags }
func (p ParamSymbol) Visibility() Visibility { return p.r().visibility }
func (p ParamSymbol) Span() ast.Span         { return p.r().span }
func (p ParamSymbol) Default() ast.Span      { return p.r().value }

type FunctionSymbol struct {
	t *Table
	i uint32
}

func (f FunctionSymbol) r() *functionRecord { return &f.t.functions()[f.i] }

func (f FunctionSymbol) Name() string       { return f.t.str(f.r().name) }
func (f FunctionSymbol) ReturnType() string { return f.t.str(f.r().typ) }
func (f FunctionSymbol) Flags() Flags       { return f.r().flags }
func (f FunctionSymbol) Span() ast.Span     { return f.r().span }
func (f FunctionSymbol) NameSpan() ast.Span { return f.r().nameSpan }
func (f FunctionSymbol) Doc() ast.Span      { return f.r().doc }

func (f FunctionSymbol) Params() iter.Seq[ParamSymbol] {
	return eachIn(f.r().params, func(i uint32) ParamSymbol { return ParamSymbol{f.t, i} })
}

type ConstantSymbol struct {
	t *Table
	i uint32
}

func (c ConstantSymbol) r() *constantRecord { return &c.t.constants()[c.i] }

func (c ConstantSymbol) Name() string       { return c.t.str(c.r().name) }
func (c ConstantSymbol) Span() ast.Span     { return c.r().span }
func (c ConstantSymbol) NameSpan() ast.Span { return c.r().nameSpan }
func (c ConstantSymbol) Doc() ast.Span      { return c.r().doc }
func (c ConstantSymbol) Value() ast.Span    { return c.r().value }

func (c ConstantSymbol) Parts() []consteval.Part { return c.t.partsOf(c.r().parts) }

type IncludeSymbol struct {
	t *Table
	i uint32
}

func (s IncludeSymbol) r() *includeRecord { return &s.t.includes()[s.i] }

func (s IncludeSymbol) Kind() token.Kind { return s.r().kind }
func (s IncludeSymbol) Base() PathBase   { return s.r().base }
func (s IncludeSymbol) Path() string     { return s.t.str(s.r().path) }
func (s IncludeSymbol) Span() ast.Span   { return s.r().span }

func (s IncludeSymbol) Parts() []consteval.Part { return s.t.partsOf(s.r().parts) }

type AliasSymbol struct {
	t *Table
	i uint32
}

func (a AliasSymbol) r() *aliasRecord { return &a.t.aliases()[a.i] }

func (a AliasSymbol) Name() string     { return a.t.str(a.r().name) }
func (a AliasSymbol) Original() string { return a.t.str(a.r().original) }
func (a AliasSymbol) Span() ast.Span   { return a.r().span }
