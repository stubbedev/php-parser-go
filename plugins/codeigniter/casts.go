package codeigniter

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	castNullable      = "?"
	castParamsOpen    = "["
	castParamsClose   = "]"
	castParamsSep     = ","
	castInt           = "int"
	castInteger       = "integer"
	castFloat         = "float"
	castDouble        = "double"
	castBool          = "bool"
	castBoolean       = "boolean"
	castIntBool       = "int-bool"
	castString        = "string"
	castObject        = "object"
	castArray         = "array"
	castCSV           = "csv"
	castJSON          = "json"
	castJSONArray     = "json-array"
	castEncrypted     = "encrypted"
	castEncryptedJSON = "encrypted-json"
	castEncJSONArray  = "encrypted-json-array"
	castDatetime      = "datetime"
	castTimestamp     = "timestamp"
	castURI           = "uri"
	castEnum          = "enum"
)

type castOf func(a *types.Arena, params []string) types.Type

func intCast(a *types.Arena, _ []string) types.Type    { return a.Int() }
func floatCast(a *types.Arena, _ []string) types.Type  { return a.Float() }
func boolCast(a *types.Arena, _ []string) types.Type   { return a.Bool() }
func stringCast(a *types.Arena, _ []string) types.Type { return a.String(0) }
func objectCast(a *types.Arena, _ []string) types.Type {
	return a.Named(builtins.ClassStdClass, types.Exact)
}
func arrayCast(a *types.Arena, _ []string) types.Type { return mixedArray(a) }
func csvCast(a *types.Arena, _ []string) types.Type   { return a.List(a.String(0), types.MaybeEmpty) }
func timeCast(a *types.Arena, _ []string) types.Type  { return a.Named(classTime, types.Exact) }
func uriCast(a *types.Arena, _ []string) types.Type   { return a.Named(classURI, types.Exact) }

func jsonCast(a *types.Arena, params []string) types.Type {
	if slices.Contains(params, castArray) {
		return mixedArray(a)
	}
	return objectCast(a, params)
}

func enumCast(a *types.Arena, params []string) types.Type {
	if len(params) > 0 {
		return a.Named(params[0], types.Exact)
	}
	return a.Named(codex.ClassUnitEnum, types.Exact)
}

func mixedArray(a *types.Arena) types.Type {
	return a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty)
}

var casts = map[string]castOf{
	castInt: intCast, castInteger: intCast,
	castFloat: floatCast, castDouble: floatCast,
	castBool: boolCast, castBoolean: boolCast, castIntBool: boolCast,
	castString: stringCast, castEncrypted: stringCast,
	castObject: objectCast, castArray: arrayCast, castCSV: csvCast,
	castJSON: jsonCast, castEncryptedJSON: jsonCast,
	castDatetime: timeCast, castTimestamp: timeCast,
	castURI: uriCast, castEnum: enumCast,
}

var castAliases = map[string]string{
	castJSONArray:    castJSON + castParamsOpen + castArray + castParamsClose,
	castEncJSONArray: castEncryptedJSON + castParamsOpen + castArray + castParamsClose,
}

func castType(a *types.Arena, cast string) (types.Type, bool) {
	cast, null := strings.CutPrefix(cast, castNullable)
	if alias, ok := castAliases[cast]; ok {
		cast = alias
	}
	var params []string
	if name, rest, ok := strings.Cut(cast, castParamsOpen); ok {
		cast = name
		for p := range strings.SplitSeq(strings.TrimSuffix(rest, castParamsClose), castParamsSep) {
			params = append(params, strings.TrimSpace(p))
		}
	}
	of, ok := casts[cast]
	if !ok {
		return types.Type{}, false
	}
	return nullable(a, of(a, params), null), true
}
