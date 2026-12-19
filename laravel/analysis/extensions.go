package analysis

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
	cb        *codex.Codebase
	app       *App
	arena     *types.Arena
	concrete  map[string]string
	returns   []returnExtension
	methods   map[member]types.Type
	props     map[member]types.Type
	models    map[string]types.Type
	builders  map[string]types.Type
	factories map[string]string
}

const extraArguments = "arguments"

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{
		cb: cb, app: app, arena: types.NewArena(), concrete: concretes(cb, app),
		methods: map[member]types.Type{}, props: map[member]types.Type{}, models: map[string]types.Type{},
		builders: map[string]types.Type{}, factories: map[string]string{},
	}
	r.returns = slices.Concat(r.authReturns(), r.eloquentReturns(), r.factoryReturns())
	out := analyzer.Extensions{
		Methods: []analyzer.MethodsExtension{r}, Properties: []analyzer.PropertiesExtension{r},
		ClosureThis: []analyzer.ClosureThisExtension{macroThis{r}},
	}
	for _, e := range r.returns {
		out.ReturnTypes = append(out.ReturnTypes, e)
	}
	return out
}

func concretes(cb *codex.Codebase, app *App) map[string]string {
	out := map[string]string{classFilesystem: classFilesystemAdapt, classCloud: classFilesystemAdapt}
	for _, group := range app.bindings {
		concrete := token.TextNone
		for _, name := range group {
			if k, ok := cb.Class(name); ok && instantiable(k) {
				concrete = k.Name()
				break
			}
		}
		if concrete == token.TextNone {
			continue
		}
		for _, name := range group {
			if k, ok := cb.Class(name); ok && !instantiable(k) {
				out[k.Name()] = concrete
			}
		}
	}
	return out
}

func instantiable(k codex.Class) bool {
	return k.Decl().Kind() == symbols.Class && k.Decl().Flags()&symbols.Abstract == 0
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	k, name := x.Class, x.Name
	key := member{k.Name(), name}
	t, ok := r.methods[key]
	if !ok {
		t = r.method(k, name)
		r.methods[member{strings.Clone(key.class), strings.Clone(name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	if !generic(k) || x.Receiver.Kind() != types.KindNamed {
		return dst.Import(t), true
	}
	bind := k.Binding(dst, x.Receiver)
	return dst.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindNamed && atom.Late() != types.Exact && strings.EqualFold(atom.Class(), k.Name()) {
			return x.Receiver, true
		}
		return bind(atom)
	}), true
}

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	k, name := x.Class, x.Name
	key := member{k.Name(), name}
	t, ok := r.props[key]
	if !ok {
		t = r.property(k, name)
		r.props[member{strings.Clone(key.class), strings.Clone(name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) method(k codex.Class, name string) types.Type {
	contract := k.Decl().Kind() == symbols.Interface
	for _, m := range r.app.macros {
		if strings.EqualFold(m.name, name) && (k.Extends(m.class) || contract && r.cb.Extends(m.class, k.Name())) {
			return r.arena.Import(m.signature)
		}
	}
	if k.Extends(classModel) {
		return r.modelMethod(k, name)
	}
	if concrete, ok := r.concrete[k.Name()]; ok {
		if target, ok := r.cb.Class(concrete); ok {
			if t, ok := r.forward(target, name, r.plain(target)); ok {
				return t
			}
			return r.method(target, name)
		}
	}
	self := r.self(k)
	if self.IsNil() {
		self = r.arena.Named(k.Name(), types.Static)
	}
	t, _ := r.mixin(k, name, self)
	return t
}

type forwarding struct {
	bind types.Mapping
	self types.Type
	sig  signature
}

type signature interface {
	returns(dst *types.Arena, look codex.Lookup) types.Type
	param(dst *types.Arena, look codex.Lookup, i int) types.Type
}

type inherited struct{}

func (inherited) returns(dst *types.Arena, look codex.Lookup) types.Type { return look.Type(dst) }

func (inherited) param(dst *types.Arena, look codex.Lookup, i int) types.Type {
	return look.ParamType(dst, i)
}

type declared struct{}

func (declared) returns(_ *types.Arena, look codex.Lookup) types.Type { return look.Member().Type() }

func (declared) param(_ *types.Arena, look codex.Lookup, i int) types.Type {
	return look.Member().Param(i).Type()
}

func (r *resolver) plain(k codex.Class) forwarding {
	return forwarding{bind: k.Binding(r.arena, r.arena.Named(k.Name(), types.Exact)), self: r.self(k), sig: inherited{}}
}

func (r *resolver) self(k codex.Class) types.Type {
	if generic(k) {
		return types.Type{}
	}
	return r.arena.Named(k.Name(), types.Exact)
}

func generic(k codex.Class) bool {
	for range k.Decl().Templates() {
		return true
	}
	return false
}

func (r *resolver) mixin(k codex.Class, name string, self types.Type) (types.Type, bool) {
	for decl := range declarations(k) {
		for m := range decl.Mixins() {
			if m.Kind() != types.KindNamed {
				continue
			}
			target, ok := r.cb.Class(m.Class())
			if !ok || generic(target) && m.Len() == 0 {
				continue
			}
			look, ok := target.Method(name)
			if !ok {
				continue
			}
			m, ok = r.inTermsOf(k, decl, m)
			if !ok {
				continue
			}
			return r.callable(target, look, forwarding{bind: target.Binding(r.arena, m), self: self, sig: inherited{}}), true
		}
	}
	return types.Type{}, false
}

func (r *resolver) inTermsOf(k codex.Class, decl codex.ClassLike, t types.Type) (types.Type, bool) {
	if !types.HasTemplate(t) || strings.EqualFold(decl.Name(), k.Name()) {
		return r.arena.Import(t), true
	}
	args, ok := k.ArgsOf(decl.Name())
	owner, found := r.cb.Class(decl.Name())
	if !ok || !found {
		return types.Type{}, false
	}
	return r.arena.Map(t, owner.Binding(r.arena, r.arena.Named(decl.Name(), types.Exact, args...))), true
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

func (r *resolver) forward(target codex.Class, name string, via forwarding) (types.Type, bool) {
	look, ok := target.Method(name)
	if !ok {
		return r.mixin(target, name, via.self)
	}
	return r.callable(target, look, via), true
}

func (r *resolver) callable(target codex.Class, look codex.Lookup, via forwarding) types.Type {
	ret, ok := r.bound(via.sig.returns(r.arena, look), via)
	if !ok {
		ret = types.Type{}
	}
	if hooked, ok := r.hookedReturn(target, look, via.self, ret); ok {
		ret = hooked
	}
	return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: r.params(look, via, 0), Return: ret})
}

func (r *resolver) params(look codex.Lookup, via forwarding, skip int) []types.Type {
	m := look.Member()
	params := make([]types.Type, 0, max(m.NumParams()-skip, 0)+1)
	for i := skip; i < m.NumParams(); i++ {
		p := m.Param(i)
		flags := p.Flags()
		typ, _ := r.bound(via.sig.param(r.arena, look, i), via)
		params = append(params, r.arena.Param(types.ParamSpec{
			Type: typ, Name: p.Name(), ByRef: flags&symbols.ByRef != 0, Variadic: flags&symbols.Variadic != 0, Optional: flags&symbols.Optional != 0,
		}))
	}
	if m.Body()&codex.ReadsArguments != 0 {
		params = append(params, r.arena.Param(types.ParamSpec{Type: r.arena.Mixed(types.MixedAny), Name: extraArguments, Variadic: true, Optional: true}))
	}
	return params
}

func (r *resolver) bound(t types.Type, via forwarding) (types.Type, bool) {
	if t.IsNil() {
		return t, true
	}
	lost := false
	out := r.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindNamed && atom.Late() != types.Exact {
			if via.self.IsNil() {
				lost = true
				return atom, true
			}
			return via.self, true
		}
		return via.bind(atom)
	})
	return out, !lost
}

func (r *resolver) hookedReturn(target codex.Class, look codex.Lookup, self, ret types.Type) (types.Type, bool) {
	for _, e := range r.returns {
		for _, callee := range e.callees {
			if callee.Class == token.TextNone || !strings.EqualFold(callee.Name, look.Name()) || !target.Extends(callee.Class) {
				continue
			}
			return e.typeOf(analyzer.Call{Kind: analyzer.MethodCall, Callee: analyzer.Callee{Class: target.Name(), Name: look.Name()}, Receiver: self, Returns: ret, Arena: r.arena})
		}
	}
	return types.Type{}, false
}
