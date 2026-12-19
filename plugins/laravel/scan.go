package laravel

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	macroMethod    = "macro"
	castsName      = "casts"
	relHasOne      = "hasone"
	relHasMany     = "hasmany"
	relBelongsTo   = "belongsto"
	relBelongsToM  = "belongstomany"
	relMorphOne    = "morphone"
	relMorphMany   = "morphmany"
	relMorphToMany = "morphtomany"
	relMorphedBy   = "morphedbymany"
	relHasOneThru  = "hasonethrough"
	relHasManyThru = "hasmanythrough"
	macroArgs      = 2
	variablePrefix = string(rune(token.CharDollar))
)

var relationFactories = map[string]bool{
	relHasOne: true, relHasMany: true, relBelongsTo: true, relBelongsToM: true, relMorphOne: true,
	relMorphMany: true, relMorphToMany: true, relMorphedBy: true, relHasOneThru: true, relHasManyThru: true,
}

func (app *App) scan(f *discovery.File) { app.walk(f, f.Tree.Program().Node(), nil) }

func (app *App) walk(f *discovery.File, root ast.Node, params map[string]string) {
	ast.Walk(root, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			app.macro(f, f.ClassName(call.Class()), call.Name(), call.Args())
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			if v, ok := ast.As[ast.Variable](call.Object()); ok {
				app.macro(f, params[variable(v, f.Src)], call.Name(), call.Args())
			}
		case ast.KindMethod:
			m := ast.Narrow[ast.Method](n)
			if n.ID() != root.ID() && !m.Body().IsNil() {
				app.walk(f, n, paramClasses(f, m.Params()))
				return false
			}
		}
		if decl, ok := symbols.ClassDeclOf(n); ok && !decl.Name.IsNil() {
			if r, ok := f.Names.Lookup(decl.Name.ID()); ok {
				app.classDecl(f, r.Name, decl)
			}
		}
		return true
	})
}

func paramClasses(f *discovery.File, params ast.Nodes[ast.Param]) map[string]string {
	var classes map[string]string
	for _, p := range params.All() {
		named, ok := ast.As[ast.NamedType](p.Type())
		if !ok {
			continue
		}
		if r, ok := f.Names.Lookup(named.Name().ID()); ok {
			if classes == nil {
				classes = map[string]string{}
			}
			classes[variable(p.Var(), f.Src)] = r.Name
		}
	}
	return classes
}

func (app *App) macro(f *discovery.File, class string, method ast.Expr, list ast.ArgList) {
	called, ok := ast.As[ast.IdentifierExpr](method)
	args := list.Args()
	if class == token.TextNone || !ok || !strings.EqualFold(called.Span().Text(f.Src), macroMethod) || args.Len() != macroArgs {
		return
	}
	name, named := f.Text(args.At(0).Value())
	if !named {
		return
	}
	src := codex.Source{Text: f.Src, Names: f.Names}
	var sig types.Type
	switch fn := args.At(macroClosureArg).Value(); fn.Kind() {
	case ast.KindClosure:
		c := ast.Narrow[ast.Closure](fn)
		sig = app.signature(src, c.Params(), c.ReturnType())
	case ast.KindArrowFunction:
		c := ast.Narrow[ast.ArrowFunction](fn)
		sig = app.signature(src, c.Params(), c.ReturnType())
	default:
		sig = app.arena.Callable(types.CallableSpec{Form: types.Closure})
	}
	app.macros = append(app.macros, macro{class: strings.Clone(class), name: strings.Clone(name), signature: sig})
}

func (app *App) signature(src codex.Source, params ast.Nodes[ast.Param], ret ast.Type) types.Type {
	spec := types.CallableSpec{Form: types.Closure, Signature: true, Params: make([]types.Type, 0, params.Len())}
	for _, p := range params.All() {
		typ, _ := codex.NativeType(app.arena, p.Type(), src)
		spec.Params = append(spec.Params, app.arena.Param(types.ParamSpec{
			Type: typ, Name: variable(p.Var(), src.Text), ByRef: p.ByRef(), Variadic: p.Variadic(), Optional: !p.Default().IsNil(),
		}))
	}
	spec.Return, _ = codex.NativeType(app.arena, ret, src)
	return app.arena.Callable(spec)
}

func variable(v ast.Variable, src string) string {
	return strings.TrimPrefix(v.Span().Text(src), variablePrefix)
}

func (app *App) classDecl(f *discovery.File, class string, decl symbols.ClassDecl) {
	for _, m := range decl.Members.All() {
		if p, ok := ast.As[ast.Property](m); ok {
			for _, item := range p.Items().All() {
				if def, ok := ast.As[ast.Array](item.Default()); ok && variable(item.Var(), f.Src) == castsName {
					app.readCasts(f, class, def)
				}
			}
			continue
		}
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		name := method.Name().Span().Text(f.Src)
		for _, s := range method.Body().Stmts().All() {
			ret, ok := ast.As[ast.Return](s)
			if !ok {
				continue
			}
			if def, ok := ast.As[ast.Array](ret.Value()); ok && strings.EqualFold(name, castsName) {
				app.readCasts(f, class, def)
			}
			if related, ok := relatedModel(f, ret.Value()); ok {
				app.relations[member{strings.Clone(class), strings.Clone(strings.ToLower(name))}] = strings.Clone(related)
			}
		}
	}
}

func (app *App) readCasts(f *discovery.File, class string, a ast.Array) {
	for _, item := range a.Items().All() {
		attr, ok := f.Text(item.Key())
		cast, isText := f.Text(item.Value())
		if ok && isText {
			app.casts[member{strings.Clone(class), strings.Clone(attr)}] = strings.Clone(cast)
		}
	}
}

func relatedModel(f *discovery.File, x ast.Expr) (string, bool) {
	for {
		call, ok := ast.As[ast.MethodCall](x)
		if !ok {
			return token.TextNone, false
		}
		name, named := ast.As[ast.IdentifierExpr](call.Name())
		if v, isVar := ast.As[ast.Variable](call.Object()); isVar && named && variable(v, f.Src) == token.TextThis {
			args := call.Args().Args()
			if !relationFactories[strings.ToLower(name.Span().Text(f.Src))] || args.Len() == 0 {
				return token.TextNone, false
			}
			return f.Text(args.At(0).Value())
		}
		x = call.Object()
	}
}
