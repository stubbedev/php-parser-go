package codex

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/types"
)

const errNativeType = "unknown type %s"

func (s *scanner) native(t ast.Type) types.ID {
	if t.IsNil() {
		return 0
	}
	out, ok := NativeType(s.arena, t, s.source())
	if !ok {
		s.issue(t.Span(), fmt.Sprintf(errNativeType, t.Span().Text(s.src)))
		return 0
	}
	return out.ID()
}

type Source struct {
	Text  string
	Names *names.Table
	In    Enclosing
}

func NativeType(a *types.Arena, t ast.Type, src Source) (types.Type, bool) {
	switch t.Kind() {
	case ast.KindNamedType:
		return namedType(a, ast.Narrow[ast.NamedType](t).Name(), src)
	case ast.KindNullableType:
		inner, ok := NativeType(a, ast.Narrow[ast.NullableType](t).Inner(), src)
		return a.Union(inner, a.Null()), ok
	case ast.KindUnionType:
		parts, ok := nativeTypes(a, ast.Narrow[ast.UnionType](t).Types(), src)
		return a.Union(parts...), ok
	case ast.KindIntersectionType:
		parts, ok := nativeTypes(a, ast.Narrow[ast.IntersectionType](t).Types(), src)
		return a.Intersection(parts...), ok
	}
	return types.Type{}, false
}

func nativeTypes(a *types.Arena, ts ast.Nodes[ast.Type], src Source) ([]types.Type, bool) {
	parts := make([]types.Type, 0, ts.Len())
	for _, part := range ts.All() {
		t, ok := NativeType(a, part, src)
		if !ok {
			return nil, false
		}
		parts = append(parts, t)
	}
	return parts, true
}

func namedType(a *types.Arena, name ast.Name, src Source) (types.Type, bool) {
	if r, ok := src.Names.Lookup(name.ID()); ok {
		return a.Class(r.Name), true
	}
	if ref, ok := ClassNamed(name, src); ok {
		return a.Named(ref.Name, ref.Late), true
	}
	return a.Keyword(strings.ToLower(name.Span().Text(src.Text)))
}
