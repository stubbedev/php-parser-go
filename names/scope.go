package names

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const relativePrefix = "namespace" + string(separator)

type importAt struct {
	target string
	at     uint32
}

type scope struct {
	start     uint32
	namespace string
	imports   [numSymbols]map[string][]importAt
}

type scopes []scope

func (s scopes) at(offset uint32) *scope {
	i, _ := slices.BinarySearchFunc(s, offset+1, func(sc scope, offset uint32) int { return cmp.Compare(sc.start, offset) })
	return &s[i-1]
}

func (sc *scope) qualify(dst []byte, name string) []byte {
	if sc.namespace != "" {
		dst = append(append(dst, sc.namespace...), separator)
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

func (b *buffers) resolve(sc *scope, ref reference) (fallback bool) {
	text := ref.text
	switch ref.form {
	case token.NameFullyQualified:
		b.out = append(b.out[:0], text[1:]...)
	case token.NameRelative:
		b.out = sc.qualify(b.out[:0], text[strings.IndexByte(text, separator)+1:])
	case token.NameQualified:
		first := strings.IndexByte(text, separator)
		if target, ok := b.imported(sc, Class, text[:first], ref.at); ok {
			b.out = append(append(b.out[:0], target...), text[first:]...)
		} else {
			b.out = sc.qualify(b.out[:0], text)
		}
	default:
		if target, ok := b.imported(sc, ref.sym, text, ref.at); ok {
			b.out = append(b.out[:0], target...)
			return false
		}
		b.out = sc.qualify(b.out[:0], text)
		return ref.sym != Class && sc.namespace != ""
	}
	return false
}

func (b *buffers) imported(sc *scope, sym Symbol, alias string, at uint32) (string, bool) {
	list := sc.imports[sym][string(b.aliasKey(alias, sym))]
	for _, imp := range slices.Backward(list) {
		if imp.at <= at {
			return imp.target, true
		}
	}
	return "", false
}

func (b *buffers) aliasKey(alias string, sym Symbol) []byte {
	b.key = append(b.key[:0], alias...)
	if sym == Constant {
		return b.key
	}
	for i, c := range b.key {
		b.key[i] = token.LowerASCII(c)
	}
	return b.key
}

func (t *Table) Class(name string, at uint32) string {
	var b buffers
	b.resolve(t.scopes.at(at), reference{text: name, form: formOf(name), sym: Class, at: at})
	return string(b.out)
}

func (t *Table) Namespace(at uint32) string { return t.scopes.at(at).namespace }
