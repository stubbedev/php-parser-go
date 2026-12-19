package wordpress

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	shortcodeAtts      = "shortcode_atts"
	wpSlash            = "wp_slash"
	addslashesGPC      = "addslashes_gpc"
	trailingslashit    = "trailingslashit"
	untrailingslashit  = "untrailingslashit"
	backslashit        = "backslashit"
	stripslashesOnly   = "stripslashes_from_strings_only"
	normalizeSpace     = "normalize_whitespace"
	wpParseURL         = "wp_parse_url"
	escSQL             = "esc_sql"
	urlScheme          = "scheme"
	urlHost            = "host"
	urlPort            = "port"
	urlUser            = "user"
	urlPass            = "pass"
	urlPath            = "path"
	urlQuery           = "query"
	urlFragment        = "fragment"
	slash              = string(rune(token.CharSlash))
	slashes            = slash + namespaceSeparator
	zero               = string(rune(nulEscape))
	portMax            = 65535
	allComponents      = -1
	slashed            = string(rune(token.CharSingleQuote)) + string(rune(token.CharDoubleQuote)) + namespaceSeparator
	backslash          = token.CharBackslash
	nul                = 0
	nulEscape          = '0'
	firstArg, valueArg = 0, 1
)

var urlComponents = [...]string{urlScheme, urlHost, urlPort, urlUser, urlPass, urlPath, urlQuery, urlFragment}

const portComponent = 2

type returning struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returning) Callees() []analyzer.Callee { return e.callees }

func (e returning) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func functions(names ...string) []analyzer.Callee {
	out := make([]analyzer.Callee, len(names))
	for i, n := range names {
		out[i] = analyzer.Callee{Name: n}
	}
	return out
}

func stringReturns() []returning {
	return []returning{
		{functions(shortcodeAtts), shortcodeAttsType},
		{functions(wpSlash, addslashesGPC), onFirst(slashedType)},
		{functions(trailingslashit), onStrings(trailingType)},
		{functions(untrailingslashit), onStrings(untrailingType)},
		{functions(backslashit), onStrings(backslashType)},
		{functions(stripslashesOnly), onFirst(stripslashedType)},
		{functions(normalizeSpace), onStrings(normalizedType)},
		{functions(wpParseURL), parseURLType},
		{functions(escSQL), onFirst(escapedType)},
	}
}

func onFirst(mapping func(a *types.Arena) types.Mapping) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return types.Type{}, false
		}
		return c.Arena.Map(c.Args[firstArg], mapping(c.Arena)), true
	}
}

func onStrings(mapping func(a *types.Arena, atom types.Type) types.Type) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return types.Type{}, false
		}
		arg := c.Args[firstArg]
		for atom := range arg.Atoms() {
			if k := atom.Kind(); k != types.KindString && k != types.KindStringLit {
				return types.Type{}, false
			}
		}
		return c.Arena.Map(arg, func(atom types.Type) (types.Type, bool) { return mapping(c.Arena, atom), true }), true
	}
}

func trailingType(a *types.Arena, atom types.Type) types.Type {
	if atom.Kind() == types.KindStringLit {
		return a.StringLit(strings.TrimRight(atom.Literal(), slashes) + slash)
	}
	return a.String(types.NonEmpty | types.NonFalsy)
}

func untrailingType(a *types.Arena, atom types.Type) types.Type {
	if atom.Kind() == types.KindStringLit {
		return a.StringLit(strings.TrimRight(atom.Literal(), slashes))
	}
	return a.String(0)
}

func backslashType(a *types.Arena, atom types.Type) types.Type {
	nonEmpty := atom.Kind() == types.KindStringLit && atom.Literal() != token.TextNone || atom.Kind() == types.KindString && atom.StringFlags()&(types.NonEmpty|types.Numeric) != 0
	if !nonEmpty {
		return atom
	}
	return a.String(types.NonEmpty | types.NonFalsy)
}

func normalizedType(a *types.Arena, atom types.Type) types.Type {
	if atom.Kind() == types.KindStringLit {
		trimmed := strings.TrimSpace(atom.Literal())
		if trimmed == token.TextNone || trimmed == zero {
			return a.StringLit(trimmed)
		}
		return a.String(types.NonEmpty | types.NonFalsy)
	}
	switch flags := atom.StringFlags(); {
	case flags&types.NonFalsy != 0:
		return a.String(types.NonEmpty)
	case flags&types.NonEmpty != 0:
		return a.String(0)
	}
	return atom
}

func slashedType(a *types.Arena) types.Mapping {
	var m types.Mapping
	m = func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindStringLit:
			return a.StringLit(addslashes(atom.Literal())), true
		case types.KindShapeItem:
			return a.ShapeItem(atom.Key(), a.Map(atom.Value(), m), atom.Optional()), true
		case types.KindArray:
			return a.Array(atom.Key(), a.Map(atom.Value(), m), size(atom)), true
		}
		return types.Type{}, false
	}
	return m
}

func stripslashedType(a *types.Arena) types.Mapping {
	return func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindStringLit:
			return a.StringLit(stripslashes(atom.Literal())), true
		case types.KindString:
			return a.String(0), true
		}
		return atom, true
	}
}

func escapedType(a *types.Arena) types.Mapping {
	var m types.Mapping
	m = func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindShapeItem:
			return a.ShapeItem(atom.Key(), a.Map(atom.Value(), m), atom.Optional()), true
		case types.KindShape:
			return types.Type{}, false
		case types.KindArray:
			return a.Array(atom.Key(), a.Map(atom.Value(), m), size(atom)), true
		case types.KindList:
			return a.List(a.Map(atom.Value(), m), size(atom)), true
		case types.KindInt, types.KindIntLit, types.KindFloat, types.KindFloatLit, types.KindBool, types.KindTrue, types.KindFalse,
			types.KindString, types.KindStringLit, types.KindNumeric, types.KindScalar:
			return a.String(0), true
		case types.KindMixed:
			return atom, true
		}
		return a.StringLit(token.TextNone), true
	}
	return m
}

func size(t types.Type) types.Size {
	if t.NonEmpty() {
		return types.NonEmptySize
	}
	return types.MaybeEmpty
}

func addslashes(s string) string {
	if !strings.ContainsAny(s, slashed) && strings.IndexByte(s, nul) < 0 {
		return s
	}
	var b strings.Builder
	for i := range len(s) {
		switch c := s[i]; {
		case c == nul:
			b.WriteByte(backslash)
			b.WriteByte(nulEscape)
		case strings.IndexByte(slashed, c) >= 0:
			b.WriteByte(backslash)
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func stripslashes(s string) string {
	if strings.IndexByte(s, backslash) < 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != backslash {
			b.WriteByte(c)
			continue
		}
		i++
		switch {
		case i == len(s):
		case s[i] == nulEscape:
			b.WriteByte(nul)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func shortcodeAttsType(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) < 2 {
		return types.Type{}, false
	}
	a, pairs, atts := c.Arena, c.Args[firstArg], c.Args[valueArg]
	if atts.Kind() == types.KindShape && atts.Len() == 0 && !atts.Unsealed() {
		return pairs, true
	}
	return a.Map(pairs, func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindShape:
			if atom.Unsealed() {
				return atom, true
			}
			items := make([]types.Type, 0, atom.Len())
			for item := range atom.Elems() {
				items = append(items, a.ShapeItem(item.Key(), overridden(a, item, atts), item.Optional()))
			}
			return a.Shape(types.ShapeSpec{Items: items, List: atom.IsList()}), true
		case types.KindArray:
			return a.Array(atom.Key(), a.Union(atom.Value(), a.String(0)), size(atom)), true
		}
		return atom, true
	}), true
}

func overridden(a *types.Arena, pair, atts types.Type) types.Type {
	if atts.Kind() != types.KindShape || atts.Unsealed() {
		return a.Union(pair.Value(), a.String(0))
	}
	for item := range atts.Elems() {
		if !sameKey(item.Key(), pair.Key()) {
			continue
		}
		if item.Optional() {
			return a.Union(pair.Value(), item.Value())
		}
		return item.Value()
	}
	return pair.Value()
}

func sameKey(x, y types.Type) bool {
	if x.Kind() != y.Kind() {
		return false
	}
	if x.Kind() == types.KindIntLit {
		return x.IntValue() == y.IntValue()
	}
	return x.Literal() == y.Literal()
}

func parseURLType(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	a := c.Arena
	if len(c.Args) == 1 {
		return a.Union(components(a), a.False()), true
	}
	component := c.Args[valueArg]
	if component.Kind() != types.KindIntLit {
		parts := []types.Type{a.False(), a.Null(), port(a), a.String(0), components(a)}
		return a.Union(parts...), true
	}
	switch v := component.IntValue(); {
	case v == allComponents:
		return a.Union(components(a), a.False()), true
	case v == portComponent:
		return a.Union(port(a), a.False(), a.Null()), true
	case v >= 0 && v < int64(len(urlComponents)):
		return a.Union(a.String(0), a.False(), a.Null()), true
	}
	return a.False(), true
}

func port(a *types.Arena) types.Type {
	return a.IntRange(types.Range{Min: 0, Max: portMax, HasMin: true, HasMax: true})
}

func components(a *types.Arena) types.Type {
	items := make([]types.Type, len(urlComponents))
	for i, name := range urlComponents {
		value := a.String(0)
		if i == portComponent {
			value = port(a)
		}
		items[i] = a.ShapeItem(a.StringLit(name), value, true)
	}
	return a.Shape(types.ShapeSpec{Items: items})
}
