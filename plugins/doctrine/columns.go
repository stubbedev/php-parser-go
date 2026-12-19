package doctrine

import (
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	idType                = "id"
	typeSmallint          = "smallint"
	typeInteger           = "integer"
	typeInt               = "int"
	typeBigint            = "bigint"
	typeDecimal           = "decimal"
	typeFloat             = "float"
	typeSmallfloat        = "smallfloat"
	typeString            = "string"
	typeText              = "text"
	typeASCIIString       = "ascii_string"
	typeGUID              = "guid"
	typeObjectID          = "object_id"
	typeBoolean           = "boolean"
	typeBool              = "bool"
	typeDate              = "date"
	typeDatetime          = "datetime"
	typeDatetimeTZ        = "datetimetz"
	typeTime              = "time"
	typeDateImmutable     = "date_immutable"
	typeDatetimeImmutable = "datetime_immutable"
	typeDatetimeTZImmut   = "datetimetz_immutable"
	typeTimeImmutable     = "time_immutable"
	typeDateInterval      = "dateinterval"
	typeJSON              = "json"
	typeSimpleArray       = "simple_array"
	typeHash              = "hash"
	typeCollection        = "collection"
	typeBinary            = "binary"
	typeBlob              = "blob"
)

type typeOf func(a *types.Arena) types.Type

func intType(a *types.Arena) types.Type      { return a.Int() }
func floatType(a *types.Arena) types.Type    { return a.Float() }
func stringType(a *types.Arena) types.Type   { return a.String(0) }
func numericType(a *types.Arena) types.Type  { return a.String(types.Numeric) }
func boolType(a *types.Arena) types.Type     { return a.Bool() }
func mixedType(a *types.Arena) types.Type    { return a.Mixed(types.MixedAny) }
func resourceType(a *types.Arena) types.Type { return a.Resource(types.AnyResource) }
func dateType(a *types.Arena) types.Type     { return a.Named(builtins.ClassDateTime, types.Exact) }
func immutableType(a *types.Arena) types.Type {
	return a.Named(builtins.ClassDateTimeImmutable, types.Exact)
}

func intervalType(a *types.Arena) types.Type   { return a.Named(builtins.ClassDateInterval, types.Exact) }
func bigintType(a *types.Arena) types.Type     { return a.Union(a.Int(), a.String(types.Numeric)) }
func stringListType(a *types.Arena) types.Type { return a.List(a.String(0), types.MaybeEmpty) }
func listType(a *types.Arena) types.Type       { return a.List(a.Mixed(types.MixedAny), types.MaybeEmpty) }

func hashType(a *types.Arena) types.Type {
	return a.Array(a.String(0), a.Mixed(types.MixedAny), types.MaybeEmpty)
}

var columnTypes = map[string]typeOf{
	typeSmallint: intType, typeInteger: intType, typeInt: intType, typeBigint: bigintType,
	typeDecimal: numericType, typeFloat: floatType, typeSmallfloat: floatType,
	typeString: stringType, typeText: stringType, typeASCIIString: stringType, typeGUID: stringType,
	idType: stringType, typeObjectID: stringType, typeBoolean: boolType, typeBool: boolType,
	typeDate: dateType, typeDatetime: dateType, typeDatetimeTZ: dateType, typeTime: dateType,
	typeDateImmutable: immutableType, typeDatetimeImmutable: immutableType, typeDatetimeTZImmut: immutableType, typeTimeImmutable: immutableType,
	typeDateInterval: intervalType, typeJSON: mixedType, typeSimpleArray: stringListType, typeHash: hashType, typeCollection: listType,
	typeBinary: resourceType, typeBlob: resourceType,
}
