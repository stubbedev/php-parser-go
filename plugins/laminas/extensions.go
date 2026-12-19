package laminas

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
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
)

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
		ReturnTypes: extension.ReturnTypes([]extension.Return{
			{On: []analyzer.Callee{{Class: extension.ClassPsrContainer, Name: methodGet}, {Class: classServiceLocator, Name: methodBuild}}, Of: r.containerGet},
			{On: pluginCallees, Of: r.pluginGet},
			{On: extension.Callees(classDbAdapter, methodQuery), Of: dbQuery},
		}),
		Methods:    []analyzer.MethodsExtension{r},
		Properties: []analyzer.PropertiesExtension{r},
	}
}

func (r resolver) containerGet(c analyzer.Call) (types.Type, bool) {
	name, ok := extension.Text(extension.Arg(c, 0))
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
	name, ok := extension.Text(extension.Arg(c, 0))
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
				return extension.BoundCallable(dst, look, extension.Late(plugin))
			}
		}
	}
	return extension.Variadic(dst, pluginArgument, plugin)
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
