package analysis

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	factoryMethod      = "factory"
	newFactoryMethod   = "newFactory"
	factoryModel       = "model"
	appNamespace       = `App\`
	modelsNamespace    = `App\Models\`
	factoriesNamespace = `Database\Factories\`
	factorySuffix      = "Factory"
	countMethod        = "count"
	timesMethod        = "times"
	createMethod       = "create"
	makeMethod         = "make"
	createQuietly      = "createQuietly"
	factoryArgs        = 2
)

func (r *resolver) factoryReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Class: classModel, Name: factoryMethod}}, r.modelFactory},
		{[]analyzer.Callee{{Class: classFactory, Name: countMethod}, {Class: classFactory, Name: timesMethod}}, r.countFactory},
		{[]analyzer.Callee{{Class: classFactory, Name: createMethod}, {Class: classFactory, Name: makeMethod}, {Class: classFactory, Name: createQuietly}}, r.factoryCreate},
	}
}

func (r *resolver) modelFactory(c analyzer.Call) (types.Type, bool) {
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	factory, ok := r.factoryOf(k)
	if !ok {
		return types.Type{}, false
	}
	model := c.Arena.Named(k.Name(), types.Exact)
	if len(c.Args) > 0 && c.Args[0].Kind() != types.KindNull {
		return c.Arena.Named(factory, types.Exact, model, c.Arena.Int()), true
	}
	return c.Arena.Named(factory, types.Exact, model), true
}

func (r *resolver) factoryOf(k codex.Class) (string, bool) {
	f, ok := r.factories[k.Name()]
	if !ok {
		f = r.declaredFactory(k)
		r.factories[strings.Clone(k.Name())] = f
	}
	return f, f != token.TextNone
}

var factoryMethods = [...]string{newFactoryMethod, factoryMethod}

func (r *resolver) declaredFactory(k codex.Class) string {
	for _, name := range factoryMethods {
		look, ok := k.Method(name)
		if !ok {
			continue
		}
		if t := look.Type(r.arena); t.Kind() == types.KindNamed && !strings.EqualFold(t.Class(), classFactory) && r.cb.Extends(t.Class(), classFactory) {
			return strings.Clone(t.Class())
		}
	}
	relative, ok := strings.CutPrefix(k.Name(), modelsNamespace)
	if !ok {
		relative = strings.TrimPrefix(k.Name(), appNamespace)
	}
	f, ok := r.cb.Class(factoriesNamespace + relative + factorySuffix)
	if !ok {
		return token.TextNone
	}
	return strings.Clone(f.Name())
}

func (r *resolver) countFactory(c analyzer.Call) (types.Type, bool) {
	model, ok := r.factoryModel(c.Receiver)
	if !ok || len(c.Args) > 0 && c.Args[0].Kind() == types.KindNull {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Receiver.Class(), types.Exact, c.Arena.Import(model), c.Arena.Int()), true
}

func (r *resolver) factoryCreate(c analyzer.Call) (types.Type, bool) {
	model, ok := r.factoryModel(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	model = c.Arena.Import(model)
	if c.Receiver.Len() == factoryArgs {
		return c.Arena.Named(classEloquentCollect, types.Exact, c.Arena.Int(), model), true
	}
	return model, true
}

func (r *resolver) factoryModel(receiver types.Type) (types.Type, bool) {
	if receiver.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	if receiver.Len() > 0 && receiver.At(0).Kind() == types.KindNamed && !strings.EqualFold(receiver.At(0).Class(), classModel) {
		return receiver.At(0), true
	}
	model, ok := r.models[receiver.Class()]
	if !ok {
		model = r.declaredModel(receiver.Class())
		r.models[strings.Clone(receiver.Class())] = model
	}
	return model, !model.IsNil()
}

func (r *resolver) declaredModel(factory string) types.Type {
	k, ok := r.cb.Class(factory)
	if !ok {
		return types.Type{}
	}
	look, ok := k.Property(factoryModel)
	if !ok {
		return types.Type{}
	}
	if v := look.Member().Value(); v.Kind() == types.KindClassStringLit {
		return r.arena.Named(v.Class(), types.Exact)
	}
	return types.Type{}
}
