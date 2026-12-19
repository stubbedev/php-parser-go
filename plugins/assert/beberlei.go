package assert

import (
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classAssertion = `Assert\Assertion`

	checkIsObject        = "isObject"
	checkIsResource      = "isResource"
	checkObjectOrClass   = "objectOrClass"
	checkNotIsInstanceOf = "notIsInstanceOf"
	checkNotBlank        = "notBlank"
	checkNoContent       = "noContent"
	checkChoice          = "choice"
	checkIsJSONString    = "isJsonString"
)

func (r *resolver) beberlei() library {
	return library{
		class:    classAssertion,
		variants: []variant{plain(), nullOr(prefixNullOr), all(prefixAll)},
		checks: []check{
			is(checkString, token.TextString), is(checkInteger, token.TextInt), is(checkFloat, token.TextFloat),
			is(checkNumeric, phpdoc.KeywordNumeric), is(checkIntegerish, phpdoc.KeywordNumeric),
			is(checkBoolean, token.TextBool), is(checkScalar, phpdoc.KeywordScalar), is(checkIsObject, token.TextObject),
			given(checkObjectOrClass, objectOrClass), is(checkIsResource, phpdoc.KeywordResource),
			is(checkIsCallable, token.TextCallable), is(checkIsArray, token.TextArray),
			given(checkIsTraversable, instanceOfClass(types.ClassTraversable)),
			given(checkIsCountable, orArray(builtins.ClassCountable)), given(checkIsArrayAccessible, orArray(builtins.ClassArrayAccess)),
			is(checkTrue, token.TextTrue), is(checkFalse, token.TextFalse), is(checkNull, token.TextNull),
			isNot(checkNotNull, token.TextNull), is(checkNotEmpty, phpdoc.KeywordNonEmptyMixed),
			is(checkNotBlank, phpdoc.KeywordNonEmptyMixed), is(checkNoContent, phpdoc.KeywordEmpty),
			is(checkIsJSONString, token.TextString),
			is(checkClassExists, phpdoc.KeywordClassString), is(checkInterfaceExists, phpdoc.KeywordInterfaceString),
			against(checkIsInstanceOf, false, r.instanceOf), against(checkNotIsInstanceOf, true, r.instanceOf),
			against(checkSubclassOf, false, r.classOrInstance), against(checkImplementsInterface, false, r.classOrInstance),
			against(checkSame, false, same), against(checkNotSame, true, singleton),
			against(checkInArray, false, oneOf), against(checkChoice, false, oneOf),
			against(checkMinLength, false, atLeastOne(phpdoc.KeywordNonEmptyString)),
			against(checkMinCount, false, atLeastOne(phpdoc.KeywordNonEmptyMixed)),
		},
	}
}
