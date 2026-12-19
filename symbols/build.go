package symbols

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/intern"
	"github.com/stubbedev/php-parser-go/internal/packed"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	pairArgs   = 2
	callBuffer = 64
	currentDir = token.TextCurrentDir
	parentDir  = token.TextParentDir
)

var calls = map[string]func(*builder, ast.Call){
	token.TextDefine:     (*builder).define,
	token.TextClassAlias: (*builder).classAlias,
}

var functionScopes = [ast.NumKinds]bool{ast.KindFunctionDecl: true, ast.KindMethod: true, ast.KindClosure: true, ast.KindArrowFunction: true}

type ClassDecl struct {
	Kind       ClassKind
	Name       ast.Identifier
	Span       ast.Span
	Doc        ast.Span
	Modifiers  ast.Nodes[ast.Modifier]
	Parent     ast.Name
	Extends    ast.Nodes[ast.Name]
	Implements ast.Nodes[ast.Name]
	Members    ast.Nodes[ast.Member]
	Backing    ast.Type
}

func ClassDeclOf(n ast.Node) (ClassDecl, bool) {
	read := classDecls[n.Kind()]
	if read == nil {
		return ClassDecl{}, false
	}
	return read(n), true
}

var classDecls = [ast.NumKinds]func(ast.Node) ClassDecl{
	ast.KindClassDecl: func(n ast.Node) ClassDecl {
		c := ast.Narrow[ast.ClassDecl](n)
		return ClassDecl{Kind: Class, Name: c.Name(), Span: c.Span(), Doc: c.Doc(), Modifiers: c.Modifiers(), Parent: c.Extends(), Implements: c.Implements(), Members: c.Members()}
	},
	ast.KindInterfaceDecl: func(n ast.Node) ClassDecl {
		i := ast.Narrow[ast.InterfaceDecl](n)
		return ClassDecl{Kind: Interface, Name: i.Name(), Span: i.Span(), Doc: i.Doc(), Extends: i.Extends(), Members: i.Members()}
	},
	ast.KindTraitDecl: func(n ast.Node) ClassDecl {
		t := ast.Narrow[ast.TraitDecl](n)
		return ClassDecl{Kind: Trait, Name: t.Name(), Span: t.Span(), Doc: t.Doc(), Members: t.Members()}
	},
	ast.KindEnumDecl: func(n ast.Node) ClassDecl {
		e := ast.Narrow[ast.EnumDecl](n)
		return ClassDecl{Kind: Enum, Name: e.Name(), Span: e.Span(), Doc: e.Doc(), Implements: e.Implements(), Members: e.Members(), Backing: e.BackingType()}
	},
}

type builder struct {
	src       string
	names     *names.Table
	top       consteval.Evaluator
	local     consteval.Evaluator
	scope     *consteval.Evaluator
	enterTop  func(ast.Node) bool
	enter     func(ast.Node) bool
	enterCall func(ast.Node) bool
	t         records
	text      []byte
	scratch   []consteval.Part
	guards    []guard
	interned  intern.Set
}

type guard struct {
	body ast.Span
	name string
}

var builders = sync.Pool{New: func() any {
	b := &builder{interned: intern.New()}
	b.enterTop, b.enter, b.enterCall = b.visitTop, b.visit, b.visitCall
	return b
}}

func Parse(src string, version token.Version) (*Table, error) {
	var table *Table
	err := parser.Inspect(src, version, func(tree *ast.File) {
		table = Build(tree, src, names.Resolve(tree, src))
	})
	return table, err
}

func Build(tree *ast.File, src string, table *names.Table) *Table {
	b := builders.Get().(*builder)
	defer b.release()
	b.src, b.names = src, table
	b.top, b.local = consteval.New(src, table), consteval.New(src, table)
	b.walk(tree.Program())
	l := b.t.layout(b.text)
	return l.table(l.pack(b.t.sections(), b.text), tree.Version, tree.Mode)
}

func (b *builder) release() {
	b.interned.Reset()
	b.src, b.names, b.scope = token.TextNone, nil, nil
	b.top, b.local = consteval.Evaluator{}, consteval.Evaluator{}
	b.t = records{
		classes: b.t.classes[:0], members: b.t.members[:0], params: b.t.params[:0], functions: b.t.functions[:0],
		constants: b.t.constants[:0], includes: b.t.includes[:0], aliases: b.t.aliases[:0], parts: b.t.parts[:0], names: b.t.names[:0],
	}
	clear(b.scratch[:cap(b.scratch)])
	clear(b.guards[:cap(b.guards)])
	b.text, b.scratch, b.guards = b.text[:0], b.scratch[:0], b.guards[:0]
	builders.Put(b)
}

func (b *builder) walk(program ast.Program) {
	for s := range program.TopLevel() {
		b.scope = &b.top
		ast.Walk(s, b.enterTop)
		b.top.Exec(s)
	}
}

func (b *builder) visitTop(n ast.Node) bool {
	if !functionScopes[n.Kind()] {
		return b.visit(n)
	}
	b.scope = &b.local
	ast.Walk(n, b.enter)
	b.scope = &b.top
	return false
}

func (b *builder) visit(n ast.Node) bool {
	kind := n.Kind()
	switch kind {
	case ast.KindInclude:
		b.include(ast.Narrow[ast.Include](n))
	case ast.KindFunctionDecl:
		b.function(ast.Narrow[ast.FunctionDecl](n))
	case ast.KindConst:
		b.constants(ast.Narrow[ast.Const](n))
	case ast.KindForeach:
		b.loop(ast.Narrow[ast.Foreach](n))
		return false
	default:
		if read := classDecls[kind]; read != nil {
			b.class(read(n))
			return true
		}
		b.runs(n)
	}
	return true
}

func (b *builder) loop(loop ast.Foreach) {
	outer := b.scope
	walker := b.enter
	if outer == &b.top {
		walker = b.enterTop
	}
	for _, part := range [...]ast.Expr{loop.Subject(), loop.Key(), loop.Value()} {
		if !part.IsNil() {
			ast.Walk(part, walker)
		}
	}
	iterations, unrolled := outer.Iterations(loop)
	for i := range iterations {
		b.scope = &iterations[i]
		ast.Walk(loop.Body(), b.enterCall)
	}
	b.scope = outer
	outer.EnterLoop(loop)
	if unrolled {
		ast.Walk(loop.Body(), func(n ast.Node) bool { return n.Kind() == ast.KindCall || walker(n) })
	} else {
		ast.Walk(loop.Body(), walker)
	}
}

func (b *builder) visitCall(n ast.Node) bool {
	if functionScopes[n.Kind()] {
		return false
	}
	b.runs(n)
	return true
}

func (b *builder) runs(n ast.Node) {
	switch n.Kind() {
	case ast.KindCall:
		b.call(ast.Narrow[ast.Call](n))
	case ast.KindIf:
		i := ast.Narrow[ast.If](n)
		b.guardWhenUndefined(i.Cond(), i.Then().Span())
		if name, ok := b.definedName(i.Cond()); ok && !i.Else().IsNil() {
			b.guards = append(b.guards, guard{i.Else().Span(), name})
		}
	case ast.KindElseIf:
		e := ast.Narrow[ast.ElseIf](n)
		b.guardWhenUndefined(e.Cond(), e.Body().Span())
	case ast.KindBinary:
		bin := ast.Narrow[ast.Binary](n)
		switch bin.Op() {
		case token.BooleanAnd, token.And:
			b.guardWhenUndefined(bin.Left(), bin.Right().Span())
		case token.BooleanOr, token.Or:
			if name, ok := b.definedName(bin.Left()); ok {
				b.guards = append(b.guards, guard{bin.Right().Span(), name})
			}
		}
	}
}

func (b *builder) guardWhenUndefined(cond ast.Expr, body ast.Span) {
	switch cond.Kind() {
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](cond.Node())
		if name, ok := b.definedName(u.Operand()); ok && u.Op() == token.Bang {
			b.guards = append(b.guards, guard{body, name})
		}
	case ast.KindBinary:
		bin := ast.Narrow[ast.Binary](cond.Node())
		if op := bin.Op(); op == token.BooleanAnd || op == token.And {
			b.guardWhenUndefined(bin.Left(), body)
			b.guardWhenUndefined(bin.Right(), body)
		}
	}
}

func (b *builder) definedName(e ast.Expr) (string, bool) {
	c, ok := ast.As[ast.Call](e)
	if !ok || c.Args().Args().Len() == 0 {
		return token.TextNone, false
	}
	if name, ok := b.callee(c); !ok || !strings.EqualFold(name, token.TextDefined) {
		return token.TextNone, false
	}
	return b.nameArg(c, 0)
}

func (b *builder) guarded(at ast.Span, name string) bool {
	found := false
	b.guards = slices.DeleteFunc(b.guards, func(g guard) bool {
		found = found || g.body.Start <= at.Start && at.End <= g.body.End && g.name == name
		return g.body.End <= at.Start
	})
	return found
}

func (b *builder) internString(s string) text {
	return b.internFrom(len(b.text), append(packed.Reserve(b.text, len(s)), s...))
}

func (b *builder) internFrom(start int, appended []byte) text {
	length := uint32(len(appended) - start)
	var at uint32
	b.text, at = b.interned.Dedupe(appended, start)
	return text{at: at, length: length}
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
		b.t.names = append(packed.Reserve(b.t.names, 1), b.internString(b.resolved(n)))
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

func (b *builder) class(p ClassDecl) {
	if p.Name.IsNil() {
		return
	}
	r := classRecord{kind: p.Kind, name: b.declared(p.Name), span: p.Span, nameSpan: p.Name.Span(), doc: p.Doc, backing: b.typeText(p.Backing)}
	_, _, r.flags = Modifiers(p.Modifiers)
	first := len(b.t.names)
	b.addName(p.Parent)
	b.nameList(p.Extends)
	r.extends = b.since(first, len(b.t.names))
	r.implements = b.nameList(p.Implements)
	r.members, r.traits = b.members(p.Members)
	b.t.classes = append(packed.Reserve(b.t.classes, 1), r)
}

var visibilities = [token.NumKinds]Visibility{token.Public: Public + 1, token.Protected: Protected + 1, token.Private: Private + 1}

func VisibilityOf(k token.Kind) (Visibility, bool) {
	v := visibilities[k]
	return v - 1, v != 0
}

func Modifiers(ms ast.Nodes[ast.Modifier]) (Visibility, Visibility, Flags) {
	vis, set, explicitSet := Public, Public, false
	var flags Flags
	for _, m := range ms.All() {
		if v, ok := VisibilityOf(m.Token()); ok {
			vis = v
			continue
		}
		switch m.Token() {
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
			b.method(ast.Narrow[ast.Method](m))
		case ast.KindProperty:
			b.property(ast.Narrow[ast.Property](m))
		case ast.KindClassConst:
			b.classConst(ast.Narrow[ast.ClassConst](m))
		case ast.KindEnumCase:
			c := ast.Narrow[ast.EnumCase](m)
			b.t.members = append(packed.Reserve(b.t.members, 1), memberRecord{kind: Case, name: b.identifier(c.Name()), span: c.Span(), nameSpan: c.Name().Span(), doc: c.Doc(), value: spanOf(c.Value())})
		case ast.KindTraitUse:
			b.nameList(ast.Narrow[ast.TraitUse](m).Traits())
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
	vis, set, flags := Modifiers(m.Modifiers())
	if m.ByRef() {
		flags |= ByRef
	}
	params := b.params(m.Params())
	b.t.members = append(packed.Reserve(b.t.members, 1), memberRecord{
		kind: Method, name: b.identifier(m.Name()), typ: b.typeText(m.ReturnType()), params: params,
		span: m.Span(), nameSpan: m.Name().Span(), doc: m.Doc(), visibility: vis, setVisibility: set, flags: flags,
	})
	if m.Name().IsNil() || !strings.EqualFold(m.Name().Span().Text(b.src), token.TextConstructor) {
		return
	}
	for _, p := range m.Params().All() {
		if p.Modifiers().Len() == 0 {
			continue
		}
		vis, set, flags := Modifiers(p.Modifiers())
		b.t.members = append(packed.Reserve(b.t.members, 1), memberRecord{
			kind: Property, name: b.variable(p.Var()), typ: b.typeText(p.Type()), span: p.Span(), nameSpan: spanOf(p.Var().Expr()),
			doc: p.Doc(), value: spanOf(p.Default()), visibility: vis, setVisibility: set, flags: flags | Promoted,
		})
	}
}

func (b *builder) params(ps ast.Nodes[ast.Param]) list {
	first := len(b.t.params)
	for _, p := range ps.All() {
		vis, _, flags := Modifiers(p.Modifiers())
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
		b.t.params = append(packed.Reserve(b.t.params, 1), paramRecord{name: b.variable(p.Var()), typ: b.typeText(p.Type()), span: p.Span(), value: spanOf(p.Default()), visibility: vis, flags: flags})
	}
	return b.since(first, len(b.t.params))
}

func (b *builder) property(p ast.Property) {
	vis, set, flags := Modifiers(p.Modifiers())
	typ := b.typeText(p.Type())
	for _, item := range p.Items().All() {
		b.t.members = append(packed.Reserve(b.t.members, 1), memberRecord{
			kind: Property, name: b.variable(item.Var()), typ: typ, span: p.Span(), nameSpan: spanOf(item.Var().Expr()),
			doc: p.Doc(), value: spanOf(item.Default()), visibility: vis, setVisibility: set, flags: flags,
		})
	}
}

func (b *builder) classConst(c ast.ClassConst) {
	vis, set, flags := Modifiers(c.Modifiers())
	typ := b.typeText(c.Type())
	for _, item := range c.Items().All() {
		b.t.members = append(packed.Reserve(b.t.members, 1), memberRecord{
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
	b.t.functions = append(packed.Reserve(b.t.functions, 1), functionRecord{
		name: b.declared(f.Name()), typ: b.typeText(f.ReturnType()), params: params,
		span: f.Span(), nameSpan: f.Name().Span(), doc: f.Doc(), flags: flags,
	})
}

func (b *builder) constants(c ast.Const) {
	for _, item := range c.Items().All() {
		if item.IsNil() || item.Name().IsNil() {
			continue
		}
		b.t.constants = append(packed.Reserve(b.t.constants, 1), constantRecord{
			name: b.declared(item.Name()), span: c.Span(), nameSpan: item.Name().Span(), doc: c.Doc(), value: spanOf(item.Value()), parts: b.valueParts(item.Value()),
		})
	}
}

func (b *builder) callee(c ast.Call) (string, bool) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return token.TextNone, false
	}
	r, ok := b.names.Lookup(fetch.Name().ID())
	return r.Effective(), ok
}

func (b *builder) call(c ast.Call) {
	name, ok := b.callee(c)
	if !ok {
		return
	}
	var buf [callBuffer]byte
	if decl := calls[string(token.AppendLowerASCII(buf[:0], name))]; decl != nil && c.Args().Args().Len() >= pairArgs {
		decl(b, c)
	}
}

func (b *builder) nameArg(c ast.Call, i int) (string, bool) {
	v, ok := b.scope.Eval(c.Args().Args().At(i).Value())
	if !ok {
		return token.TextNone, false
	}
	s, ok := v.Text()
	return strings.TrimPrefix(s, string(rune(token.CharBackslash))), ok
}

func (b *builder) define(c ast.Call) {
	name, ok := b.nameArg(c, 0)
	if !ok {
		return
	}
	args := c.Args().Args()
	var flags Flags
	if b.guarded(c.Span(), name) {
		flags |= Guarded
	}
	b.t.constants = append(packed.Reserve(b.t.constants, 1), constantRecord{
		name: b.internString(name), span: c.Span(), nameSpan: args.At(0).Value().Span(), value: spanOf(args.At(1).Value()),
		parts: b.valueParts(args.At(1).Value()), flags: flags,
	})
}

func (b *builder) classAlias(c ast.Call) {
	original, ok := b.nameArg(c, 0)
	if !ok {
		return
	}
	alias, ok := b.nameArg(c, 1)
	if !ok {
		return
	}
	b.t.aliases = append(packed.Reserve(b.t.aliases, 1), aliasRecord{name: b.internString(alias), original: b.internString(original), span: c.Span()})
}

func (b *builder) include(inc ast.Include) {
	r := includeRecord{kind: inc.Token(), span: inc.Span()}
	if v, ok := b.scope.Eval(inc.Operand()); ok {
		var p string
		r.base, p = includePath(v)
		r.path = b.internString(p)
		r.parts = b.parts(v)
	}
	b.t.includes = append(packed.Reserve(b.t.includes, 1), r)
}

func (b *builder) valueParts(e ast.Expr) list {
	v, ok := b.scope.Eval(e)
	if !ok {
		return list{}
	}
	return b.parts(v)
}

func (b *builder) parts(v consteval.Value) list {
	parts, ok := v.AppendParts(b.scratch[:0])
	b.scratch = parts
	if !ok {
		return list{}
	}
	first := len(b.t.parts)
	for _, p := range parts {
		b.t.parts = append(packed.Reserve(b.t.parts, 1), partRecord{text: b.internString(p.Text), kind: p.Kind})
	}
	return b.since(first, len(b.t.parts))
}

func includePath(v consteval.Value) (PathBase, string) {
	if v.Kind() == consteval.Composite {
		return Composite, token.TextNone
	}
	if p, ok := v.Path(); ok {
		return FromFile, filepath.Clean(p)
	}
	s, ok := v.Text()
	if !ok {
		return Dynamic, token.TextNone
	}
	return PathBaseOf(s), filepath.Clean(s)
}

func PathBaseOf(s string) PathBase {
	switch {
	case s == token.TextNone:
		return FromIncludePath
	case filepath.IsAbs(s) || os.IsPathSeparator(s[0]):
		return Absolute
	case under(s, currentDir) || under(s, parentDir):
		return FromWorkingDir
	}
	return FromIncludePath
}

func under(s, dir string) bool {
	rest, ok := strings.CutPrefix(s, dir)
	return ok && rest != token.TextNone && os.IsPathSeparator(rest[0])
}

func (b *builder) typeText(t ast.Type) text {
	if t.IsNil() {
		return text{}
	}
	return b.internFrom(len(b.text), b.writeType(b.text, t))
}

func (b *builder) writeType(dst []byte, t ast.Type) []byte {
	switch t.Kind() {
	case ast.KindNamedType:
		name := ast.Narrow[ast.NamedType](t).Name()
		if r, ok := b.names.Lookup(name.ID()); ok {
			return append(append(dst, token.CharBackslash), r.Name...)
		}
		return token.AppendLowerASCII(dst, name.Span().Text(b.src))
	case ast.KindNullableType:
		return b.writeType(append(dst, token.CharQuestion), ast.Narrow[ast.NullableType](t).Inner())
	case ast.KindUnionType:
		return b.writeTypes(dst, ast.Narrow[ast.UnionType](t).Types(), token.CharVerticalBar)
	case ast.KindIntersectionType:
		return b.writeTypes(dst, ast.Narrow[ast.IntersectionType](t).Types(), token.CharAmpersand)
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
