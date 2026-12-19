package wordpress

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classUnitTestCase = "WP_UnitTestCase_Base"
	classError        = "WP_Error"
	assertError       = "assertWPError"
	assertNotError    = "assertNotWPError"
)

func Extensions(cb *codex.Codebase, site *Site) analyzer.Extensions {
	out := analyzer.Extensions{
		ReturnTypes: extension.ReturnTypes(stringReturns(), []extension.Return{
			{On: extension.Callees(token.TextNone, applyFilters), Of: site.filtered(passed)},
			{On: extension.Callees(token.TextNone, applyFiltersRef, applyFiltersOld), Of: site.filtered(firstItem)},
		}),
		Specifiers: extension.Specifiers([]*extension.Assertion{errorAssertion(assertError, false), errorAssertion(assertNotError, true)}),
	}
	if site.present&Core != 0 {
		r := newRefined(cb)
		out.ReturnTypes = append(out.ReturnTypes, r)
		out.Specifiers = append(out.Specifiers, refinedAsserts{r})
	}
	return out
}

func passed(t types.Type) types.Type { return t }

func firstItem(t types.Type) types.Type {
	switch t.Kind() {
	case types.KindList:
		return t.Value()
	case types.KindShape:
		for item := range t.Elems() {
			if key := item.Key(); key.Kind() == types.KindIntLit && key.IntValue() == 0 {
				return item.Value()
			}
		}
	}
	return types.Type{}
}

func (s *Site) filtered(value func(types.Type) types.Type) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return types.Type{}, false
		}
		if hook := c.Args[firstArg]; hook.Kind() == types.KindStringLit {
			if t, ok := s.hooks[hook.Literal()]; ok {
				return c.Arena.Import(t), true
			}
		}
		if len(c.Args) <= valueArg {
			return types.Type{}, false
		}
		v := value(c.Args[valueArg])
		if v.IsNil() {
			return types.Type{}, false
		}
		return c.Arena.Map(v, filterable(c.Arena)), true
	}
}

func filterable(a *types.Arena) types.Mapping {
	return func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindNull, types.KindMixed:
			return a.Mixed(types.MixedAny), true
		case types.KindArray, types.KindList, types.KindShape:
			return a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty), true
		}
		return a.Generalize(atom), true
	}
}

func errorAssertion(method string, negated bool) *extension.Assertion {
	return &extension.Assertion{
		On: extension.Callees(classUnitTestCase, method), Arg: firstArg, Need: firstArg, Negated: negated,
		Narrow: func(a *types.Arena, _ []types.Type) (types.Type, bool) { return a.Class(classError), true },
	}
}
