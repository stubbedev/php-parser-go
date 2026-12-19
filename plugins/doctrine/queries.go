package doctrine

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodCreateQueryBuilder = "createQueryBuilder"
	methodSelect             = "select"
	methodAddSelect          = "addSelect"
	methodFrom               = "from"
	methodIndexBy            = "indexBy"
	methodJoin               = "join"
	methodInnerJoin          = "innerJoin"
	methodLeftJoin           = "leftJoin"
	methodAdd                = "add"
	methodResetDQLPart       = "resetDQLPart"
	methodResetDQLParts      = "resetDQLParts"
	methodGetQuery           = "getQuery"
	methodGetResult          = "getResult"
	methodExecute            = "execute"
	methodGetOneOrNull       = "getOneOrNullResult"
	methodGetSingleResult    = "getSingleResult"
	methodGetArrayResult     = "getArrayResult"
	methodToIterable         = "toIterable"
	methodGetSingleScalar    = "getSingleScalarResult"
	selectAs                 = " as "
	selectSeparator          = string(rune(token.CharComma))
	pathSeparator            = string(rune(token.CharDot))

	hydrateObject        = 1
	hydrateArray         = 2
	repositoryIndexByArg = 1
	fromIndexByArg       = 2
	joinIndexByArg       = 4
	resultModeArg        = 0
	executeModeArg       = 1
	iterableModeArg      = 1
)

const (
	stateFrom = iota
	stateAlias
	stateSelection
	stateLen
)

func (r *resolver) queryReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Class: classEntityRepository, Name: methodCreateQueryBuilder}}, r.repositoryBuilder},
		{[]analyzer.Callee{{Class: classEntityManager, Name: methodCreateQueryBuilder}}, r.emptyBuilder},
		{[]analyzer.Callee{{Class: classQueryBuilder, Name: methodSelect}}, r.selectFields},
		{[]analyzer.Callee{{Class: classQueryBuilder, Name: methodAddSelect}}, r.addSelect},
		{[]analyzer.Callee{{Class: classQueryBuilder, Name: methodFrom}}, r.from},
		{[]analyzer.Callee{
			{Class: classQueryBuilder, Name: methodIndexBy},
			{Class: classQueryBuilder, Name: methodAdd},
			{Class: classQueryBuilder, Name: methodResetDQLPart},
			{Class: classQueryBuilder, Name: methodResetDQLParts},
		}, r.forget},
		{[]analyzer.Callee{
			{Class: classQueryBuilder, Name: methodJoin}, {Class: classQueryBuilder, Name: methodInnerJoin}, {Class: classQueryBuilder, Name: methodLeftJoin},
		}, r.join},
		{[]analyzer.Callee{{Class: classQueryBuilder, Name: methodGetQuery}}, r.query},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodGetResult}}, r.result(resultModeArg, listOf)},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodExecute}}, r.result(executeModeArg, listOf)},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodGetOneOrNull}}, r.result(resultModeArg, oneOrNull)},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodGetSingleResult}}, r.result(resultModeArg, single)},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodToIterable}}, r.result(iterableModeArg, iterable)},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodGetArrayResult}}, r.arrayResult},
		{[]analyzer.Callee{{Class: classAbstractQuery, Name: methodGetSingleScalar}}, r.singleScalar},
	}
}

type builder struct {
	class                  string
	from, alias, selection types.Type
}

func (b builder) build(dst *types.Arena) types.Type {
	return dst.Named(b.class, types.Exact, b.from, b.alias, b.selection)
}

func stateOf(t types.Type) (builder, bool) {
	if t.Kind() != types.KindNamed || t.Len() != stateLen {
		return builder{}, false
	}
	return builder{class: t.Class(), from: t.At(stateFrom), alias: t.At(stateAlias), selection: t.At(stateSelection)}, true
}

func (r *resolver) repositoryBuilder(c analyzer.Call) (types.Type, bool) {
	o, ok := r.owner(c.Receiver)
	if !ok || len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit || given(c.Args, repositoryIndexByArg) || c.Returns.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	alias := c.Arena.Import(c.Args[0])
	b := builder{class: c.Returns.Class(), from: c.Arena.Named(o.model.class, types.Exact), alias: alias}
	return r.withSelection(c.Arena, b, types.Type{}, c.Args[:1]), true
}

func (r *resolver) emptyBuilder(c analyzer.Call) (types.Type, bool) {
	if c.Returns.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	null := c.Arena.Null()
	return builder{class: c.Returns.Class(), from: null, alias: null, selection: null}.build(c.Arena), true
}

func given(args []types.Type, at int) bool {
	return len(args) > at && args[at].Kind() != types.KindNull
}

func (r *resolver) selectFields(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return r.withSelection(c.Arena, b, types.Type{}, c.Args), true
}

func (r *resolver) addSelect(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return r.withSelection(c.Arena, b, b.selection, c.Args), true
}

func (r *resolver) withSelection(dst *types.Arena, b builder, prior types.Type, args []types.Type) types.Type {
	r.items = r.items[:0]
	if prior.Kind() == types.KindShape {
		for item := range prior.Elems() {
			r.items = append(r.items, dst.Import(item))
		}
	}
	for _, a := range args {
		if a.Kind() != types.KindStringLit {
			return dst.Named(b.class, types.Exact)
		}
		for part := range strings.SplitSeq(a.Literal(), selectSeparator) {
			r.items = append(r.items, dst.ShapeItem(dst.IntLit(int64(len(r.items))), dst.StringLit(strings.TrimSpace(part)), false))
		}
	}
	b.selection = dst.Shape(types.ShapeSpec{Items: r.items, List: true})
	return b.build(dst)
}

func (r *resolver) from(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	plain := c.Arena.Named(b.class, types.Exact)
	if b.from.Kind() != types.KindNull || len(c.Args) <= stateAlias || c.Args[1].Kind() != types.KindStringLit || given(c.Args, fromIndexByArg) {
		return plain, true
	}
	class, ok := classArg(c.Args[0])
	if !ok {
		return plain, true
	}
	m, ok := r.entity(class)
	if !ok {
		return plain, true
	}
	b.from, b.alias = c.Arena.Named(m.class, types.Exact), c.Arena.Import(c.Args[1])
	return b.build(c.Arena), true
}

func (r *resolver) forget(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(b.class, types.Exact), true
}

func (r *resolver) join(c analyzer.Call) (types.Type, bool) {
	if !given(c.Args, joinIndexByArg) {
		return types.Type{}, false
	}
	return r.forget(c)
}

func (r *resolver) query(c analyzer.Call) (types.Type, bool) {
	b, ok := stateOf(c.Receiver)
	if !ok || c.Returns.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	result, ok := r.resultOf(c.Arena, b)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Returns.Class(), types.Exact, result), true
}

func (r *resolver) resultOf(dst *types.Arena, b builder) (types.Type, bool) {
	if b.from.Kind() != types.KindNamed || b.alias.Kind() != types.KindStringLit || b.selection.Kind() != types.KindShape {
		return types.Type{}, false
	}
	m, ok := r.entity(b.from.Class())
	if !ok {
		return types.Type{}, false
	}
	alias := b.alias.Literal()
	r.items = r.items[:0]
	whole := false
	for item := range b.selection.Elems() {
		expr, name, ok := splitAlias(item.Value().Literal())
		if !ok {
			return types.Type{}, false
		}
		if expr == alias && name == token.TextNone && !whole {
			whole = true
			continue
		}
		path, ok := strings.CutPrefix(expr, alias)
		if !ok {
			return types.Type{}, false
		}
		path, ok = strings.CutPrefix(path, pathSeparator)
		if !ok {
			return types.Type{}, false
		}
		col, ok := m.column(path)
		if !ok || col.link != scalarField {
			return types.Type{}, false
		}
		if name == token.TextNone {
			name = path
		}
		r.items = append(r.items, dst.ShapeItem(dst.StringLit(name), dst.Import(col.typ), false))
	}
	switch {
	case whole && len(r.items) == 0:
		return dst.Named(m.class, types.Exact), true
	case !whole && len(r.items) > 0:
		return dst.Shape(types.ShapeSpec{Items: r.items}), true
	}
	return types.Type{}, false
}

func splitAlias(item string) (expr, name string, ok bool) {
	for i := 0; i+len(selectAs) <= len(item); i++ {
		if strings.EqualFold(item[i:i+len(selectAs)], selectAs) {
			expr, name = item[:i], strings.TrimSpace(item[i+len(selectAs):])
			return expr, name, identifier(name)
		}
	}
	return item, token.TextNone, true
}

func identifier(name string) bool {
	if name == token.TextNone {
		return false
	}
	for i := range len(name) {
		if name[i] == token.CharBackslash || !nameByte(name[i]) {
			return false
		}
	}
	return true
}

func single(_ *types.Arena, result types.Type) types.Type { return result }

func iterable(a *types.Arena, result types.Type) types.Type {
	return a.Iterable(a.Mixed(types.MixedAny), result)
}

func (r *resolver) result(modeArg int, shape func(*types.Arena, types.Type) types.Type) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		result, ok := resultType(c.Receiver)
		if !ok {
			return types.Type{}, false
		}
		row, ok := hydrated(c.Arena, c.Args, modeArg, result)
		if !ok {
			return types.Type{}, false
		}
		return shape(c.Arena, row), true
	}
}

func resultType(query types.Type) (types.Type, bool) {
	if query.Kind() != types.KindNamed || query.Len() != 1 {
		return types.Type{}, false
	}
	return query.At(0), true
}

func hydrated(dst *types.Arena, args []types.Type, at int, result types.Type) (types.Type, bool) {
	if !given(args, at) {
		return dst.Import(result), true
	}
	mode := args[at]
	if mode.Kind() != types.KindIntLit {
		return types.Type{}, false
	}
	switch mode.IntValue() {
	case hydrateObject:
		return dst.Import(result), true
	case hydrateArray:
		return arrayRow(dst, result), true
	}
	return types.Type{}, false
}

func arrayRow(dst *types.Arena, result types.Type) types.Type {
	if result.Kind() == types.KindShape {
		return dst.Import(result)
	}
	return dst.Array(dst.String(0), dst.Mixed(types.MixedAny), types.MaybeEmpty)
}

func (r *resolver) arrayResult(c analyzer.Call) (types.Type, bool) {
	result, ok := resultType(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return listOf(c.Arena, arrayRow(c.Arena, result)), true
}

func (r *resolver) singleScalar(c analyzer.Call) (types.Type, bool) {
	if result, ok := resultType(c.Receiver); ok && result.Kind() == types.KindShape && result.Len() == 1 {
		return c.Arena.Import(result.At(0).Value()), true
	}
	return c.Arena.Import(r.scalar), true
}
