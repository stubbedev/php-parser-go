package nette

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodIs           = "is"
	methodAssert       = "assert"
	methodIsNumeric    = "isNumeric"
	methodIsNumericInt = "isNumericInt"
	methodIsUnicode    = "isUnicode"
	methodIsList       = "isList"
	methodIsEmail      = "isEmail"
	methodIsURL        = "isUrl"
	methodIsURI        = "isUri"
	typeSeparator      = "|"
	typeModifier       = ":"
	nullablePrefix     = "?"
	expectedNumericInt = "numericint"
	expectedUnicode    = "unicode"
	expectedEmail      = "email"
	expectedURL        = "url"
	expectedURI        = "uri"
	expectedPattern    = "pattern"
	expectedAlnum      = "alnum"
	expectedAlpha      = "alpha"
	expectedDigit      = "digit"
	expectedLower      = "lower"
	expectedUpper      = "upper"
	expectedSpace      = "space"
	expectedXdigit     = "xdigit"
	expectedIdentifier = "identifier"
	expectedType       = "type"
	expectedClass      = "class"
	expectedInterface  = "interface"
	expectedFile       = "file"
	expectedDirectory  = "directory"
	valueArg           = 0
	expectedArg        = 1
)

type check struct {
	class  string
	method string
	when   codex.AssertKind
	spec   string
}

var checks = [...]check{
	{classValidators, methodIs, codex.AssertsIfTrue, token.TextNone},
	{classValidators, methodAssert, codex.Asserts, token.TextNone},
	{classValidators, methodIsNumeric, codex.AssertsIfTrue, phpdoc.KeywordNumeric},
	{classValidators, methodIsNumericInt, codex.AssertsIfTrue, expectedNumericInt},
	{classValidators, methodIsUnicode, codex.AssertsIfTrue, expectedUnicode},
	{classValidators, methodIsList, codex.AssertsIfTrue, phpdoc.KeywordList},
	{classValidators, methodIsEmail, codex.AssertsIfTrue, expectedEmail},
	{classValidators, methodIsURL, codex.AssertsIfTrue, expectedURL},
	{classValidators, methodIsURI, codex.AssertsIfTrue, expectedURI},
	{classArrays, methodIsList, codex.AssertsIfTrue, phpdoc.KeywordList},
}

type loose func(*types.Arena) types.Type

func stringType(dst *types.Arena) types.Type { return dst.String(0) }

var looseTypes = map[string]loose{
	phpdoc.KeywordNumeric: (*types.Arena).Numeric,
	token.TextCallable:    func(dst *types.Arena) types.Type { return dst.Callable(types.CallableSpec{}) },
	expectedNumericInt:    func(dst *types.Arena) types.Type { return dst.Union(dst.Int(), dst.String(types.Numeric)) },
	expectedUnicode:       stringType, expectedEmail: stringType, expectedURL: stringType, expectedURI: stringType,
	expectedPattern: stringType, expectedAlnum: stringType, expectedAlpha: stringType, expectedDigit: stringType,
	expectedLower: stringType, expectedUpper: stringType, expectedSpace: stringType, expectedXdigit: stringType,
	expectedIdentifier: stringType, expectedType: stringType, expectedClass: stringType,
	expectedInterface: stringType, expectedFile: stringType, expectedDirectory: stringType,
}

type validation struct{ r resolver }

func (validation) Callees() []analyzer.Callee {
	out := make([]analyzer.Callee, len(checks))
	for i, c := range checks {
		out[i] = analyzer.Callee{Class: c.class, Name: c.method}
	}
	return out
}

func (v validation) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	k, ok := v.r.cb.Class(c.Callee.Class)
	if !ok || len(c.Args) <= valueArg {
		return nil
	}
	for _, chk := range checks {
		if !strings.EqualFold(chk.method, c.Callee.Name) || !k.Extends(chk.class) {
			continue
		}
		t, exact, ok := v.typeOf(c, chk)
		switch {
		case !ok:
			return nil
		case when == chk.when:
			return []analyzer.Narrowing{{Arg: valueArg, Type: t}}
		case when == codex.AssertsIfFalse && chk.when == codex.AssertsIfTrue && exact:
			return []analyzer.Narrowing{{Arg: valueArg, Type: t, Negated: true}}
		}
		return nil
	}
	return nil
}

func (v validation) typeOf(c analyzer.Call, chk check) (types.Type, bool, bool) {
	if chk.spec != token.TextNone {
		return v.expected(c.Arena, chk.spec)
	}
	if len(c.Args) <= expectedArg {
		return types.Type{}, false, false
	}
	spec, ok := extension.Text(c.Args[expectedArg])
	if !ok {
		return types.Type{}, false, false
	}
	return v.expected(c.Arena, spec)
}

func (v validation) expected(dst *types.Arena, spec string) (types.Type, bool, bool) {
	exact := true
	var buf [inlineAtoms]types.Type
	parts := buf[:0]
	for rest, more := spec, true; more; {
		var part string
		part, rest, more = strings.Cut(rest, typeSeparator)
		part, nullable := strings.CutPrefix(part, nullablePrefix)
		if nullable {
			parts = append(parts, dst.Null())
		}
		name, _, modified := strings.Cut(part, typeModifier)
		exact = exact && !modified
		lower := strings.ToLower(name)
		if build, ok := looseTypes[lower]; ok {
			parts, exact = append(parts, build(dst)), false
			continue
		}
		if t, ok := dst.Keyword(lower); ok {
			parts = append(parts, t)
			continue
		}
		k, ok := v.r.cb.Class(name)
		if !ok {
			return types.Type{}, false, false
		}
		parts = append(parts, dst.Named(k.Name(), types.Exact))
	}
	return dst.Union(parts...), exact, true
}
