package analyzer

import (
	"fmt"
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
	thisVariable    = "this"
	variablePrefix  = string(rune(token.CharDollar))
	memberSeparator = token.TextDoubleColon
)

type Analyzer struct {
	tree   *ast.File
	doc    phpdoc.Doc
	cb     *codex.Codebase
	check  *types.Checker
	arena  *types.Arena
	src    codex.Source
	file   *codex.File
	issues []Issue
	fn     function
	quiet  int
	isset  int
	outs   []written
}

type function struct {
	name      string
	class     codex.Class
	inClass   bool
	static    bool
	returns   types.Type
	generator bool
}

func New(cb *codex.Codebase) *Analyzer {
	return &Analyzer{cb: cb, check: types.NewChecker(cb), arena: types.NewArena()}
}

func (a *Analyzer) File(tree *ast.File, src string, table *names.Table, file *codex.File) []Issue {
	a.arena.Reset()
	a.tree, a.issues, a.src, a.file, a.fn = tree, nil, codex.Source{Text: src, Names: table}, file, function{}
	for i := range file.Issues() {
		a.issues = append(a.issues, Issue{Code: InvalidDocblock, Span: i.Span(), Message: i.Message()})
	}
	var top scope
	top.set(argv, a.arena.List(a.arena.String(0), types.NonEmptySize))
	top.set(argc, a.arena.IntRange(types.Range{Min: 1, HasMin: true}))
	a.block(tree.Program().Stmts(), &top)
	return a.issues
}

var silencedByIsset = map[Code]bool{
	UndefinedVariable: true, PossiblyUndefinedVariable: true, NullPropertyAccess: true, PossiblyNullPropertyAccess: true,
}

func (a *Analyzer) report(code Code, at ast.Span, format string, args ...any) {
	if a.quiet > 0 || a.isset > 0 && silencedByIsset[code] {
		return
	}
	a.issues = append(a.issues, Issue{Code: code, Span: at, Message: fmt.Sprintf(format, args...)})
}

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
		var s scope
		for p := range fn.Params() {
			s.set(p.Name(), a.paramType(p.Type(), p.Flags()))
		}
		a.body(function{name: fn.Name(), returns: fn.Type()}, fd.Body(), &s)
		return
	}
}

func (a *Analyzer) classDecl(decl symbols.ClassDecl) {
	name := decl.Name.Span().Text(a.src.Text)
	if r, ok := a.src.Names.Lookup(decl.Name.ID()); ok {
		name = r.Name
	}
	k, ok := a.cb.Class(name)
	if !ok {
		return
	}
	outer := a.src.In
	a.src.In = codex.Enclosing{Self: k.Name(), Parent: k.Decl().Parent()}
	defer func() { a.src.In = outer }()
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		a.method(k, method)
	}
}

func (a *Analyzer) method(k codex.Class, m ast.Method) {
	name := m.Name().Span().Text(a.src.Text)
	look, ok := k.Method(name)
	if !ok {
		return
	}
	_, _, flags := symbols.Modifiers(m.Modifiers())
	f := function{name: k.Name() + memberSeparator + name, class: k, inClass: true, static: flags&symbols.Static != 0, returns: look.Type(a.arena)}
	var s scope
	switch {
	case f.static:
	case k.Decl().Kind() == symbols.Trait:
		s.set(thisVariable, types.Type{})
	default:
		s.set(thisVariable, a.arena.Named(k.Name(), types.This))
	}
	i := 0
	for p := range look.Params() {
		s.set(p.Name(), a.paramType(look.ParamType(a.arena, i), p.Flags()))
		i++
	}
	a.body(f, m.Body(), &s)
}

func (a *Analyzer) body(f function, body ast.Block, s *scope) {
	outer := a.fn
	f.generator = generates(body.Node())
	a.fn = f
	a.block(body.Stmts(), s)
	a.fn = outer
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
}

func (d docScope) Class(name string, at uint32) string { return d.names.Class(name, at) }
func (d docScope) Template(string) (types.Type, bool)  { return types.Type{}, false }
func (d docScope) Alias(string) (types.Type, bool)     { return types.Type{}, false }
func (d docScope) Self() string                        { return d.in.Self }
func (d docScope) Parent() string                      { return d.in.Parent }

func (a *Analyzer) inlineVars(st ast.Stmt) []written {
	at, ok := a.tree.DocBefore(st.Span().Start)
	if !ok {
		return nil
	}
	a.doc.Parse(a.src.Text, at)
	var out []written
	for t := range a.doc.TagsOf(phpdoc.TagVar) {
		if t.Variable.End == t.Variable.Start || t.Type.IsNil() {
			continue
		}
		typ, err := a.arena.FromDoc(t.Type, docScope{a.src.Names, a.src.In})
		if err != nil {
			continue
		}
		out = append(out, written{strings.TrimPrefix(t.Variable.Text(a.src.Text), variablePrefix), typ})
	}
	return out
}
