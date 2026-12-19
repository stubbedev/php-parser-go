package phpunit

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/phpdoc"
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

type narrowing func(a *types.Arena, args []types.Type) (types.Type, bool)

type assertRule struct {
	callees []analyzer.Callee
	arg     int
	negated bool
	narrow  narrowing
	out     [1]analyzer.Narrowing
}

func (r *assertRule) Callees() []analyzer.Callee { return r.callees }

func (r *assertRule) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.Asserts || len(c.Args) <= r.arg {
		return nil
	}
	t, ok := r.narrow(c.Arena, c.Args)
	if !ok {
		return nil
	}
	r.out[0] = analyzer.Narrowing{Arg: r.arg, Type: t, Negated: r.negated}
	return r.out[:]
}

func rule(name string, arg int, negated bool, narrow narrowing) *assertRule {
	method := assertPrefix + name
	return &assertRule{
		callees: []analyzer.Callee{{Class: classAssert, Name: method}, {Name: functionPrefix + method}},
		arg:     arg, negated: negated, narrow: narrow,
	}
}

func (r *resolver) assertRules() []*assertRule {
	rules := make([]*assertRule, 0, 2*(len(isChecks)+len(valueChecks))+9)
	for _, c := range isChecks {
		narrow := keyword(c.keyword)
		rules = append(rules, rule(wordIs+c.suffix, actualArg, false, narrow), rule(wordIs+wordNot+c.suffix, actualArg, true, narrow))
	}
	for _, c := range valueChecks {
		narrow := keyword(c.keyword)
		rules = append(rules, rule(c.suffix, actualArg, false, narrow), rule(wordNot+c.suffix, actualArg, true, narrow))
	}
	return append(rules,
		rule(suffixEmpty, actualArg, false, keyword(phpdoc.KeywordEmpty)),
		rule(wordNot+suffixEmpty, actualArg, false, keyword(phpdoc.KeywordNonEmptyMixed)),
		rule(suffixInstanceOf, checkedArg, false, r.expectedInstance),
		rule(wordNot+suffixInstanceOf, checkedArg, true, r.expectedInstance),
		rule(suffixSame, checkedArg, false, expected),
		rule(wordNot+suffixSame, checkedArg, true, singleton),
		rule(suffixInternalType, checkedArg, false, internalType),
		rule(wordNot+suffixInternalType, checkedArg, true, internalType),
		rule(suffixOnlyInstances, checkedArg, false, r.onlyInstances),
	)
}

func keyword(word string) narrowing {
	return func(a *types.Arena, _ []types.Type) (types.Type, bool) { return a.Keyword(word) }
}

func (r *resolver) expectedInstance(a *types.Arena, args []types.Type) (types.Type, bool) {
	return r.instance(a, args[expectedArg])
}

func (r *resolver) onlyInstances(a *types.Arena, args []types.Type) (types.Type, bool) {
	t, ok := r.instance(a, args[expectedArg])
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
	t := args[expectedArg]
	switch t.Kind() {
	case types.KindNull, types.KindTrue, types.KindFalse, types.KindIntLit, types.KindStringLit, types.KindClassStringLit, types.KindEnumCase:
		return t, true
	}
	return types.Type{}, false
}

func internalType(a *types.Arena, args []types.Type) (types.Type, bool) {
	t := args[expectedArg]
	if t.Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	return a.Keyword(strings.ToLower(t.Literal()))
}
