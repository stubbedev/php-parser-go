package phpunit

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	assertPrefix = "assert"
	wordIs       = "Is"
	wordNot      = "Not"

	suffixArray          = "Array"
	suffixBool           = "Bool"
	suffixFloat          = "Float"
	suffixInt            = "Int"
	suffixNumeric        = "Numeric"
	suffixObject         = "Object"
	suffixResource       = "Resource"
	suffixClosedResource = "ClosedResource"
	suffixString         = "String"
	suffixScalar         = "Scalar"
	suffixCallable       = "Callable"
	suffixIterable       = "Iterable"
	suffixList           = "List"
	suffixNull           = "Null"
	suffixTrue           = "True"
	suffixFalse          = "False"
	suffixEmpty          = "Empty"
	suffixInstanceOf     = "InstanceOf"
	suffixSame           = "Same"
	suffixInternalType   = "InternalType"
	suffixOnlyInstances  = "ContainsOnlyInstancesOf"

	actualArg   = 0
	expectedArg = 0
	checkedArg  = 1
)

type keywordCheck struct {
	suffix  string
	keyword string
}

var isChecks = [...]keywordCheck{
	{suffixArray, token.TextArray},
	{suffixBool, token.TextBool},
	{suffixFloat, token.TextFloat},
	{suffixInt, token.TextInt},
	{suffixNumeric, phpdoc.KeywordNumeric},
	{suffixObject, token.TextObject},
	{suffixResource, phpdoc.KeywordResource},
	{suffixClosedResource, phpdoc.KeywordClosedResource},
	{suffixString, token.TextString},
	{suffixScalar, phpdoc.KeywordScalar},
	{suffixCallable, token.TextCallable},
	{suffixIterable, token.TextIterable},
	{suffixList, phpdoc.KeywordList},
}

var valueChecks = [...]keywordCheck{
	{suffixNull, token.TextNull}, {suffixTrue, token.TextTrue}, {suffixFalse, token.TextFalse},
}

func rule(name string, arg int, negated bool, narrow extension.Narrow) *extension.Assertion {
	method := assertPrefix + name
	return &extension.Assertion{
		On:  []analyzer.Callee{{Class: classAssert, Name: method}, {Name: functionPrefix + method}},
		Arg: arg, Need: arg, Negated: negated, Narrow: narrow,
	}
}

func (r *resolver) assertRules() []*extension.Assertion {
	rules := make([]*extension.Assertion, 0, 2*(len(isChecks)+len(valueChecks))+9)
	for _, c := range isChecks {
		narrow := extension.Keyword(c.keyword)
		rules = append(rules, rule(wordIs+c.suffix, actualArg, false, narrow), rule(wordIs+wordNot+c.suffix, actualArg, true, narrow))
	}
	for _, c := range valueChecks {
		narrow := extension.Keyword(c.keyword)
		rules = append(rules, rule(c.suffix, actualArg, false, narrow), rule(wordNot+c.suffix, actualArg, true, narrow))
	}
	return append(rules,
		rule(suffixEmpty, actualArg, false, extension.Keyword(phpdoc.KeywordEmpty)),
		rule(wordNot+suffixEmpty, actualArg, false, extension.Keyword(phpdoc.KeywordNonEmptyMixed)),
		rule(suffixInstanceOf, checkedArg, false, r.expectedInstance),
		rule(wordNot+suffixInstanceOf, checkedArg, true, r.expectedInstance),
		rule(suffixSame, checkedArg, false, expected),
		rule(wordNot+suffixSame, checkedArg, true, singleton),
		rule(suffixInternalType, checkedArg, false, internalType),
		rule(wordNot+suffixInternalType, checkedArg, true, internalType),
		rule(suffixOnlyInstances, checkedArg, false, r.onlyInstances),
	)
}

func (r *resolver) expectedInstance(a *types.Arena, args []types.Type) (types.Type, bool) {
	return extension.Instance(r.cb, a, args[expectedArg])
}

func (r *resolver) onlyInstances(a *types.Arena, args []types.Type) (types.Type, bool) {
	t, ok := extension.Instance(r.cb, a, args[expectedArg])
	if !ok {
		return types.Type{}, false
	}
	return a.Iterable(a.Mixed(types.MixedAny), t), true
}

func expected(_ *types.Arena, args []types.Type) (types.Type, bool) {
	t := args[expectedArg]
	return t, !t.IsNil()
}

func singleton(_ *types.Arena, args []types.Type) (types.Type, bool) {
	return extension.Singleton(args[expectedArg])
}

func internalType(a *types.Arena, args []types.Type) (types.Type, bool) {
	t := args[expectedArg]
	if t.Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	return a.Keyword(strings.ToLower(t.Literal()))
}
