package wordpress

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classUnitTestCase = "WP_UnitTestCase_Base"
	classError        = "WP_Error"
	assertError       = "assertWPError"
	assertNotError    = "assertNotWPError"
)

func Extensions(cb *codex.Codebase, site *Site) analyzer.Extensions {
	returns := append(stringReturns(),
		returning{functions(applyFilters), site.filtered(passed)},
		returning{functions(applyFiltersRef, applyFiltersOld), site.filtered(firstItem)},
	)
	out := analyzer.Extensions{
		ReturnTypes: make([]analyzer.ReturnTypeExtension, 0, len(returns)+1),
		Specifiers:  []analyzer.TypeSpecifyingExtension{errorAssertion{assertError, false}, errorAssertion{assertNotError, true}},
	}
	for _, e := range returns {
		out.ReturnTypes = append(out.ReturnTypes, e)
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

type errorAssertion struct {
	method  string
	negated bool
}

func (e errorAssertion) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: classUnitTestCase, Name: e.method}}
}

func (e errorAssertion) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.Asserts {
		return nil
	}
	return []analyzer.Narrowing{{Arg: firstArg, Type: c.Arena.Class(classError), Negated: e.negated}}
}
