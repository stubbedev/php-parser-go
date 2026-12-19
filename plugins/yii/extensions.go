package yii

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type resolver struct {
	cb       *codex.Codebase
	app      *App
	arena    *types.Arena
	props    map[member]types.Type
	methods  map[member]types.Type
	attached map[string][]codex.Class
	services map[member]types.Type
	getters  map[member]types.Type
	finds    map[string]types.Type
	models   map[string]types.Type
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{
		cb: cb, app: app, arena: types.NewArena(), props: map[member]types.Type{}, methods: map[member]types.Type{},
		attached: map[string][]codex.Class{}, services: map[member]types.Type{}, getters: map[member]types.Type{},
		finds: map[string]types.Type{}, models: map[string]types.Type{},
	}
	out := analyzer.Extensions{Methods: []analyzer.MethodsExtension{r}, Properties: []analyzer.PropertiesExtension{r}}
	for _, e := range slices.Concat(r.containerReturns(), r.recordReturns()) {
		out.ReturnTypes = append(out.ReturnTypes, e)
	}
	return out
}

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	key := member{x.Class.Name(), x.Name}
	t, ok := r.props[key]
	if !ok {
		t = r.property(x.Class, x.Name)
		r.props[member{strings.Clone(key.class), strings.Clone(key.name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	key := member{x.Class.Name(), x.Name}
	t, ok := r.methods[key]
	if !ok {
		t = r.method(x.Class, x.Name)
		r.methods[member{strings.Clone(key.class), strings.Clone(key.name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) property(k codex.Class, name string) types.Type {
	if !k.Extends(classBaseObject) {
		return types.Type{}
	}
	if k.Extends(classApplication) {
		if t, ok := r.component(k, name); ok {
			return t
		}
	}
	if getter, ok := r.getter(k, name); ok {
		if !k.Extends(classBaseActiveRecord) {
			return r.returns(k, getter)
		}
		if model, many, ok := r.relationOf(getter); ok {
			return r.related(model, many)
		}
		if r.relational(getter) {
			return types.Type{}
		}
		return r.returns(k, getter)
	}
	for _, b := range r.behaviorsOf(k) {
		if look, ok := b.Property(name); ok && instanceMember(look) {
			return r.returns(b, look)
		}
		if getter, ok := r.getter(b, name); ok {
			return r.returns(b, getter)
		}
	}
	return types.Type{}
}

func (r *resolver) method(k codex.Class, name string) types.Type {
	if !k.Extends(classComponent) {
		return types.Type{}
	}
	for _, b := range r.behaviorsOf(k) {
		if look, ok := b.Method(name); ok && instanceMember(look) {
			return r.callable(b, look)
		}
	}
	return types.Type{}
}

func instanceMember(look codex.Lookup) bool {
	return look.Visibility() == symbols.Public && look.Member().Flags()&symbols.Static == 0
}

func (r *resolver) getter(k codex.Class, name string) (codex.Lookup, bool) {
	look, ok := k.Method(getterPrefix + name)
	if !ok || !instanceMember(look) {
		return codex.Lookup{}, false
	}
	m := look.Member()
	for i := range m.NumParams() {
		if m.Param(i).Flags()&(symbols.Optional|symbols.Variadic) == 0 {
			return codex.Lookup{}, false
		}
	}
	return look, true
}

func (r *resolver) returns(k codex.Class, look codex.Lookup) types.Type {
	self := r.arena.Named(k.Name(), types.Exact)
	bind := k.Binding(r.arena, self)
	return r.arena.Map(look.Type(r.arena), func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindNamed && atom.Late() != types.Exact {
			return self, true
		}
		return bind(atom)
	})
}

func (r *resolver) callable(k codex.Class, look codex.Lookup) types.Type {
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
	return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: r.returns(k, look)})
}

func (r *resolver) behaviorsOf(k codex.Class) []codex.Class {
	if found, ok := r.attached[k.Name()]; ok {
		return found
	}
	var found []codex.Class
	if k.Extends(classComponent) {
		for decl := range declarations(k) {
			for _, name := range r.app.behaviors[decl.Name()] {
				if b, ok := r.cb.Class(name); ok && !slices.ContainsFunc(found, func(c codex.Class) bool { return c.Name() == b.Name() }) {
					found = append(found, b)
				}
			}
		}
	}
	r.attached[strings.Clone(k.Name())] = found
	return found
}

func declarations(k codex.Class) func(func(codex.ClassLike) bool) {
	return func(yield func(codex.ClassLike) bool) {
		if !yield(k.Decl()) {
			return
		}
		for a := range k.Ancestors() {
			if a.Name() != k.Name() && !yield(a) {
				return
			}
		}
	}
}

func (r *resolver) component(k codex.Class, id string) (types.Type, bool) {
	key := member{k.Name(), id}
	t, ok := r.services[key]
	if !ok {
		t = r.service(k, id)
		r.services[member{strings.Clone(key.class), strings.Clone(id)}] = t
	}
	return t, !t.IsNil()
}

func (r *resolver) service(k codex.Class, id string) types.Type {
	classes, configured := r.app.components[id]
	if len(classes) == 0 {
		classes = r.coreClasses(k, id, configured)
	}
	t, _ := r.objects(classes)
	return t
}

func (r *resolver) coreClasses(k codex.Class, id string, configured bool) []string {
	for decl := range declarations(k) {
		if class, ok := r.app.core[decl.Name()][id]; ok {
			return []string{class}
		}
	}
	if !configured {
		return nil
	}
	var classes []string
	for _, owner := range applicationClasses {
		if class, ok := r.app.core[owner][id]; ok {
			classes = appendNew(classes, class)
		}
	}
	return classes
}

func (r *resolver) objects(classes []string) (types.Type, bool) {
	atoms := make([]types.Type, 0, len(classes))
	for _, class := range classes {
		if k, ok := r.cb.Class(class); ok {
			atoms = append(atoms, r.arena.Named(k.Name(), types.Exact))
		}
	}
	if len(atoms) == 0 {
		return types.Type{}, false
	}
	return r.arena.Union(atoms...), true
}

func (r *resolver) relational(getter codex.Lookup) bool {
	t := getter.Type(r.arena)
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindNamed && r.cb.Extends(atom.Class(), classActiveQueryIface) {
			return true
		}
	}
	return false
}

func (r *resolver) relationOf(getter codex.Lookup) (codex.Class, bool, bool) {
	rel, ok := r.app.relations[member{getter.Declaring().Name(), strings.ToLower(getter.Name())}]
	if !ok {
		return codex.Class{}, false, false
	}
	k, ok := r.cb.Class(rel.model)
	return k, rel.many, ok
}

func (r *resolver) related(model codex.Class, many bool) types.Type {
	t := r.arena.Named(model.Name(), types.Exact)
	if many {
		return r.arena.Array(r.arena.ArrayKey(), t, types.MaybeEmpty)
	}
	return r.arena.Union(t, r.arena.Null())
}

func classLiteral(t types.Type) (string, bool) {
	switch t.Kind() {
	case types.KindClassStringLit:
		return t.Class(), true
	case types.KindStringLit:
		return strings.TrimPrefix(t.Literal(), classSeparator), true
	}
	return token.TextNone, false
}
