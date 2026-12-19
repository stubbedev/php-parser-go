package yii

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	oneMethod     = "one"
	allMethod     = "all"
	asArrayMethod = "asArray"
)

func (r *resolver) recordReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Class: classBaseActiveRecord, Name: findMethod}}, r.find},
		{[]analyzer.Callee{{Class: classBaseActiveRecord, Name: hasOneMethod}, {Class: classBaseActiveRecord, Name: hasManyMethod}}, r.relationQuery},
		{[]analyzer.Callee{{Class: classBaseActiveRecord}}, r.relationGetter},
		{[]analyzer.Callee{{Class: classActiveQuery, Name: oneMethod}}, r.one},
		{[]analyzer.Callee{{Class: classActiveQuery, Name: allMethod}}, r.all},
		{[]analyzer.Callee{{Class: classActiveQuery, Name: asArrayMethod}}, r.asArray},
	}
}

func (r *resolver) find(c analyzer.Call) (types.Type, bool) {
	ret := c.Returns
	if ret.Kind() != types.KindNamed || ret.Len() > 0 {
		return types.Type{}, false
	}
	t, ok := r.finds[c.Callee.Class]
	if !ok {
		t = r.findQuery(c.Callee.Class, ret.Class())
		r.finds[strings.Clone(c.Callee.Class)] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.Import(t), true
}

func (r *resolver) findQuery(class, declared string) types.Type {
	k, ok := r.cb.Class(class)
	if !ok || !r.record(k) {
		return types.Type{}
	}
	model := r.arena.Named(k.Name(), types.Exact)
	if query, ok := r.finder(k); ok {
		return r.arena.Named(query, types.Exact, model)
	}
	if !r.cb.Extends(declared, classActiveQuery) {
		return types.Type{}
	}
	if _, typed := r.declaredModel(declared); typed {
		return types.Type{}
	}
	return r.arena.Named(declared, types.Exact, model)
}

func (r *resolver) finder(k codex.Class) (string, bool) {
	look, ok := k.Method(findMethod)
	if !ok {
		return classActiveQuery, false
	}
	if query, ok := r.app.finders[look.Declaring().Name()]; ok {
		return query, true
	}
	return classActiveQuery, false
}

func (r *resolver) relationQuery(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	name, ok := classLiteral(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(name)
	if !ok || !k.Extends(classBaseActiveRecord) {
		return types.Type{}, false
	}
	return r.query(c.Arena, k), true
}

func (r *resolver) relationGetter(c analyzer.Call) (types.Type, bool) {
	key := member{c.Callee.Class, c.Callee.Name}
	t, ok := r.getters[key]
	if !ok {
		t = r.relationQueryOf(key)
		r.getters[member{strings.Clone(key.class), strings.Clone(key.name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.Import(t), true
}

func (r *resolver) relationQueryOf(m member) types.Type {
	k, ok := r.cb.Class(m.class)
	if !ok {
		return types.Type{}
	}
	getter, ok := k.Method(m.name)
	if !ok {
		return types.Type{}
	}
	model, _, ok := r.relationOf(getter)
	if !ok {
		return types.Type{}
	}
	return r.query(r.arena, model)
}

func (r *resolver) query(dst *types.Arena, model codex.Class) types.Type {
	query, _ := r.finder(model)
	return dst.Named(query, types.Exact, dst.Named(model.Name(), types.Exact))
}

func (r *resolver) one(c analyzer.Call) (types.Type, bool) {
	model, ok := r.modelOf(c.Arena, c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(model, c.Arena.Null()), true
}

func (r *resolver) all(c analyzer.Call) (types.Type, bool) {
	model, ok := r.modelOf(c.Arena, c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Array(c.Arena.ArrayKey(), model, types.MaybeEmpty), true
}

func (r *resolver) asArray(c analyzer.Call) (types.Type, bool) {
	if c.Receiver.Kind() != types.KindNamed || len(c.Args) > 0 && c.Args[0].Kind() == types.KindFalse {
		return types.Type{}, false
	}
	row := c.Arena.Array(c.Arena.String(0), c.Arena.Mixed(types.MixedAny), types.MaybeEmpty)
	return c.Arena.Named(c.Receiver.Class(), types.Exact, row), true
}

func (r *resolver) modelOf(dst *types.Arena, query types.Type) (types.Type, bool) {
	if query.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	if query.Len() > 0 {
		return query.At(0), r.model(query.At(0))
	}
	t, ok := r.declaredModel(query.Class())
	if !ok {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) declaredModel(query string) (types.Type, bool) {
	t, ok := r.models[query]
	if !ok {
		t = r.queryModel(query)
		r.models[strings.Clone(query)] = t
	}
	return t, !t.IsNil()
}

func (r *resolver) queryModel(query string) types.Type {
	k, ok := r.cb.Class(query)
	if !ok {
		return types.Type{}
	}
	if !strings.EqualFold(k.Name(), classActiveQuery) {
		if lifted, ok := r.cb.Lift(r.arena, r.arena.Named(k.Name(), types.Exact), classActiveQuery); ok && lifted.Len() > 0 && r.model(lifted.At(0)) {
			return lifted.At(0)
		}
	}
	model, ok := r.app.queries[k.Name()]
	if !ok {
		return types.Type{}
	}
	if m, ok := r.cb.Class(model); ok {
		return r.arena.Named(m.Name(), types.Exact)
	}
	return types.Type{}
}

func (r *resolver) model(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray:
		return true
	case types.KindNamed:
		k, ok := r.cb.Class(t.Class())
		return ok && r.record(k)
	}
	return false
}

func (r *resolver) record(k codex.Class) bool {
	return k.Extends(classBaseActiveRecord) && !strings.EqualFold(k.Name(), classBaseActiveRecord) && !strings.EqualFold(k.Name(), classActiveRecord)
}
