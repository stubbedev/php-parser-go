package cakephp

import (
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	findMethod       = "find"
	getTargetMethod  = "getTarget"
	fetchTableMethod = "fetchTable"
	getMethod        = "get"
	loadComponent    = "loadComponent"
	loadHelper       = "loadHelper"
	templateEntity   = "TEntity"
	entityArg        = 1
	defaultTableProp = "defaultTable"
	entityClassProp  = "_entityClass"
	tableNameProp    = "_table"
	findByPrefix     = "findBy"
	findAllByPrefix  = "findAllBy"
	accessorPrefix   = "_get"
	magicArguments   = "args"
)

type member struct {
	class, name string
}

type resolver struct {
	cb       *codex.Codebase
	app      *App
	arena    *types.Arena
	names    map[registered]string
	entities map[string]string
	tablesOf map[string]string
	rebound  map[member]types.Type
	props    map[member]types.Type
	methods  map[member]types.Type
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{
		cb: cb, app: app, arena: types.NewArena(), names: map[registered]string{}, entities: map[string]string{},
		rebound: map[member]types.Type{}, props: map[member]types.Type{}, methods: map[member]types.Type{},
	}
	return analyzer.Extensions{
		ReturnTypes: []analyzer.ReturnTypeExtension{
			returnExtension{[]analyzer.Callee{{Class: classTable}}, r.tableReturn},
			returnExtension{[]analyzer.Callee{{Class: classAssociation, Name: findMethod}}, r.associationFind},
			returnExtension{[]analyzer.Callee{{Class: classAssociation, Name: getTargetMethod}}, r.associationTarget},
			returnExtension{[]analyzer.Callee{{Class: classLocatorAware, Name: fetchTableMethod}}, r.fetchTable},
			returnExtension{[]analyzer.Callee{{Class: classLocator, Name: getMethod}}, r.registered(tables)},
			returnExtension{[]analyzer.Callee{{Class: classController, Name: loadComponent}}, r.registered(components)},
			returnExtension{[]analyzer.Callee{{Class: classView, Name: loadHelper}}, r.registered(helpers)},
		},
		Methods:    []analyzer.MethodsExtension{r},
		Properties: []analyzer.PropertiesExtension{r},
	}
}

func (r *resolver) tableReturn(c analyzer.Call) (types.Type, bool) {
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	return imported(c.Arena, r.reboundReturn(k, c.Callee.Name))
}

func imported(dst *types.Arena, t types.Type) (types.Type, bool) {
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) reboundReturn(k codex.Class, method string) types.Type {
	key := member{k.Name(), method}
	t, ok := r.rebound[key]
	if !ok {
		t = r.rebind(k, method)
		r.rebound[member{strings.Clone(key.class), strings.Clone(method)}] = t
	}
	return t
}

func (r *resolver) rebind(k codex.Class, method string) types.Type {
	if _, ok := r.declaredEntity(k); ok {
		return types.Type{}
	}
	entity, ok := r.entity(k)
	if !ok {
		return types.Type{}
	}
	look, ok := k.Method(method)
	if !ok || !strings.EqualFold(look.Declaring().Name(), classTable) {
		return types.Type{}
	}
	e := r.arena.Named(entity, types.Exact)
	found := false
	out := r.arena.Map(look.Member().Type(), func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindTemplate && atom.Name() == templateEntity && strings.EqualFold(atom.Owner(), classTable) {
			found = true
			return e, true
		}
		return types.Type{}, false
	})
	if !found || types.HasTemplate(out) {
		return types.Type{}
	}
	return out
}

func (r *resolver) target(receiver types.Type) (codex.Class, bool) {
	if receiver.Kind() != types.KindNamed || receiver.Len() == 0 || receiver.At(0).Kind() != types.KindNamed {
		return codex.Class{}, false
	}
	k, ok := r.cb.Class(receiver.At(0).Class())
	if !ok || strings.EqualFold(k.Name(), classTable) {
		return codex.Class{}, false
	}
	return k, true
}

func (r *resolver) associationFind(c analyzer.Call) (types.Type, bool) {
	k, ok := r.target(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return imported(c.Arena, r.reboundReturn(k, c.Callee.Name))
}

func (r *resolver) associationTarget(c analyzer.Call) (types.Type, bool) {
	k, ok := r.target(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}

func (r *resolver) registered(in registry) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit {
			return types.Type{}, false
		}
		class, ok := r.lookup(in, c.Args[0].Literal())
		if !ok {
			return types.Type{}, false
		}
		return c.Arena.Named(class, types.Exact), true
	}
}

func (r *resolver) fetchTable(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) > 0 && c.Args[0].Kind() != types.KindNull {
		return r.registered(tables)(c)
	}
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	_, class, ok := r.defaultTable(k)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(class, types.Exact), true
}

func (r *resolver) defaultTable(k codex.Class) (alias, class string, ok bool) {
	if look, found := k.Property(defaultTableProp); found {
		if v := look.Member().Value(); v.Kind() == types.KindStringLit {
			_, alias = pluginSplit(v.Literal())
			class, ok = r.lookup(tables, v.Literal())
			return alias, class, ok
		}
	}
	if !k.Extends(classController) {
		return token.TextNone, token.TextNone, false
	}
	name := k.Name()
	namespace := name[:max(strings.LastIndexByte(name, token.CharBackslash), 0)]
	base, _, found := strings.CutLast(namespace, dirController)
	if !found {
		return token.TextNone, token.TextNone, false
	}
	alias = strings.TrimSuffix(shortName(name), suffixControl)
	class = r.existing(base + textBackslash + dirModelTable + textBackslash + alias + suffixTable)
	return alias, class, class != token.TextNone
}

func (r *resolver) entity(k codex.Class) (string, bool) {
	e, ok := r.entities[k.Name()]
	if !ok {
		e = strings.Clone(r.entityOf(k))
		r.entities[strings.Clone(k.Name())] = e
	}
	return e, e != token.TextNone
}

func (r *resolver) entityOf(k codex.Class) string {
	if class, ok := r.declaredEntity(k); ok {
		return r.existing(class)
	}
	for t := range r.discovered(k) {
		if t.entity != token.TextNone {
			class, _ := r.lookup(entities, t.entity)
			return class
		}
	}
	if look, ok := k.Property(entityClassProp); ok {
		switch v := look.Member().Value(); v.Kind() {
		case types.KindClassStringLit:
			return r.existing(v.Class())
		case types.KindStringLit:
			class, _ := r.lookup(entities, v.Literal())
			return class
		}
	}
	name := k.Name()
	at := strings.LastIndex(name, tableNeedle+textBackslash)
	if at < 0 {
		return token.TextNone
	}
	base := strings.TrimSuffix(name[at+len(tableNeedle)+1:], suffixTable)
	prefix := name[:at] + textBackslash + dirModelEntity + textBackslash
	if class := r.existing(prefix + singular(base)); class != token.TextNone {
		return class
	}
	return r.existing(prefix + base)
}

func (r *resolver) declaredEntity(k codex.Class) (string, bool) {
	args, _ := k.ArgsOf(classTable)
	if len(args) <= entityArg || args[entityArg].Kind() != types.KindNamed || strings.EqualFold(args[entityArg].Class(), classEntityInterface) {
		return token.TextNone, false
	}
	return args[entityArg].Class(), true
}

func (r *resolver) discovered(k codex.Class) iter.Seq[*table] {
	return func(yield func(*table) bool) {
		if t, ok := r.app.tables[k.Name()]; ok && !yield(t) {
			return
		}
		for a := range k.Ancestors() {
			if t, ok := r.app.tables[a.Name()]; ok && a.Name() != k.Name() && !yield(t) {
				return
			}
		}
	}
}

func (r *resolver) dbTable(k codex.Class) string {
	for t := range r.discovered(k) {
		if t.name != token.TextNone {
			return t.name
		}
	}
	if look, ok := k.Property(tableNameProp); ok {
		if v := look.Member().Value(); v.Kind() == types.KindStringLit {
			return v.Literal()
		}
	}
	return underscore(strings.TrimSuffix(shortName(k.Name()), suffixTable))
}

func (r *resolver) tableOf(entity string) (codex.Class, bool) {
	if r.tablesOf == nil {
		r.tablesOf = map[string]string{}
		for _, name := range slices.Sorted(maps.Keys(r.app.tables)) {
			k, ok := r.cb.Class(name)
			if !ok {
				continue
			}
			if e, ok := r.entity(k); ok {
				if _, taken := r.tablesOf[e]; !taken {
					r.tablesOf[e] = name
				}
			}
		}
	}
	name, ok := r.tablesOf[entity]
	if !ok {
		return codex.Class{}, false
	}
	return r.cb.Class(name)
}

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	k := x.Class
	if k.Extends(classAssociation) {
		target, ok := r.target(x.Receiver)
		if !ok {
			return types.Type{}, false
		}
		k = target
	}
	key := member{k.Name(), x.Name}
	t, ok := r.props[key]
	if !ok {
		t = r.property(k, x.Name)
		r.props[member{strings.Clone(key.class), strings.Clone(x.Name)}] = t
	}
	return imported(dst, t)
}

type magicProperty struct {
	class    string
	property func(r *resolver, k codex.Class, name string) types.Type
}

var magicProperties = [...]magicProperty{
	{classTable, (*resolver).associationProperty},
	{classController, (*resolver).controllerProperty},
	{classComponent, (*resolver).componentProperty},
	{classView, (*resolver).helperProperty},
	{classEntityInterface, (*resolver).entityProperty},
}

func (r *resolver) property(k codex.Class, name string) types.Type {
	for _, m := range magicProperties {
		if k.Extends(m.class) {
			return m.property(r, k, name)
		}
	}
	return types.Type{}
}

func (r *resolver) associationProperty(k codex.Class, name string) types.Type {
	for t := range r.discovered(k) {
		for _, a := range t.associations {
			if a.alias != name {
				continue
			}
			target, ok := r.lookup(tables, a.target)
			if !ok {
				return types.Type{}
			}
			return r.arena.Named(a.kind.class, types.Exact, r.arena.Named(target, types.Exact))
		}
	}
	return types.Type{}
}

func (r *resolver) controllerProperty(k codex.Class, name string) types.Type {
	if alias, class, ok := r.defaultTable(k); ok && alias == name {
		return r.arena.Named(class, types.Exact)
	}
	return r.componentProperty(k, name)
}

func (r *resolver) componentProperty(_ codex.Class, name string) types.Type {
	return r.registeredType(components, name)
}

func (r *resolver) helperProperty(_ codex.Class, name string) types.Type {
	return r.registeredType(helpers, name)
}

func (r *resolver) registeredType(in registry, name string) types.Type {
	class, ok := r.lookup(in, name)
	if !ok {
		return types.Type{}
	}
	return r.arena.Named(class, types.Exact)
}

func (r *resolver) entityProperty(k codex.Class, name string) types.Type {
	if look, ok := k.Method(accessorPrefix + strings.ReplaceAll(name, textUnderscore, token.TextNone)); ok {
		return look.Type(r.arena)
	}
	table, ok := r.tableOf(k.Name())
	if !ok {
		return types.Type{}
	}
	for t := range r.discovered(table) {
		for _, a := range t.associations {
			if a.property == name {
				return r.associated(a)
			}
		}
	}
	if c, ok := r.app.schemas[r.dbTable(table)][name]; ok {
		return c.of(r.arena)
	}
	return types.Type{}
}

func (r *resolver) associated(a association) types.Type {
	class, ok := r.lookup(tables, a.target)
	if !ok {
		return types.Type{}
	}
	target, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}
	}
	entity, ok := r.entity(target)
	if !ok {
		return types.Type{}
	}
	e := r.arena.Named(entity, types.Exact)
	if a.kind.many {
		return r.arena.List(e, types.MaybeEmpty)
	}
	return r.arena.Union(e, r.arena.Null())
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	k := x.Class
	if k.Extends(classAssociation) {
		target, ok := r.target(x.Receiver)
		if !ok {
			return types.Type{}, false
		}
		k = target
	}
	if !k.Extends(classTable) {
		return types.Type{}, false
	}
	key := member{k.Name(), x.Name}
	t, ok := r.methods[key]
	if !ok {
		t = r.tableMethod(k, x.Name)
		r.methods[member{strings.Clone(key.class), strings.Clone(x.Name)}] = t
	}
	return imported(dst, t)
}

func (r *resolver) tableMethod(k codex.Class, name string) types.Type {
	if look, ok := k.Method(name); ok {
		ret := r.reboundReturn(k, name)
		if ret.IsNil() {
			ret = look.Type(r.arena)
		}
		return r.callable(look, ret)
	}
	for t := range r.discovered(k) {
		for _, behavior := range t.behaviors {
			class, ok := r.lookup(behaviors, behavior)
			if !ok {
				continue
			}
			b, ok := r.cb.Class(class)
			if !ok {
				continue
			}
			if look, ok := b.Method(name); ok {
				return r.callable(look, look.Type(r.arena))
			}
		}
	}
	if hasPrefixFold(name, findByPrefix) || hasPrefixFold(name, findAllByPrefix) {
		ret := r.reboundReturn(k, findMethod)
		if ret.IsNil() {
			ret = r.arena.Named(classSelectQuery, types.Exact)
		}
		param := r.arena.Param(types.ParamSpec{Type: r.arena.Mixed(types.MixedAny), Name: magicArguments, Variadic: true, Optional: true})
		return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: ret})
	}
	return types.Type{}
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) > len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

func (r *resolver) callable(look codex.Lookup, ret types.Type) types.Type {
	m := look.Member()
	params := make([]types.Type, 0, m.NumParams())
	for i := range m.NumParams() {
		p := m.Param(i)
		flags := p.Flags()
		params = append(params, r.arena.Param(types.ParamSpec{
			Type: look.ParamType(r.arena, i), Name: p.Name(),
			ByRef: flags&symbols.ByRef != 0, Variadic: flags&symbols.Variadic != 0, Optional: flags&symbols.Optional != 0,
		}))
	}
	return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: ret})
}
