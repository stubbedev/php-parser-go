package cakephp

import "github.com/stubbedev/php-parser-go/types"

const (
	typeInteger       = "integer"
	typeBigInteger    = "biginteger"
	typeSmallInteger  = "smallinteger"
	typeTinyInteger   = "tinyinteger"
	typeString        = "string"
	typeText          = "text"
	typeChar          = "char"
	typeUUID          = "uuid"
	typeBinaryUUID    = "binaryuuid"
	typeDecimal       = "decimal"
	typeBoolean       = "boolean"
	typeFloat         = "float"
	typeDateTime      = "datetime"
	typeTimestamp     = "timestamp"
	typeDateTimeFrac  = "datetimefractional"
	typeTimestampFrac = "timestampfractional"
	typeDate          = "date"
	typeTime          = "time"
	typeJSON          = "json"
)

type columnType uint8

const (
	columnInt columnType = iota
	columnString
	columnBool
	columnFloat
	columnDateTime
	columnDate
	columnTime
	columnJSON
)

type column struct {
	typ      columnType
	nullable bool
}

var columnTypes = map[string]columnType{
	typeInteger: columnInt, typeBigInteger: columnInt, typeSmallInteger: columnInt, typeTinyInteger: columnInt,
	typeString: columnString, typeText: columnString, typeChar: columnString, typeUUID: columnString,
	typeBinaryUUID: columnString, typeDecimal: columnString,
	typeBoolean: columnBool, typeFloat: columnFloat,
	typeDateTime: columnDateTime, typeTimestamp: columnDateTime, typeDateTimeFrac: columnDateTime, typeTimestampFrac: columnDateTime,
	typeDate: columnDate, typeTime: columnTime, typeJSON: columnJSON,
}

var columnKinds = [...]func(a *types.Arena) types.Type{
	columnInt:      (*types.Arena).Int,
	columnString:   func(a *types.Arena) types.Type { return a.String(0) },
	columnBool:     (*types.Arena).Bool,
	columnFloat:    (*types.Arena).Float,
	columnDateTime: func(a *types.Arena) types.Type { return a.Named(classDateTime, types.Exact) },
	columnDate:     func(a *types.Arena) types.Type { return a.Named(classDate, types.Exact) },
	columnTime:     func(a *types.Arena) types.Type { return a.Named(classTime, types.Exact) },
	columnJSON: func(a *types.Arena) types.Type {
		return a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty)
	},
}

func (c column) of(a *types.Arena) types.Type {
	t := columnKinds[c.typ](a)
	if c.nullable {
		return a.Union(t, a.Null())
	}
	return t
}
