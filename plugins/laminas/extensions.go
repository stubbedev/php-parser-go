package laminas

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodGet      = "get"
	methodBuild    = "build"
	methodPlugin   = "plugin"
	methodQuery    = "query"
	methodCreate   = "createService"
	getterPrefix   = "get"
	wordSeparator  = "_"
	queryPrepare   = "prepare"
	queryExecute   = "execute"
	pluginArgument = "arguments"
	modeArg        = 1
	prototypeArg   = 2
	inlineParams   = 8
)

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

type resolver struct {
	cb  *codex.Codebase
	app *App
}

type pluginHost struct {
	class   string
	section section
}

var pluginHosts = [...]pluginHost{
	{classAbstractController, controllerPlugins},
	{classPhpRenderer, viewHelpers},
}

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := resolver{cb: cb, app: app}
	pluginCallees := make([]analyzer.Callee, 0, len(pluginHosts))
	for _, h := range pluginHosts {
		pluginCallees = append(pluginCallees, analyzer.Callee{Class: h.class, Name: methodPlugin})
	}
	return analyzer.Extensions{
		ReturnTypes: []analyzer.ReturnTypeExtension{
			returnExtension{[]analyzer.Callee{{Class: classContainer, Name: methodGet}, {Class: classServiceLocator, Name: methodBuild}}, r.containerGet},
			returnExtension{pluginCallees, r.pluginGet},
			returnExtension{[]analyzer.Callee{{Class: classDbAdapter, Name: methodQuery}}, dbQuery},
		},
		Methods:    []analyzer.MethodsExtension{r},
		Properties: []analyzer.PropertiesExtension{r},
	}
}

func literal(t types.Type) (string, bool) {
	if t.Kind() != types.KindStringLit && t.Kind() != types.KindClassStringLit {
		return token.TextNone, false
	}
	return t.Literal(), true
}

func (r resolver) containerGet(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	name, ok := literal(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	return r.service(c.Arena, r.managerOf(c.Callee.Class), name)
}

func (r resolver) managerOf(class string) section {
	k, ok := r.cb.Class(class)
	if !ok {
		return services
	}
	for s := services + 1; s < numSections; s++ {
		if k.Extends(sections[s].manager) {
			return s
		}
	}
	return services
}

func (r resolver) pluginGet(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	name, ok := literal(c.Args[0])
	s, hosted := r.hostOf(c.Callee.Class)
	if !ok || !hosted {
		return types.Type{}, false
	}
	return r.service(c.Arena, s, name)
}

func (r resolver) hostOf(class string) (section, bool) {
	k, ok := r.cb.Class(class)
	if !ok {
		return services, false
	}
	return hostSection(k)
}

func hostSection(k codex.Class) (section, bool) {
	for _, h := range pluginHosts {
		if k.Extends(h.class) {
			return h.section, true
		}
	}
	return services, false
}

func (r resolver) service(dst *types.Arena, s section, name string) (types.Type, bool) {
	g := &r.app.registries[s]
	target := name
	for range maxDepth {
		next, ok := g[aliases][target]
		if !ok {
			break
		}
		target = next
	}
	if class, ok := g[invokables][target]; ok {
		target = class
	}
	if k, ok := r.cb.Class(target); ok {
		return dst.Named(k.Name(), types.Exact), true
	}
	factory, ok := g[factories][target]
	if !ok {
		return types.Type{}, false
	}
	return r.created(dst, factory)
}

func (r resolver) created(dst *types.Arena, factory string) (types.Type, bool) {
	k, ok := r.cb.Class(factory)
	if !ok {
		return types.Type{}, false
	}
	for _, name := range [...]string{token.TextInvoke, methodCreate} {
		look, ok := k.Method(name)
		if !ok {
			continue
		}
		if t := look.Type(dst); specific(t) {
			return t, true
		}
	}
	return types.Type{}, false
}

func specific(t types.Type) bool {
	if t.IsNil() {
		return false
	}
	for i := range t.NumAtoms() {
		if kind := t.Atom(i).Kind(); kind == types.KindMixed || kind == types.KindObject {
			return false
		}
	}
	return true
}

func (r resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	s, ok := hostSection(x.Class)
	if !ok {
		return types.Type{}, false
	}
	plugin, ok := r.service(dst, s, x.Name)
	if !ok {
		return types.Type{}, false
	}
	return r.invocation(dst, plugin), true
}

func (r resolver) invocation(dst *types.Arena, plugin types.Type) types.Type {
	if plugin.Kind() == types.KindNamed {
		if k, ok := r.cb.Class(plugin.Class()); ok {
			if look, ok := k.Method(token.TextInvoke); ok {
				return signature(dst, look, plugin)
			}
		}
	}
	rest := [...]types.Type{dst.Param(types.ParamSpec{Type: dst.Mixed(types.MixedAny), Name: pluginArgument, Variadic: true, Optional: true})}
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: rest[:], Return: plugin})
}

type lateBinding struct{ self types.Type }

func (b lateBinding) bind(atom types.Type) (types.Type, bool) {
	if atom.Kind() == types.KindNamed && atom.Late() != types.Exact {
		return b.self, true
	}
	return atom, false
}

func signature(dst *types.Arena, look codex.Lookup, self types.Type) types.Type {
	bind := lateBinding{self}.bind
	m := look.Member()
	var buf [inlineParams]types.Type
	params := buf[:0]
	for i := range m.NumParams() {
		flags := m.Param(i).Flags()
		params = append(params, dst.Param(types.ParamSpec{
			Type: dst.Map(look.ParamType(dst, i), bind), Name: m.Param(i).Name(),
			ByRef: flags&symbols.ByRef != 0, Variadic: flags&symbols.Variadic != 0, Optional: flags&symbols.Optional != 0,
		}))
	}
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: dst.Map(look.Type(dst), bind)})
}

func (r resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classAbstractOptions) {
		return types.Type{}, false
	}
	look, ok := x.Class.Method(getterPrefix + strings.ReplaceAll(x.Name, wordSeparator, token.TextNone))
	if !ok {
		return types.Type{}, false
	}
	return look.Type(dst), true
}

func dbQuery(c analyzer.Call) (types.Type, bool) {
	dst := c.Arena
	if len(c.Args) <= modeArg {
		return dst.Named(classDbStatement, types.Exact), true
	}
	switch mode := c.Args[modeArg]; {
	case mode.Kind() == types.KindStringLit && mode.Literal() == queryPrepare:
		return dst.Named(classDbStatement, types.Exact), true
	case mode.Kind() == types.KindStringLit && mode.Literal() == queryExecute, parameters(mode):
		set := dst.Named(classDbResultSet, types.Exact)
		if len(c.Args) > prototypeArg && c.Args[prototypeArg].Kind() == types.KindNamed {
			set = dst.Import(c.Args[prototypeArg])
		}
		return dst.Union(set, dst.Named(classDbResult, types.Exact)), true
	}
	return types.Type{}, false
}

func parameters(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray, types.KindList, types.KindShape:
		return true
	case types.KindNamed:
		return strings.EqualFold(t.Class(), classDbParameters)
	}
	return false
}
