package names

import (
	"cmp"
	"slices"
	"sort"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const relativePrefix = "namespace" + string(separator)

type span struct{ at, length uint32 }

func (s span) in(text string) string { return text[s.at : s.at+s.length] }

type importAt struct {
	symbol Symbol
	key    span
	target span
	at     uint32
}

type scope struct {
	start     uint32
	namespace span
	imports   span
}

type scopes []scope

func (s scopes) at(offset uint32) scope {
	i, _ := slices.BinarySearchFunc(s, offset+1, func(sc scope, offset uint32) int { return cmp.Compare(sc.start, offset) })
	return s[i-1]
}

type view struct {
	text    string
	imports []importAt
}

func (v view) qualify(sc scope, dst []byte, name string) []byte {
	if sc.namespace.length > 0 {
		dst = append(append(dst, sc.namespace.in(v.text)...), separator)
	}
	return append(dst, name...)
}

type reference struct {
	text string
	form token.Kind
	sym  Symbol
	at   uint32
}

func formOf(text string) token.Kind {
	switch {
	case strings.HasPrefix(text, string(separator)):
		return token.NameFullyQualified
	case len(text) > len(relativePrefix) && strings.EqualFold(text[:len(relativePrefix)], relativePrefix):
		return token.NameRelative
	case strings.IndexByte(text, separator) >= 0:
		return token.NameQualified
	}
	return token.Identifier
}

type buffers struct {
	out []byte
	key []byte
}

func (b *buffers) resolve(v view, sc scope, ref reference) (fallback bool) {
	text := ref.text
	switch ref.form {
	case token.NameFullyQualified:
		b.out = append(b.out[:0], text[1:]...)
	case token.NameRelative:
		b.out = v.qualify(sc, b.out[:0], text[strings.IndexByte(text, separator)+1:])
	case token.NameQualified:
		first := strings.IndexByte(text, separator)
		if target, ok := b.imported(v, sc, Class, text[:first], ref.at); ok {
			b.out = append(append(b.out[:0], target...), text[first:]...)
		} else {
			b.out = v.qualify(sc, b.out[:0], text)
		}
	default:
		if target, ok := b.imported(v, sc, ref.sym, text, ref.at); ok {
			b.out = append(b.out[:0], target...)
			return false
		}
		b.out = v.qualify(sc, b.out[:0], text)
		return ref.sym != Class && sc.namespace.length > 0
	}
	return false
}

func (b *buffers) imported(v view, sc scope, sym Symbol, alias string, at uint32) (string, bool) {
	if sc.imports.length == 0 {
		return token.TextNone, false
	}
	key := b.aliasKey(alias, sym)
	list := v.imports[sc.imports.at : sc.imports.at+sc.imports.length]
	order := func(imp importAt) int {
		return cmp.Or(cmp.Compare(imp.symbol, sym), compareKey(imp.key.in(v.text), key))
	}
	end := sort.Search(len(list), func(i int) bool { return order(list[i]) > 0 })
	for _, imp := range slices.Backward(list[:end]) {
		if order(imp) != 0 {
			break
		}
		if imp.at <= at {
			return imp.target.in(v.text), true
		}
	}
	return token.TextNone, false
}

func compareKey(s string, key []byte) int {
	for i := range min(len(s), len(key)) {
		if c := cmp.Compare(s[i], key[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(s), len(key))
}

func byKey(text string) func(a, b importAt) int {
	return func(a, b importAt) int {
		return cmp.Or(cmp.Compare(a.symbol, b.symbol), strings.Compare(a.key.in(text), b.key.in(text)))
	}
}

func (b *buffers) aliasKey(alias string, sym Symbol) []byte {
	b.key = appendKey(b.key[:0], alias, sym)
	return b.key
}

func appendKey[T string | []byte](dst []byte, alias T, sym Symbol) []byte {
	start := len(dst)
	dst = append(dst, alias...)
	if sym == Constant {
		return dst
	}
	for i, c := range dst[start:] {
		dst[start+i] = token.LowerASCII(c)
	}
	return dst
}

func (t *Table) view() view { return view{t.text, t.imports} }

func (t *Table) Class(name string, at uint32) string {
	var b buffers
	b.resolve(t.view(), t.scopes.at(at), reference{text: name, form: formOf(name), sym: Class, at: at})
	return string(b.out)
}

func (t *Table) Namespace(at uint32) string { return t.scopes.at(at).namespace.in(t.text) }
