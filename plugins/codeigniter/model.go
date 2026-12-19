package codeigniter

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

func (r *resolver) row(class string) (types.Type, bool) {
	t := r.rows.Get(class, func() types.Type {
		k, ok := r.cb.Class(class)
		if !ok {
			return types.Type{}
		}
		return r.rowOf(k)
	})
	return t, !t.IsNil()
}

func (r *resolver) rowOf(k codex.Class) types.Type {
	switch v := value(k, returnTypeProp); v.Kind() {
	case types.KindClassStringLit:
		return r.arena.Named(v.Class(), types.Exact)
	case types.KindStringLit:
		switch v.Literal() {
		case returnsArray:
			return r.arrayRow(k)
		case returnsObject:
			return r.objectRow(k)
		}
		if class, ok := extension.Canonical(r.cb, v.Literal()); ok {
			return r.arena.Named(class, types.Exact)
		}
	}
	return types.Type{}
}

func value(k codex.Class, property string) types.Type {
	look, ok := k.Property(property)
	if !ok {
		return types.Type{}
	}
	return look.Member().Value()
}

func (r *resolver) columns(k codex.Class) []types.Type {
	table := value(k, tableProp)
	if table.Kind() != types.KindStringLit {
		return nil
	}
	fields := r.app.schemas[table.Literal()]
	if len(fields) == 0 {
		return nil
	}
	modelCasts := value(k, castsProp)
	items := make([]types.Type, 0, len(fields))
	for _, f := range fields {
		t := f.of(r.arena)
		if cast, ok := text(modelCasts, f.name); ok {
			if c, ok := castType(r.arena, cast); ok {
				t = c
			}
		}
		items = append(items, r.arena.ShapeItem(r.arena.ArrayKeyLit(f.name), t, false))
	}
	return items
}

func (r *resolver) arrayRow(k codex.Class) types.Type {
	items := r.columns(k)
	if items == nil {
		return r.arena.Array(r.arena.String(0), r.arena.Mixed(types.MixedAny), types.MaybeEmpty)
	}
	return r.arena.Shape(types.ShapeSpec{Items: items})
}

func (r *resolver) objectRow(k codex.Class) types.Type {
	items := r.columns(k)
	if items == nil {
		return r.arena.Named(builtins.ClassStdClass, types.Exact)
	}
	return r.arena.ObjectShape(items, false)
}

func text(shape types.Type, key string) (string, bool) {
	for item := range shape.Elems() {
		if k := item.Key(); k.Kind() == types.KindStringLit && k.Literal() == key && item.Value().Kind() == types.KindStringLit {
			return item.Value().Literal(), true
		}
	}
	return token.TextNone, false
}

func listed(list types.Type, entry string) bool {
	for item := range list.Elems() {
		if v := item.Value(); v.Kind() == types.KindStringLit && v.Literal() == entry {
			return true
		}
	}
	return false
}

func (r *resolver) receiverRow(c analyzer.Call) (types.Type, bool) {
	t, _ := r.row(c.Callee.Class)
	return extension.Imported(c.Arena, t)
}

func (r *resolver) first(c analyzer.Call) (types.Type, bool) {
	t, ok := r.receiverRow(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(t, c.Arena.Null()), true
}

func (r *resolver) findAll(c analyzer.Call) (types.Type, bool) {
	t, ok := r.receiverRow(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.List(t, types.MaybeEmpty), true
}

func (r *resolver) find(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return r.findAll(c)
	}
	switch c.Args[0].Kind() {
	case types.KindInt, types.KindIntLit, types.KindString, types.KindStringLit:
		return r.first(c)
	case types.KindNull, types.KindArray, types.KindList, types.KindShape:
		return r.findAll(c)
	}
	return types.Type{}, false
}
