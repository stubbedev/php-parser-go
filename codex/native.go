package codex

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const errNativeType = "unknown type %s"

func (s *scanner) native(t ast.Type) types.ID {
	if t.IsNil() {
		return 0
	}
	out, ok := s.nativeType(t)
	if !ok {
		s.issue(t.Span(), fmt.Sprintf(errNativeType, t.Span().Text(s.src)))
		return 0
	}
	return out.ID()
}

func (s *scanner) nativeType(t ast.Type) (types.Type, bool) {
	a := s.arena
	switch t.Kind() {
	case ast.KindNamedType:
		return s.namedType(ast.Narrow[ast.NamedType](t).Name())
	case ast.KindNullableType:
		inner, ok := s.nativeType(ast.Narrow[ast.NullableType](t).Inner())
		return a.Union(inner, a.Null()), ok
	case ast.KindUnionType:
		parts, ok := s.nativeTypes(ast.Narrow[ast.UnionType](t).Types())
		return a.Union(parts...), ok
	case ast.KindIntersectionType:
		parts, ok := s.nativeTypes(ast.Narrow[ast.IntersectionType](t).Types())
		return a.Intersection(parts...), ok
	}
	return types.Type{}, false
}

func (s *scanner) nativeTypes(ts ast.Nodes[ast.Type]) ([]types.Type, bool) {
	parts := make([]types.Type, 0, ts.Len())
	for _, part := range ts.All() {
		t, ok := s.nativeType(part)
		if !ok {
			return nil, false
		}
		parts = append(parts, t)
	}
	return parts, true
}

func (s *scanner) namedType(name ast.Name) (types.Type, bool) {
	if r, ok := s.names.Lookup(name.ID()); ok {
		return s.arena.Class(r.Name), true
	}
	lower := strings.ToLower(name.Span().Text(s.src))
	switch lower {
	case token.TextSelf:
		return s.arena.Named(s.scope.self, types.Exact), s.scope.self != token.TextNone
	case token.TextStatic:
		return s.arena.Named(s.scope.self, types.Static), s.scope.self != token.TextNone
	case token.TextParent:
		return s.arena.Named(s.scope.parent, types.Exact), s.scope.parent != token.TextNone
	}
	return s.arena.Keyword(lower)
}
