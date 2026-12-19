package assert

import (
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classWebmozart = `Webmozart\Assert\Assert`

	prefixNullOr    = "nullOr"
	prefixAll       = "all"
	prefixAllNullOr = "allNullOr"

	checkString              = "string"
	checkStringNotEmpty      = "stringNotEmpty"
	checkInteger             = "integer"
	checkPositiveInteger     = "positiveInteger"
	checkNatural             = "natural"
	checkFloat               = "float"
	checkNumeric             = "numeric"
	checkIntegerish          = "integerish"
	checkBoolean             = "boolean"
	checkScalar              = "scalar"
	checkObject              = "object"
	checkResource            = "resource"
	checkIsCallable          = "isCallable"
	checkIsArray             = "isArray"
	checkIsIterable          = "isIterable"
	checkIsTraversable       = "isTraversable"
	checkIsList              = "isList"
	checkIsNonEmptyList      = "isNonEmptyList"
	checkIsMap               = "isMap"
	checkIsNonEmptyMap       = "isNonEmptyMap"
	checkIsCountable         = "isCountable"
	checkIsArrayAccessible   = "isArrayAccessible"
	checkTrue                = "true"
	checkFalse               = "false"
	checkNull                = "null"
	checkNotFalse            = "notFalse"
	checkNotNull             = "notNull"
	checkNotEmpty            = "notEmpty"
	checkIsEmpty             = "isEmpty"
	checkValidArrayKey       = "validArrayKey"
	checkClassExists         = "classExists"
	checkInterfaceExists     = "interfaceExists"
	checkIsInstanceOf        = "isInstanceOf"
	checkNotInstanceOf       = "notInstanceOf"
	checkIsInstanceOfAny     = "isInstanceOfAny"
	checkIsAOf               = "isAOf"
	checkSubclassOf          = "subclassOf"
	checkImplementsInterface = "implementsInterface"
	checkSame                = "same"
	checkNotSame             = "notSame"
	checkInArray             = "inArray"
	checkOneOf               = "oneOf"
	checkLength              = "length"
	checkMinLength           = "minLength"
	checkLengthBetween       = "lengthBetween"
	checkCount               = "count"
	checkMinCount            = "minCount"
	checkCountBetween        = "countBetween"
)

func (r *resolver) webmozart() library {
	return library{
		class:    classWebmozart,
		variants: []variant{plain(), nullOr(prefixNullOr), all(prefixAll), allNullOr(prefixAllNullOr)},
		checks: []check{
			is(checkString, token.TextString), is(checkStringNotEmpty, phpdoc.KeywordNonEmptyString),
			is(checkInteger, token.TextInt), is(checkPositiveInteger, phpdoc.KeywordPositiveInt),
			is(checkNatural, phpdoc.KeywordNonNegativeInt), is(checkFloat, token.TextFloat),
			is(checkNumeric, phpdoc.KeywordNumeric), is(checkIntegerish, phpdoc.KeywordNumeric),
			is(checkBoolean, token.TextBool), is(checkScalar, phpdoc.KeywordScalar), is(checkObject, token.TextObject),
			is(checkResource, phpdoc.KeywordResource), is(checkIsCallable, token.TextCallable), is(checkIsArray, token.TextArray),
			is(checkIsIterable, token.TextIterable), is(checkIsTraversable, token.TextIterable),
			is(checkIsList, phpdoc.KeywordList), is(checkIsNonEmptyList, phpdoc.KeywordNonEmptyList),
			given(checkIsMap, stringMap(types.MaybeEmpty)), given(checkIsNonEmptyMap, stringMap(types.NonEmptySize)),
			given(checkIsCountable, orArray(builtins.ClassCountable)), given(checkIsArrayAccessible, orArray(builtins.ClassArrayAccess)),
			is(checkTrue, token.TextTrue), is(checkFalse, token.TextFalse), is(checkNull, token.TextNull),
			isNot(checkNotFalse, token.TextFalse), isNot(checkNotNull, token.TextNull),
			is(checkNotEmpty, phpdoc.KeywordNonEmptyMixed), is(checkIsEmpty, phpdoc.KeywordEmpty),
			is(checkValidArrayKey, phpdoc.KeywordArrayKey), is(checkClassExists, phpdoc.KeywordClassString),
			is(checkInterfaceExists, phpdoc.KeywordInterfaceString),
			against(checkIsInstanceOf, false, r.instanceOf), against(checkNotInstanceOf, true, r.instanceOf),
			against(checkIsInstanceOfAny, false, r.instanceOfAny), against(checkIsAOf, false, r.classOrInstance),
			against(checkSubclassOf, false, r.classOrInstance), against(checkImplementsInterface, false, r.classOrInstance),
			against(checkSame, false, same), against(checkNotSame, true, singleton),
			against(checkInArray, false, oneOf), against(checkOneOf, false, oneOf),
			against(checkLength, false, atLeastOne(phpdoc.KeywordNonEmptyString)),
			against(checkMinLength, false, atLeastOne(phpdoc.KeywordNonEmptyString)),
			against(checkLengthBetween, false, atLeastOne(phpdoc.KeywordNonEmptyString)),
			against(checkCount, false, atLeastOne(phpdoc.KeywordNonEmptyMixed)),
			against(checkMinCount, false, atLeastOne(phpdoc.KeywordNonEmptyMixed)),
			against(checkCountBetween, false, atLeastOne(phpdoc.KeywordNonEmptyMixed)),
		},
	}
}
