package codeigniter

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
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

type member struct {
	class, name string
}

type resolver struct {
	cb      *codex.Codebase
	app     *App
	arena   *types.Arena
	rows    map[string]types.Type
	models  map[string]string
	props   map[member]types.Type
	methods map[member]types.Type
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{
		cb: cb, app: app, arena: types.NewArena(), rows: map[string]types.Type{},
		props: map[member]types.Type{}, methods: map[member]types.Type{},
	}
	returns := append([]returnExtension{
		{[]analyzer.Callee{{Name: modelFunction}}, r.named(r.model)},
		{[]analyzer.Callee{{Name: configFunction}}, r.named(r.config)},
		{[]analyzer.Callee{{Name: serviceFunction}, {Name: singleService}}, r.service},
		{[]analyzer.Callee{{Class: classFactories, Name: getMethod}}, r.factory},
		{[]analyzer.Callee{{Class: classBaseModel, Name: findMethod}}, r.find},
		{[]analyzer.Callee{{Class: classBaseModel, Name: findAllMethod}}, r.findAll},
		{[]analyzer.Callee{{Class: classBaseModel, Name: firstMethod}}, r.first},
	}, requestReturns()...)
	out := analyzer.Extensions{Methods: []analyzer.MethodsExtension{r}, Properties: []analyzer.PropertiesExtension{r}}
	for _, e := range returns {
		out.ReturnTypes = append(out.ReturnTypes, e)
	}
	return out
}

func (r *resolver) existing(name string) (string, bool) {
	k, ok := r.cb.Class(name)
	if !ok {
		return token.TextNone, false
	}
	return k.Name(), true
}

func (r *resolver) model(name string) (string, bool) {
	if class, ok := r.existing(name); ok && strings.Contains(name, textBackslash) {
		return class, true
	}
	return r.existing(r.app.namespace + modelsNamespace + name)
}

func (r *resolver) config(name string) (string, bool) {
	if class, ok := r.existing(name); ok && strings.Contains(name, textBackslash) {
		return class, true
	}
	if class, ok := r.existing(configNamespace + name); ok {
		return class, true
	}
	return r.existing(frameworkConfigNS + name)
}

func classArg(t types.Type) (string, bool) {
	switch t.Kind() {
	case types.KindStringLit:
		return t.Literal(), true
	case types.KindClassStringLit:
		return t.Class(), true
	}
	return token.TextNone, false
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
	name, ok := classArg(arg)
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
