package symfony

import (
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	envPrefix       = "%env("
	envSuffix       = ")%"
	envNegation     = "not"
	envSeparator    = ":"
	digitSeparator  = "_"
	numberLeadChars = "+-.0123456789"
	floatBits       = 64
	intBase         = 0
)

type entry struct {
	key   string
	value types.Type
}

func shape(dst *types.Arena, entries []entry, list bool) types.Type {
	items := make([]types.Type, len(entries))
	for i, e := range entries {
		key := dst.IntLit(int64(i))
		if !list {
			key = dst.ArrayKeyLit(e.key)
		}
		items[i] = dst.ShapeItem(key, e.value, false)
	}
	return dst.Shape(types.ShapeSpec{Items: items, List: list && len(items) > 0})
}

func phpized(dst *types.Arena, text string) types.Type {
	lower := strings.ToLower(text)
	switch lower {
	case token.TextNull:
		return dst.Null()
	case token.TextTrue:
		return dst.BoolLit(true)
	case token.TextFalse:
		return dst.BoolLit(false)
	}
	if text == token.TextNone || strings.IndexByte(numberLeadChars, text[0]) < 0 || strings.Contains(text, digitSeparator) {
		return textValue(dst, text)
	}
	if n, err := strconv.ParseInt(text, intBase, floatBits); err == nil {
		return dst.IntLit(n)
	}
	if f, err := strconv.ParseFloat(text, floatBits); err == nil {
		return dst.FloatLit(f)
	}
	return textValue(dst, text)
}

func textValue(dst *types.Arena, text string) types.Type {
	inner, ok := strings.CutPrefix(text, envPrefix)
	if !ok || !strings.HasSuffix(inner, envSuffix) {
		return dst.StringLit(text)
	}
	processor, _, processed := strings.Cut(inner[:len(inner)-len(envSuffix)], envSeparator)
	if !processed {
		return dst.String(0)
	}
	if processor == envNegation {
		return dst.Bool()
	}
	if t, ok := dst.Keyword(processor); ok && scalar(t) {
		return t
	}
	return types.Type{}
}

func scalar(t types.Type) bool {
	switch t.Kind() {
	case types.KindBool, types.KindInt, types.KindFloat, types.KindString:
		return true
	}
	return false
}

func constant(dst *types.Arena, v consteval.Value) types.Type {
	switch v.Kind() {
	case consteval.Null:
		return dst.Null()
	case consteval.Bool:
		b, _ := v.Bool()
		return dst.BoolLit(b)
	case consteval.Int:
		n, _ := v.Int()
		return dst.IntLit(n)
	case consteval.String:
		s, _ := v.Text()
		return dst.StringLit(s)
	case consteval.Array:
		entries := make([]entry, 0, len(v.Items()))
		list := true
		for i, item := range v.Items() {
			value := constant(dst, item.Value)
			if value.IsNil() {
				return types.Type{}
			}
			key, keyed := item.Key.Text()
			if n, isInt := item.Key.Int(); isInt {
				key, keyed = strconv.FormatInt(n, 10), n != int64(i)
			}
			list = list && !keyed
			entries = append(entries, entry{key, value})
		}
		return shape(dst, entries, list)
	}
	return types.Type{}
}

func (app *App) setParameter(key string, value types.Type) {
	if !value.IsNil() && !emptyArray(value) {
		value = app.arena.Generalize(value)
	}
	app.parameters[strings.Clone(key)] = value
}
