package codex

import (
	"fmt"
	"slices"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	errNativeType  = "unknown type %s"
	maxNativeParts = 16
)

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
		parts, ok := nativeParts(a, ast.Narrow[ast.UnionType](t).Types(), src)
		return a.Union(parts.types()...), ok
	case ast.KindIntersectionType:
		parts, ok := nativeParts(a, ast.Narrow[ast.IntersectionType](t).Types(), src)
		return a.Intersection(parts.types()...), ok
	}
	return types.Type{}, false
}

type parts struct {
	buf  [maxNativeParts]types.Type
	n    int
	more []types.Type
}

func (p *parts) add(t types.Type) {
	switch {
	case p.more != nil:
		p.more = append(p.more, t)
	case p.n == len(p.buf):
		p.more = append(slices.Clone(p.buf[:]), t)
	default:
		p.buf[p.n] = t
		p.n++
	}
}

func (p *parts) types() []types.Type {
	if p.more != nil {
		return p.more
	}
	return p.buf[:p.n]
}

func nativeParts(a *types.Arena, ts ast.Nodes[ast.Type], src Source) (parts, bool) {
	var out parts
	for i := range ts.Len() {
		t, ok := NativeType(a, ts.At(i), src)
		if !ok {
			return parts{}, false
		}
		out.add(t)
	}
	return out, true
}

func namedType(a *types.Arena, name ast.Name, src Source) (types.Type, bool) {
	if r, ok := src.Names.Lookup(name.ID()); ok {
		return a.Class(r.Name), true
	}
	if ref, ok := ClassNamed(name, src); ok {
		return a.Named(ref.Name, ref.Late), true
	}
	var buf [keyBuffer]byte
	return a.Keyword(string(token.AppendLowerASCII(buf[:0], name.Span().Text(src.Text))))
}
