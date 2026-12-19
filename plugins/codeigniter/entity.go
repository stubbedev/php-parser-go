package codeigniter

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/types"
)

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classEntity) {
		return types.Type{}, false
	}
	key := member{x.Class.Name(), x.Name}
	t, ok := r.props[key]
	if !ok {
		t = r.entityProperty(x.Class, x.Name)
		r.props[member{strings.Clone(key.class), strings.Clone(x.Name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) entityProperty(k codex.Class, name string) types.Type {
	attribute := name
	if mapped, ok := text(value(k, datamapProp), name); ok {
		attribute = mapped
	}
	model, hasModel := r.modelOf(k.Name())
	var schema column
	hasColumn := false
	if hasModel {
		if table := value(model, tableProp); table.Kind() == types.KindStringLit {
			schema, hasColumn = r.app.field(table.Literal(), attribute)
		}
	}
	if hasColumn && listed(value(k, datesProp), attribute) {
		return nullable(r.arena, r.arena.Named(classTime, types.Exact), schema.nullable)
	}
	if cast, ok := text(value(k, castsProp), attribute); ok {
		if t, ok := castType(r.arena, cast); ok {
			return t
		}
	}
	words := strings.Map(dropSeparators, attribute)
	for _, prefix := range getterPrefixes {
		if look, ok := k.Method(prefix + words); ok {
			return look.Type(r.arena)
		}
	}
	if hasModel {
		if cast, ok := text(value(model, castsProp), attribute); ok {
			if t, ok := castType(r.arena, cast); ok {
				return t
			}
		}
	}
	if hasColumn {
		return schema.of(r.arena)
	}
	return types.Type{}
}

var getterPrefixes = [...]string{getterPrefix, privateGetter}

func dropSeparators(c rune) rune {
	if strings.ContainsRune(wordSeparators, c) {
		return -1
	}
	return c
}

func (r *resolver) modelOf(entity string) (codex.Class, bool) {
	if r.models == nil {
		r.models = map[string]string{}
		for _, name := range r.app.models {
			k, ok := r.cb.Class(name)
			if !ok || !k.Extends(classBaseModel) {
				continue
			}
			if row, ok := r.row(k.Name()); ok && row.Kind() == types.KindNamed {
				if _, taken := r.models[row.Class()]; !taken {
					r.models[strings.Clone(row.Class())] = strings.Clone(k.Name())
				}
			}
		}
	}
	name, ok := r.models[entity]
	if !ok {
		return codex.Class{}, false
	}
	return r.cb.Class(name)
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classBaseService) {
		return types.Type{}, false
	}
	key := member{x.Class.Name(), x.Name}
	t, ok := r.methods[key]
	if !ok {
		if look, found := r.serviceMethod(x.Name); found {
			t = r.callable(look)
		}
		r.methods[member{strings.Clone(key.class), strings.Clone(x.Name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) callable(look codex.Lookup) types.Type {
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
	return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params, Return: look.Type(r.arena)})
}
