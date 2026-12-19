package analysis

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	newEloquentBuilder = "newEloquentBuilder"
	scopePrefix        = "scope"
	wherePrefix        = "where"
	accessorPrefix     = "get"
	accessorSuffix     = "Attribute"
	castSeparator      = ":"
	wordSeparator      = "_"
	dynamicWhereParam  = "parameters"
	encryptedCast      = "encrypted"
	queryMethod        = "query"
	newQueryMethod     = "newQuery"
	newModelQuery      = "newModelQuery"
	newQueryNoScopes   = "newQueryWithoutScopes"
	newQueryNoRelation = "newQueryWithoutRelationships"
)

const (
	castInt               = "int"
	castInteger           = "integer"
	castTimestamp         = "timestamp"
	castReal              = "real"
	castFloat             = "float"
	castDouble            = "double"
	castDecimal           = "decimal"
	castString            = "string"
	castHashed            = "hashed"
	castBool              = "bool"
	castBoolean           = "boolean"
	castArray             = "array"
	castJSON              = "json"
	castCollection        = "collection"
	castDate              = "date"
	castDatetime          = "datetime"
	castCustomDatetime    = "custom_datetime"
	castImmutableDate     = "immutable_date"
	castImmutableDatetime = "immutable_datetime"
	castImmutableCustom   = "immutable_custom_datetime"
)

type typeOf func(r *resolver) types.Type

func intType(r *resolver) types.Type    { return r.arena.Int() }
func floatType(r *resolver) types.Type  { return r.arena.Float() }
func stringType(r *resolver) types.Type { return r.arena.String(0) }
func boolType(r *resolver) types.Type   { return r.arena.Bool() }
func arrayType(r *resolver) types.Type {
	return r.arena.Array(r.arena.ArrayKey(), r.arena.Mixed(types.MixedAny), types.MaybeEmpty)
}
func collectionType(r *resolver) types.Type  { return r.mixedGeneric(classCollection) }
func arrayObjectType(r *resolver) types.Type { return r.mixedGeneric(classArrayObject) }
func stringableType(r *resolver) types.Type  { return r.arena.Named(classStringable, types.Exact) }
func carbonType(r *resolver) types.Type      { return r.arena.Named(classCarbon, types.Exact) }
func immutableType(r *resolver) types.Type   { return r.arena.Named(classCarbonImmutable, types.Exact) }

func (r *resolver) mixedGeneric(class string) types.Type {
	return r.arena.Named(class, types.Exact, r.arena.ArrayKey(), r.arena.Mixed(types.MixedAny))
}

var castTypes = map[string]typeOf{
	castInt: intType, castInteger: intType, castTimestamp: intType,
	castReal: floatType, castFloat: floatType, castDouble: floatType,
	castDecimal: stringType, castString: stringType, castHashed: stringType, encryptedCast: stringType,
	castBool: boolType, castBoolean: boolType,
	castArray: arrayType, castJSON: arrayType, castCollection: collectionType,
	castDate: carbonType, castDatetime: carbonType, castCustomDatetime: carbonType,
	castImmutableDate: immutableType, castImmutableDatetime: immutableType, castImmutableCustom: immutableType,
}

var castClasses = map[string]typeOf{
	classAsCollection: collectionType, classAsEnumCollection: collectionType, classAsEncCollection: collectionType,
	classAsArrayObject: arrayObjectType, classAsEnumArrayObj: arrayObjectType, classAsEncArrayObject: arrayObjectType,
	classAsStringable: stringableType,
}

var manyRelations = [...]string{classHasMany, classMorphMany, classBelongsToMany, classHasManyThrough}

func (r *resolver) eloquentReturns() []returnExtension {
	return []returnExtension{{[]analyzer.Callee{
		{Class: classModel, Name: queryMethod},
		{Class: classModel, Name: newQueryMethod},
		{Class: classModel, Name: newModelQuery},
		{Class: classModel, Name: newQueryNoScopes},
		{Class: classModel, Name: newQueryNoRelation},
	}, r.query}}
}

func (r *resolver) query(c analyzer.Call) (types.Type, bool) {
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	b := r.builder(k)
	if strings.EqualFold(b.Class(), classEloquentBuilder) {
		return types.Type{}, false
	}
	return c.Arena.Import(b), true
}

func (r *resolver) builder(k codex.Class) types.Type {
	b, ok := r.builders[k.Name()]
	if !ok {
		b = r.builderOf(k)
		r.builders[strings.Clone(k.Name())] = b
	}
	return b
}

func (r *resolver) builderOf(k codex.Class) types.Type {
	model := r.arena.Named(k.Name(), types.Exact)
	class := classEloquentBuilder
	if look, ok := k.Method(newEloquentBuilder); ok && !strings.EqualFold(look.Declaring().Name(), classModel) {
		if t := look.Member().Type(); t.Kind() == types.KindNamed && r.cb.Extends(t.Class(), classEloquentBuilder) {
			class = t.Class()
		}
	}
	if b, ok := r.cb.Class(class); ok && generic(b) {
		return r.arena.Named(b.Name(), types.Exact, model)
	}
	return r.arena.Named(class, types.Exact)
}

func (r *resolver) modelMethod(k codex.Class, name string) types.Type {
	model := r.arena.Named(k.Name(), types.Exact)
	b := r.builder(k)
	if look, ok := k.Method(scopePrefix + name); ok {
		return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: r.params(look, r.plain(k), 1), Return: b})
	}
	if target, ok := r.cb.Class(b.Class()); ok {
		if t, ok := r.forward(target, name, r.onBuilder(target, b, model)); ok {
			return t
		}
	}
	if len(name) > len(wherePrefix) && strings.EqualFold(name[:len(wherePrefix)], wherePrefix) {
		param := r.arena.Param(types.ParamSpec{Type: r.arena.Mixed(types.MixedAny), Name: dynamicWhereParam, Variadic: true, Optional: true})
		return r.arena.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: b})
	}
	return types.Type{}
}

func (r *resolver) onBuilder(target codex.Class, b, model types.Type) forwarding {
	own := target.Binding(r.arena, b)
	eloquent, ok := r.cb.Class(classEloquentBuilder)
	if !ok {
		return forwarding{bind: own, self: b, sig: declared{}}
	}
	ancestor := eloquent.Binding(r.arena, r.arena.Named(eloquent.Name(), types.Exact, model))
	return forwarding{self: b, sig: declared{}, bind: func(atom types.Type) (types.Type, bool) {
		if t, ok := own(atom); ok {
			return t, true
		}
		return ancestor(atom)
	}}
}

func (r *resolver) property(k codex.Class, name string) types.Type {
	if !k.Extends(classModel) {
		return types.Type{}
	}
	words := strings.ReplaceAll(name, wordSeparator, token.TextNone)
	if look, ok := k.Method(accessorPrefix + words + accessorSuffix); ok {
		t, _ := r.bound(look.Type(r.arena), r.plain(k))
		return t
	}
	if look, ok := k.Method(words); ok {
		if t := look.Type(r.arena); t.Kind() == types.KindNamed && r.cb.Extends(t.Class(), classAttribute) {
			return r.concreteArg(t, classAttribute)
		}
	}
	for decl := range declarations(k) {
		if cast, ok := r.app.casts[member{decl.Name(), name}]; ok {
			return r.castType(cast)
		}
	}
	if look, ok := k.Method(name); ok {
		return r.relation(look)
	}
	return types.Type{}
}

func (r *resolver) concreteArg(t types.Type, ancestor string) types.Type {
	lifted, ok := r.cb.Lift(r.arena, t, ancestor)
	if !ok || lifted.Len() == 0 {
		return types.Type{}
	}
	arg := lifted.At(0)
	if types.HasTemplate(arg) || arg.Kind() == types.KindMixed {
		return types.Type{}
	}
	return arg
}

func (r *resolver) castType(cast string) types.Type {
	kind, rest, _ := strings.Cut(cast, castSeparator)
	if strings.EqualFold(kind, encryptedCast) && rest != token.TextNone {
		return r.castType(rest)
	}
	if of, ok := castTypes[strings.ToLower(kind)]; ok {
		return of(r)
	}
	k, ok := r.cb.Class(kind)
	if !ok {
		return types.Type{}
	}
	if of, ok := castClasses[k.Name()]; ok {
		return of(r)
	}
	switch {
	case k.Extends(codex.ClassUnitEnum):
		return r.arena.Named(k.Name(), types.Exact)
	case k.Extends(classCastsAttributes):
		return r.concreteArg(r.arena.Named(k.Name(), types.Exact), classCastsAttributes)
	}
	return types.Type{}
}

func (r *resolver) relation(look codex.Lookup) types.Type {
	t := look.Type(r.arena)
	if t.Kind() != types.KindNamed || !r.cb.Extends(t.Class(), classRelation) {
		return types.Type{}
	}
	related := r.concreteArg(t, classRelation)
	if related.Kind() != types.KindNamed || strings.EqualFold(related.Class(), classModel) {
		name, ok := r.app.relations[member{look.Declaring().Name(), strings.ToLower(look.Name())}]
		if !ok {
			return types.Type{}
		}
		related = r.arena.Named(name, types.Exact)
	}
	for _, many := range manyRelations {
		if r.cb.Extends(t.Class(), many) {
			return r.arena.Named(classEloquentCollect, types.Exact, r.arena.Int(), related)
		}
	}
	if r.cb.Extends(t.Class(), classBelongsTo) {
		return related
	}
	return r.arena.Union(related, r.arena.Null())
}
