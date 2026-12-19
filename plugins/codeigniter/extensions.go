package codeigniter

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	modelFunction   = "model"
	configFunction  = "config"
	serviceFunction = "service"
	singleService   = "single_service"
	getMethod       = "get"
	findMethod      = "find"
	findAllMethod   = "findAll"
	firstMethod     = "first"
	componentModels = "models"
	componentModel  = "model"
	componentConfig = configFunction
	returnTypeProp  = "returnType"
	tableProp       = "table"
	castsProp       = "casts"
	datamapProp     = "datamap"
	datesProp       = "dates"
	returnsArray    = "array"
	returnsObject   = "object"
	getterPrefix    = "get"
	privateGetter   = "_get"
	wordSeparators  = "_-"
	componentArg    = 0
	aliasArg        = 1
)

var serviceClasses = [...]string{classAppServices, classServices}

type resolver struct {
	cb      *codex.Codebase
	app     *App
	arena   *types.Arena
	rows    extension.Memo[types.Type]
	models  map[string]string
	props   extension.Members[types.Type]
	methods extension.Members[types.Type]
}

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{
		cb: cb, app: app, arena: types.NewArena(), rows: extension.Memo[types.Type]{},
		props: extension.Members[types.Type]{}, methods: extension.Members[types.Type]{},
	}
	return analyzer.Extensions{
		ReturnTypes: extension.ReturnTypes([]extension.Return{
			{On: []analyzer.Callee{{Name: modelFunction}}, Of: r.named(r.model)},
			{On: []analyzer.Callee{{Name: configFunction}}, Of: r.named(r.config)},
			{On: []analyzer.Callee{{Name: serviceFunction}, {Name: singleService}}, Of: r.service},
			{On: extension.Callees(classFactories, getMethod), Of: r.factory},
			{On: extension.Callees(classBaseModel, findMethod), Of: r.find},
			{On: extension.Callees(classBaseModel, findAllMethod), Of: r.findAll},
			{On: extension.Callees(classBaseModel, firstMethod), Of: r.first},
		}, requestReturns()),
		Methods: []analyzer.MethodsExtension{r}, Properties: []analyzer.PropertiesExtension{r},
	}
}

func (r *resolver) model(name string) (string, bool) {
	if class, ok := extension.Canonical(r.cb, name); ok && strings.Contains(name, token.TextNamespaceSeparator) {
		return class, true
	}
	return extension.Canonical(r.cb, r.app.namespace+modelsNamespace+name)
}

func (r *resolver) config(name string) (string, bool) {
	if class, ok := extension.Canonical(r.cb, name); ok && strings.Contains(name, token.TextNamespaceSeparator) {
		return class, true
	}
	if class, ok := extension.Canonical(r.cb, configNamespace+name); ok {
		return class, true
	}
	return extension.Canonical(r.cb, frameworkConfigNS+name)
}

func (r *resolver) named(resolve func(string) (string, bool)) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return types.Type{}, false
		}
		return r.resolved(c.Arena, resolve, c.Args[0])
	}
}

func (r *resolver) resolved(dst *types.Arena, resolve func(string) (string, bool), arg types.Type) (types.Type, bool) {
	name, ok := extension.Text(arg)
	if !ok {
		return types.Type{}, false
	}
	class, ok := resolve(name)
	if !ok {
		return dst.Null(), true
	}
	return dst.Named(class, types.Exact), true
}

func (r *resolver) factory(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) <= aliasArg || c.Args[componentArg].Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	switch strings.ToLower(c.Args[componentArg].Literal()) {
	case componentModels, componentModel:
		return r.resolved(c.Arena, r.model, c.Args[aliasArg])
	case componentConfig:
		return r.resolved(c.Arena, r.config, c.Args[aliasArg])
	}
	return types.Type{}, false
}

func (r *resolver) service(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	look, ok := r.serviceMethod(c.Args[0].Literal())
	if !ok {
		return c.Arena.Null(), true
	}
	return look.Type(c.Arena), true
}

func (r *resolver) serviceMethod(name string) (codex.Lookup, bool) {
	for _, class := range serviceClasses {
		k, ok := r.cb.Class(class)
		if !ok {
			continue
		}
		look, ok := k.Method(name)
		if ok && look.Member().Flags()&symbols.Static != 0 && look.Visibility() == symbols.Public && !strings.EqualFold(look.Declaring().Name(), classBaseService) {
			return look, true
		}
	}
	return codex.Lookup{}, false
}
