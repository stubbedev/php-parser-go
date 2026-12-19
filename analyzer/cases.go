package analyzer

import (
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/types"
)

type enumCases struct {
	cb    *codex.Codebase
	parts []types.Type
}

func (e *enumCases) Cases(dst *types.Arena, enum string) (types.Type, bool) {
	k, ok := e.cb.Class(enum)
	if !ok || k.Decl().Kind() != symbols.Enum {
		return types.Type{}, false
	}
	e.parts = e.parts[:0]
	for l := range k.Members() {
		if l.Member().Kind() == symbols.Case {
			e.parts = append(e.parts, dst.EnumCase(k.Name(), l.Name()))
		}
	}
	if len(e.parts) == 0 {
		return types.Type{}, false
	}
	return dst.Union(e.parts...), true
}
