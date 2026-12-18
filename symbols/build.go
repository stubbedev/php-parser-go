package symbols

import (
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	constructorName = "__construct"
	defineName      = "define"
	defineArgs      = 2
)

type classParts struct {
	kind       ClassKind
	name       ast.Identifier
	span       ast.Span
	doc        ast.Span
	modifiers  ast.Nodes[ast.Modifier]
	parent     ast.Name
	extends    ast.Nodes[ast.Name]
	implements ast.Nodes[ast.Name]
	members    ast.Nodes[ast.Member]
	backing    ast.Type
}

func as[T ast.View[T]](n ast.Node) T {
	t, _ := ast.As[T](n)
	return t
}

var classDecls = [ast.NumKinds]func(ast.Node) classParts{
	ast.KindClassDecl: func(n ast.Node) classParts {
		c := as[ast.ClassDecl](n)
		return classParts{kind: Class, name: c.Name(), span: c.Span(), doc: c.Doc(), modifiers: c.Modifiers(), parent: c.Extends(), implements: c.Implements(), members: c.Members()}
	},
	ast.KindInterfaceDecl: func(n ast.Node) classParts {
		i := as[ast.InterfaceDecl](n)
		return classParts{kind: Interface, name: i.Name(), span: i.Span(), doc: i.Doc(), extends: i.Extends(), members: i.Members()}
	},
	ast.KindTraitDecl: func(n ast.Node) classParts {
		t := as[ast.TraitDecl](n)
		return classParts{kind: Trait, name: t.Name(), span: t.Span(), doc: t.Doc(), members: t.Members()}
	},
	ast.KindEnumDecl: func(n ast.Node) classParts {
		e := as[ast.EnumDecl](n)
		return classParts{kind: Enum, name: e.Name(), span: e.Span(), doc: e.Doc(), implements: e.Implements(), members: e.Members(), backing: e.BackingType()}
	},
}

type builder struct {
	src      string
	names    *names.Table
	t        Table
	text     []byte
	interned map[string]text
	scratch  []byte
}

var builders = sync.Pool{New: func() any { return &builder{interned: map[string]text{}} }}

func Build(tree *ast.File, src string, table *names.Table) *Table {
	b := builders.Get().(*builder)
	defer b.release()
	b.src, b.names = src, table
	ast.Walk(tree.Program(), b.visit)
	return &Table{
		version:   tree.Version,
		mode:      tree.Mode,
		classes:   slices.Clone(b.t.classes),
		members:   slices.Clone(b.t.members),
		params:    slices.Clone(b.t.params),
		functions: slices.Clone(b.t.functions),
		constants: slices.Clone(b.t.constants),
		names:     slices.Clone(b.t.names),
		text:      string(b.text),
	}
}

func (b *builder) release() {
	clear(b.interned)
	b.src, b.names = "", nil
	b.t = Table{
		classes: b.t.classes[:0], members: b.t.members[:0], params: b.t.params[:0],
		functions: b.t.functions[:0], constants: b.t.constants[:0], names: b.t.names[:0],
	}
	b.text, b.scratch = b.text[:0], b.scratch[:0]
	builders.Put(b)
}

func (b *builder) visit(n ast.Node) bool {
	if parts := classDecls[n.Kind()]; parts != nil {
		b.class(parts(n))
		return true
	}
	switch n.Kind() {
	case ast.KindFunctionDecl:
		b.function(as[ast.FunctionDecl](n))
	case ast.KindConst:
		b.constants(as[ast.Const](n))
	case ast.KindCall:
		b.define(as[ast.Call](n))
	}
	return true
}

func (b *builder) intern(s []byte) text {
	if t, ok := b.interned[string(s)]; ok {
		return t
	}
	t := text{at: uint32(len(b.text)), length: uint32(len(s))}
	b.text = append(b.text, s...)
	b.interned[string(s)] = t
	return t
}

func (b *builder) internString(s string) text {
	b.scratch = append(b.scratch[:0], s...)
	return b.intern(b.scratch)
}

func (b *builder) declared(id ast.Identifier) text {
	if r, ok := b.names.Lookup(id.ID()); ok {
		return b.internString(r.Name)
	}
	return b.internString(id.Span().Text(b.src))
}

func (b *builder) resolved(n ast.Name) string {
	if r, ok := b.names.Lookup(n.ID()); ok {
		return r.Name
	}
	return n.Span().Text(b.src)
}

func (b *builder) addName(n ast.Name) {
	if !n.IsNil() {
		b.t.names = append(b.t.names, b.internString(b.resolved(n)))
	}
}

func (b *builder) nameList(ns ast.Nodes[ast.Name]) list {
	first := len(b.t.names)
	for _, n := range ns.All() {
		b.addName(n)
	}
	return b.since(first, len(b.t.names))
}

func (b *builder) since(first, end int) list {
	return list{first: uint32(first), count: uint32(end - first)}
}

func (b *builder) class(p classParts) {
	if p.name.IsNil() {
		return
	}
	r := classRecord{kind: p.kind, name: b.declared(p.name), span: p.span, nameSpan: p.name.Span(), doc: p.doc, backing: b.typeText(p.backing)}
	_, _, r.flags = modifiers(p.modifiers)
	first := len(b.t.names)
	b.addName(p.parent)
	b.nameList(p.extends)
	r.extends = b.since(first, len(b.t.names))
	r.implements = b.nameList(p.implements)
	r.members, r.traits = b.members(p.members)
	b.t.classes = append(b.t.classes, r)
}

func modifiers(ms ast.Nodes[ast.Modifier]) (Visibility, Visibility, Flags) {
	vis, set, explicitSet := Public, Public, false
	var flags Flags
	for _, m := range ms.All() {
		switch m.Token() {
		case token.Protected:
			vis = Protected
		case token.Private:
			vis = Private
		case token.PublicSet:
			set, explicitSet = Public, true
		case token.ProtectedSet:
			set, explicitSet = Protected, true
		case token.PrivateSet:
			set, explicitSet = Private, true
		case token.Abstract:
			flags |= Abstract
		case token.Final:
			flags |= Final
		case token.Readonly:
			flags |= Readonly
		case token.Static:
			flags |= Static
		}
	}
	if !explicitSet {
		set = vis
	}
	return vis, set, flags
}

func (b *builder) members(ms ast.Nodes[ast.Member]) (list, list) {
	first, traits := len(b.t.members), len(b.t.names)
	for _, m := range ms.All() {
		switch m.Kind() {
		case ast.KindMethod:
			b.method(as[ast.Method](m.Node()))
		case ast.KindProperty:
			b.property(as[ast.Property](m.Node()))
		case ast.KindClassConst:
			b.classConst(as[ast.ClassConst](m.Node()))
		case ast.KindEnumCase:
			c := as[ast.EnumCase](m.Node())
			b.t.members = append(b.t.members, memberRecord{kind: Case, name: b.identifier(c.Name()), span: c.Span(), nameSpan: c.Name().Span(), doc: c.Doc(), value: spanOf(c.Value())})
		case ast.KindTraitUse:
			b.nameList(as[ast.TraitUse](m.Node()).Traits())
		}
	}
	return b.since(first, len(b.t.members)), b.since(traits, len(b.t.names))
}

func spanOf(e ast.Expr) ast.Span {
	if e.IsNil() {
		return ast.Span{}
	}
	return e.Span()
}

func (b *builder) identifier(id ast.Identifier) text {
	if id.IsNil() {
		return text{}
	}
	return b.internString(id.Span().Text(b.src))
}

func (b *builder) variable(v ast.Variable) text {
	if v.IsNil() {
		return text{}
	}
	return b.internString(strings.TrimPrefix(v.Span().Text(b.src), string(rune(token.CharDollar))))
}

func (b *builder) method(m ast.Method) {
	vis, set, flags := modifiers(m.Modifiers())
	if m.ByRef() {
		flags |= ByRef
	}
	params := b.params(m.Params())
	b.t.members = append(b.t.members, memberRecord{
		kind: Method, name: b.identifier(m.Name()), typ: b.typeText(m.ReturnType()), params: params,
		span: m.Span(), nameSpan: m.Name().Span(), doc: m.Doc(), visibility: vis, setVisibility: set, flags: flags,
	})
	if m.Name().IsNil() || !strings.EqualFold(m.Name().Span().Text(b.src), constructorName) {
		return
	}
	for _, p := range m.Params().All() {
		if p.Modifiers().Len() == 0 {
			continue
		}
		vis, set, flags := modifiers(p.Modifiers())
		b.t.members = append(b.t.members, memberRecord{
			kind: Property, name: b.variable(p.Var()), typ: b.typeText(p.Type()), span: p.Span(), nameSpan: spanOf(p.Var().Expr()),
			doc: p.Doc(), value: spanOf(p.Default()), visibility: vis, setVisibility: set, flags: flags | Promoted,
		})
	}
}

func (b *builder) params(ps ast.Nodes[ast.Param]) list {
	first := len(b.t.params)
	for _, p := range ps.All() {
		vis, _, flags := modifiers(p.Modifiers())
		if p.Modifiers().Len() > 0 {
			flags |= Promoted
		}
		if p.ByRef() {
			flags |= ByRef
		}
		if p.Variadic() {
			flags |= Variadic
		}
		if !p.Default().IsNil() {
			flags |= Optional
		}
		b.t.params = append(b.t.params, paramRecord{name: b.variable(p.Var()), typ: b.typeText(p.Type()), span: p.Span(), value: spanOf(p.Default()), visibility: vis, flags: flags})
	}
	return b.since(first, len(b.t.params))
}

func (b *builder) property(p ast.Property) {
	vis, set, flags := modifiers(p.Modifiers())
	typ := b.typeText(p.Type())
	for _, item := range p.Items().All() {
		b.t.members = append(b.t.members, memberRecord{
			kind: Property, name: b.variable(item.Var()), typ: typ, span: p.Span(), nameSpan: spanOf(item.Var().Expr()),
			doc: p.Doc(), value: spanOf(item.Default()), visibility: vis, setVisibility: set, flags: flags,
		})
	}
}

func (b *builder) classConst(c ast.ClassConst) {
	vis, set, flags := modifiers(c.Modifiers())
	typ := b.typeText(c.Type())
	for _, item := range c.Items().All() {
		b.t.members = append(b.t.members, memberRecord{
			kind: Constant, name: b.identifier(item.Name()), typ: typ, span: c.Span(), nameSpan: item.Name().Span(),
			doc: c.Doc(), value: spanOf(item.Value()), visibility: vis, setVisibility: set, flags: flags,
		})
	}
}

func (b *builder) function(f ast.FunctionDecl) {
	if f.Name().IsNil() {
		return
	}
	var flags Flags
	if f.ByRef() {
		flags |= ByRef
	}
	params := b.params(f.Params())
	b.t.functions = append(b.t.functions, functionRecord{
		name: b.declared(f.Name()), typ: b.typeText(f.ReturnType()), params: params,
		span: f.Span(), nameSpan: f.Name().Span(), doc: f.Doc(), flags: flags,
	})
}

func (b *builder) constants(c ast.Const) {
	for _, item := range c.Items().All() {
		if item.IsNil() || item.Name().IsNil() {
			continue
		}
		b.t.constants = append(b.t.constants, constantRecord{name: b.declared(item.Name()), span: c.Span(), nameSpan: item.Name().Span(), doc: c.Doc(), value: spanOf(item.Value())})
	}
}

func (b *builder) define(call ast.Call) {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok {
		return
	}
	if r, ok := b.names.Lookup(fetch.Name().ID()); !ok || !strings.EqualFold(r.Global(), defineName) {
		return
	}
	args := call.Args().Args()
	if args.Len() < defineArgs {
		return
	}
	name, value := args.At(0).Value(), args.At(1).Value()
	text, ok := ast.StringValue(name, b.src)
	if !ok {
		return
	}
	b.t.constants = append(b.t.constants, constantRecord{
		name: b.internString(strings.TrimPrefix(text, string(rune(token.CharBackslash)))), span: call.Span(), nameSpan: name.Span(), value: spanOf(value),
	})
}

func (b *builder) typeText(t ast.Type) text {
	if t.IsNil() {
		return text{}
	}
	b.scratch = b.writeType(b.scratch[:0], t)
	return b.intern(b.scratch)
}

func (b *builder) writeType(dst []byte, t ast.Type) []byte {
	switch t.Kind() {
	case ast.KindNamedType:
		name := as[ast.NamedType](t.Node()).Name()
		if r, ok := b.names.Lookup(name.ID()); ok {
			return append(append(dst, token.CharBackslash), r.Name...)
		}
		text := name.Span().Text(b.src)
		for i := range len(text) {
			dst = append(dst, token.LowerASCII(text[i]))
		}
		return dst
	case ast.KindNullableType:
		return b.writeType(append(dst, token.CharQuestion), as[ast.NullableType](t.Node()).Inner())
	case ast.KindUnionType:
		return b.writeTypes(dst, as[ast.UnionType](t.Node()).Types(), token.CharVerticalBar)
	case ast.KindIntersectionType:
		return b.writeTypes(dst, as[ast.IntersectionType](t.Node()).Types(), token.CharAmpersand)
	}
	return dst
}

func (b *builder) writeTypes(dst []byte, types ast.Nodes[ast.Type], sep byte) []byte {
	for i, t := range types.All() {
		if i > 0 {
			dst = append(dst, sep)
		}
		if t.Kind() == ast.KindIntersectionType {
			dst = b.writeType(append(dst, token.CharLeftParen), t)
			dst = append(dst, token.CharRightParen)
			continue
		}
		dst = b.writeType(dst, t)
	}
	return dst
}
