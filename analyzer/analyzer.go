package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	thisVariable       = "this"
	variablePrefix     = string(rune(token.CharDollar))
	memberSeparator    = token.TextDoubleColon
	namespaceSeparator = string(rune(token.CharBackslash))
)

type Input struct {
	Tree  *ast.File
	Src   string
	Names *names.Table
	Scan  *codex.File
}

type Analyzer struct {
	cb         *codex.Codebase
	check      *types.Checker
	own        *types.Arena
	arena      *types.Arena
	cases      enumCases
	severities [MaxCodes]Severity
	enabled    codeSet
	strict     Strictness
	hooks      hooks

	tree         *ast.File
	doc          phpdoc.Doc
	src          codex.Source
	file         *codex.File
	issues       []Issue
	pragmas      pragmas
	rec          *inspection
	strictTypes  bool
	fn           function
	quiet        int
	silent       codeSet
	closureThis  types.Type
	receiverOut  types.Type
	unknownFrom  int
	visitUnknown func(types.Type) bool
	outs         []written
	learned      []fact
	declared     []written
	exits        []exit
	flow         flow

	spare      []*scope
	params     []parameter
	pairs      []pairing
	argBuf     []argument
	typeBuf    []types.Type
	keyBuf     []byte
	expanded   map[types.Type]types.Type
	asserting  map[ast.NodeID]asserting
	signatures map[signatureKey][]parameter
	signed     []parameter
}

type function struct {
	subject   subject
	member    codex.Member
	class     codex.Class
	inClass   bool
	static    bool
	pure      bool
	yields    [2]types.Type
	returns   types.Type
	declared  types.Type
	body      ast.Block
	generator generator
	exits     int
}

type generator uint8

const (
	generatorUnknown generator = iota
	generatorNo
	generatorYes
)

func New(cb *codex.Codebase, cfg Config) *Analyzer {
	own := types.NewArena()
	a := &Analyzer{
		cb: cb, check: types.NewChecker(cb), own: own, arena: own, cases: enumCases{cb: cb},
		severities: cfg.Severities, enabled: cfg.enabled(), strict: cfg.Strict, hooks: newHooks(withBuiltins(cfg.Extensions)),
		expanded: map[types.Type]types.Type{}, asserting: map[ast.NodeID]asserting{}, signatures: map[signatureKey][]parameter{},
	}
	a.visitUnknown = a.collectUnknown
	return a
}

func (a *Analyzer) File(in Input) Result {
	a.own.Reset()
	a.arena = a.own
	a.run(in)
	return Result{issues: a.issues}
}

func (a *Analyzer) Inspect(in Input, dst *types.Arena) Result {
	a.arena = dst
	defer func() { a.arena = a.own }()
	rec := &inspection{tree: in.Tree, arena: dst, types: make([]types.ID, in.Tree.NumNodes())}
	a.rec = rec
	defer func() { a.rec = nil }()
	a.run(in)
	rec.finish()
	return Result{issues: append([]Issue(nil), a.issues...), inspection: rec}
}

func (a *Analyzer) run(in Input) {
	a.tree, a.issues, a.src, a.file, a.fn = in.Tree, a.issues[:0], codex.Source{Text: in.Src, Names: in.Names}, in.Scan, function{}
	clear(a.expanded)
	clear(a.asserting)
	a.hooks.noted = a.hooks.noted[:0]
	clear(a.signatures)
	a.signed = a.signed[:0]
	a.pragmas.parse(in.Tree, in.Src)
	a.strictTypes = a.declaresStrictTypes(in.Tree, in.Src)
	for i := range in.Scan.Issues() {
		a.report(named(InvalidDocblock, i.Span(), i.Message()))
	}
	top := a.fresh()
	top.set(argv, a.arena.List(a.arena.String(0), types.NonEmptySize))
	top.set(argc, a.arena.IntRange(types.Range{Min: 1, HasMin: true}))
	a.block(in.Tree.Program().Stmts(), top)
	a.release(top)
	if a.enabled.has(UnusedPragma) {
		for _, p := range a.pragmas.unused() {
			a.issues = append(a.issues, Issue{Code: UnusedPragma, Severity: a.severities[UnusedPragma], Span: p.span, name: p.span.Text(in.Src)})
		}
	}
}

var (
	silencedByIsset = codes(UndefinedVariable, PossiblyUndefinedVariable, NullPropertyAccess, PossiblyNullPropertyAccess, NonExistentProperty).union(offsetCodes)
	argumentCodes   = codes(InvalidArgument, PossiblyInvalidArgument)
	returnCodes     = codes(InvalidReturnStatement, PossiblyInvalidReturnStatement)
	classCodes      = codes(NonExistentClass)
)

func (a *Analyzer) report(i Issue) {
	if a.quiet > 0 || !a.enabled.has(i.Code) || a.silent.has(i.Code) || a.pragmas.suppress(i.Code, i.Span) {
		return
	}
	if a.repeated(i) {
		return
	}
	i.Severity = a.severities[i.Code]
	a.issues = append(a.issues, i)
}

const repeatWindow = 4

func (a *Analyzer) repeated(i Issue) bool {
	for j := len(a.issues) - 1; j >= max(0, len(a.issues)-repeatWindow); j-- {
		p := a.issues[j]
		if p.Code == i.Code && p.subject == i.subject && p.name == i.name && p.types == i.types && p.counts == i.counts && a.sameLine(p.Span, i.Span) {
			return true
		}
	}
	return false
}

func (a *Analyzer) sameLine(x, y ast.Span) bool {
	from, to := min(x.Start, y.Start), max(x.Start, y.Start)
	return strings.IndexByte(a.src.Text[from:to], token.CharNewline) < 0
}

func (a *Analyzer) silence(cs codeSet) codeSet {
	outer := a.silent
	a.silent = a.silent.union(cs)
	return outer
}

func (a *Analyzer) reports(cs codeSet) bool { return a.quiet == 0 && a.enabled.intersects(cs) }

func variableName(v ast.Variable, src string) string {
	return strings.TrimPrefix(v.Span().Text(src), variablePrefix)
}

func (a *Analyzer) paramType(t types.Type, flags symbols.Flags) types.Type {
	if t.IsNil() {
		t = a.arena.Mixed(types.MixedAny)
	}
	if flags&symbols.Variadic != 0 {
		return a.arena.List(t, types.MaybeEmpty)
	}
	return t
}

func (a *Analyzer) declaration(n ast.Node) bool {
	if decl, ok := symbols.ClassDeclOf(n); ok {
		if !decl.Name.IsNil() {
			a.classDecl(decl)
		}
		return true
	}
	if fd, ok := ast.As[ast.FunctionDecl](n); ok {
		a.functionDecl(fd)
		return true
	}
	return false
}

func (a *Analyzer) functionDecl(fd ast.FunctionDecl) {
	if fd.Name().IsNil() || fd.Body().IsNil() {
		return
	}
	for fn := range a.file.Functions() {
		if fn.Span() != fd.Span() {
			continue
		}
		a.functionGenerics(fn)
		a.docblockSignature(fn, memberHead(fn))
		s := a.fresh()
		for p := range fn.Params() {
			s.set(p.Name(), a.paramType(a.decided(a.arena.Import(p.Native()), a.arena.Import(p.Type()), p.Default()), p.Flags()))
		}
		a.body(function{subject: subject{name: fn.Name()}, member: fn, returns: fn.Type(), pure: fn.Doc()&codex.Pure != 0}, fd.Body(), s)
		a.release(s)
		return
	}
}

func (a *Analyzer) classDecl(decl symbols.ClassDecl) {
	name := decl.Name.Span().Text(a.src.Text)
	if r, ok := a.src.Names.Lookup(decl.Name.ID()); ok {
		name = r.Name
	}
	k, ok := a.cb.Class(name)
	if !ok || k.Decl().File() != a.file {
		return
	}
	outer := a.src.In
	a.src.In = codex.Enclosing{Self: k.Name(), Parent: k.Decl().Parent()}
	a.declarations(k, decl)
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		a.method(k, method)
	}
	a.src.In = outer
}

func (a *Analyzer) method(k codex.Class, m ast.Method) {
	name := m.Name().Span().Text(a.src.Text)
	look, ok := k.Method(name)
	if !ok {
		return
	}
	_, _, flags := symbols.Modifiers(m.Modifiers())
	f := function{
		subject: subject{class: k.Name(), name: name}, member: look.Member(), class: k, inClass: true, static: flags&symbols.Static != 0,
		returns: look.Type(a.arena), pure: look.Member().Doc()&codex.Pure != 0,
	}
	s := a.fresh()
	switch {
	case f.static:
	case k.Decl().Kind() == symbols.Trait:
		s.set(thisVariable, types.Type{})
	default:
		s.set(thisVariable, a.ownType(k))
	}
	for _, p := range a.lookupParams(k, look) {
		s.set(p.name, a.paramType(p.typ, p.flags))
	}
	a.body(f, m.Body(), s)
	a.release(s)
}

func (a *Analyzer) ownType(k codex.Class) types.Type {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for t := range k.Decl().Templates() {
		a.typeBuf = append(a.typeBuf, a.arena.Template(t.Name(), k.Name(), a.arena.Import(t.Bound())))
	}
	return a.arena.Named(k.Name(), types.This, a.typeBuf[mark:]...)
}

func (a *Analyzer) body(f function, body ast.Block, s *scope) {
	outer := a.fn
	f.body, f.generator, f.exits, f.declared, f.yields = body, generatorUnknown, len(a.exits), types.Type{}, [2]types.Type{}
	a.fn = f
	a.walkBody(body, s)
	a.fn = outer
}

func (a *Analyzer) generator() bool {
	if a.fn.generator == generatorUnknown {
		a.fn.generator = generatorNo
		if mayYield(a.fn.body.Span().Text(a.src.Text)) && generates(a.fn.body.Node()) {
			a.fn.generator = generatorYes
		}
	}
	return a.fn.generator == generatorYes
}

func mayYield(text string) bool {
	word := token.TextYield
	for i := 0; i+len(word) <= len(text); i++ {
		if token.LowerASCII(text[i]) == word[0] && strings.EqualFold(text[i:i+len(word)], word) {
			return true
		}
	}
	return false
}

func generates(n ast.Node) bool {
	found := false
	ast.Walk(n, func(c ast.Node) bool {
		switch c.Kind() {
		case ast.KindYield, ast.KindYieldFrom:
			found = true
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl:
			return c.ID() == n.ID()
		}
		return !found && !isDeclaration(c)
	})
	return found
}

func isDeclaration(n ast.Node) bool {
	_, ok := symbols.ClassDeclOf(n)
	return ok
}

type docScope struct {
	names *names.Table
	in    codex.Enclosing
	fn    *function
	arena *types.Arena
}

func (d docScope) Class(name string, at uint32) string { return d.names.Class(name, at) }
func (d docScope) Alias(string) (types.Type, bool)     { return types.Type{}, false }

func (d docScope) Template(name string) (types.Type, bool) {
	if d.fn.member != (codex.Member{}) {
		for t := range d.fn.member.Templates() {
			if t.Name() == name {
				return d.arena.Template(name, d.fn.templateOwner(), d.arena.Import(t.Bound())), true
			}
		}
	}
	if !d.fn.inClass {
		return types.Type{}, false
	}
	for t := range d.fn.class.Decl().Templates() {
		if t.Name() == name {
			return d.arena.Template(name, d.fn.class.Name(), d.arena.Import(t.Bound())), true
		}
	}
	return types.Type{}, false
}

func (f *function) templateOwner() string {
	if f.inClass {
		return f.class.Name() + memberSeparator + f.member.Name()
	}
	return f.member.Name()
}
func (d docScope) Self() string   { return d.in.Self }
func (d docScope) Parent() string { return d.in.Parent }

func (a *Analyzer) inlineVars(st ast.Stmt, out []written) []written {
	at, ok := a.tree.DocBefore(st.Span().Start)
	if !ok {
		return out
	}
	a.doc.Parse(a.src.Text, at)
	for t := range a.doc.TagsOf(phpdoc.TagVar) {
		if t.Variable.End == t.Variable.Start || t.Type.IsNil() {
			continue
		}
		typ, err := a.arena.FromDoc(t.Type, docScope{a.src.Names, a.src.In, &a.fn, a.arena})
		if err != nil {
			continue
		}
		out = append(out, written{strings.TrimPrefix(t.Variable.Text(a.src.Text), variablePrefix), typ})
	}
	return out
}

func (a *Analyzer) expand(t types.Type) types.Type {
	if t.IsNil() {
		return t
	}
	if e, ok := a.expanded[t]; ok {
		return e
	}
	e := a.arena.Evaluate(a.cb.Expand(a.arena, t))
	a.expanded[t] = e
	return e
}

const directiveStrictTypes = "strict_types"

func (a *Analyzer) declaresStrictTypes(tree *ast.File, src string) bool {
	for _, st := range tree.Program().Stmts().All() {
		d, ok := ast.As[ast.Declare](st)
		if !ok {
			continue
		}
		for _, directive := range d.Directives().All() {
			if strings.EqualFold(directive.Name().Span().Text(src), directiveStrictTypes) {
				lit, ok := ast.As[ast.Literal](directive.Value())
				if !ok {
					return false
				}
				value := codex.LiteralType(a.arena, lit, src)
				return value.Kind() == types.KindIntLit && value.IntValue() == 1
			}
		}
	}
	return false
}
