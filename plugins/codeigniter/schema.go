package codeigniter

import (
	"strings"

	"github.com/stubbedev/php-parser-go/types"
)

const (
	affinityInt    = "INT"
	affinityChar   = "CHAR"
	affinityClob   = "CLOB"
	affinityText   = "TEXT"
	affinityBlob   = "BLOB"
	affinityReal   = "REAL"
	affinityFloa   = "FLOA"
	affinityDouble = "DOUBLE"
)

type columnType uint8

const (
	columnString columnType = iota
	columnInt
	columnFloat
)

type column struct {
	typ      columnType
	nullable bool
}

type field struct {
	name string
	column
}

var affinities = [...]struct {
	needle string
	typ    columnType
}{
	{affinityInt, columnInt},
	{affinityChar, columnString},
	{affinityClob, columnString},
	{affinityText, columnString},
	{affinityBlob, columnString},
	{affinityReal, columnFloat},
	{affinityFloa, columnFloat},
	{affinityDouble, columnFloat},
}

func affinity(sqlType string) columnType {
	upper := strings.ToUpper(sqlType)
	for _, a := range affinities {
		if strings.Contains(upper, a.needle) {
			return a.typ
		}
	}
	return columnString
}

var columnKinds = [...]func(a *types.Arena) types.Type{
	columnString: func(a *types.Arena) types.Type { return a.String(0) },
	columnInt:    (*types.Arena).Int,
	columnFloat:  (*types.Arena).Float,
}

func (c column) of(a *types.Arena) types.Type {
	return nullable(a, columnKinds[c.typ](a), c.nullable)
}

func nullable(a *types.Arena, t types.Type, null bool) types.Type {
	if !null {
		return t
	}
	return a.Union(t, a.Null())
}
