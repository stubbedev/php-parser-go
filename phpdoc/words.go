package phpdoc

import "github.com/stubbedev/php-parser-go/token"

const (
	utf8Start = 0x80

	textCommentStart          = "/**"
	nameTemplateCovariant     = "template-covariant"
	nameTemplateContravariant = "template-contravariant"

	TextUnion         = string(rune(token.CharVerticalBar))
	TextIntersection  = string(rune(token.CharAmpersand))
	TextListSeparator = string(rune(token.CharComma)) + string(rune(token.CharSpace))
	TextTypeSeparator = string(rune(token.CharColon)) + string(rune(token.CharSpace))
	textArraySuffix   = string(rune(token.CharLeftBracket)) + string(rune(token.CharRightBracket))
	TextIs            = string(rune(token.CharSpace)) + wordIs + string(rune(token.CharSpace))
	TextNot           = wordNot + string(rune(token.CharSpace))
	TextThen          = string(rune(token.CharSpace)) + string(rune(token.CharQuestion)) + string(rune(token.CharSpace))
	TextElse          = string(rune(token.CharSpace)) + string(rune(token.CharColon)) + string(rune(token.CharSpace))

	wordIs            = "is"
	wordNot           = "not"
	wordOf            = "of"
	wordAs            = "as"
	wordFrom          = "from"
	wordCovariant     = "covariant"
	wordContravariant = "contravariant"
)

const (
	KeywordInteger                 = "integer"
	KeywordDouble                  = "double"
	KeywordBoolean                 = "boolean"
	KeywordNeverReturn             = "never-return"
	KeywordNeverReturns            = "never-returns"
	KeywordNoReturn                = "no-return"
	KeywordNoreturn                = "noreturn"
	KeywordNonEmptyMixed           = "non-empty-mixed"
	KeywordPureCallable            = "pure-callable"
	KeywordResource                = "resource"
	KeywordClosedResource          = "closed-resource"
	KeywordOpenResource            = "open-resource"
	KeywordScalar                  = "scalar"
	KeywordNumeric                 = "numeric"
	KeywordNumber                  = "number"
	KeywordArrayKey                = "array-key"
	KeywordList                    = "list"
	KeywordNonEmptyList            = "non-empty-list"
	KeywordNonEmptyArray           = "non-empty-array"
	KeywordAssociativeArray        = "associative-array"
	KeywordClassString             = "class-string"
	KeywordInterfaceString         = "interface-string"
	KeywordTraitString             = "trait-string"
	KeywordEnumString              = "enum-string"
	KeywordCallableString          = "callable-string"
	KeywordNumericString           = "numeric-string"
	KeywordNonEmptyString          = "non-empty-string"
	KeywordNonFalsyString          = "non-falsy-string"
	KeywordTruthyString            = "truthy-string"
	KeywordLiteralString           = "literal-string"
	KeywordNonEmptyLiteralString   = "non-empty-literal-string"
	KeywordLowercaseString         = "lowercase-string"
	KeywordNonEmptyLowercaseString = "non-empty-lowercase-string"
	KeywordUppercaseString         = "uppercase-string"
	KeywordNonEmptyUppercaseString = "non-empty-uppercase-string"
	KeywordPositiveInt             = "positive-int"
	KeywordNegativeInt             = "negative-int"
	KeywordNonPositiveInt          = "non-positive-int"
	KeywordNonNegativeInt          = "non-negative-int"
	KeywordNonZeroInt              = "non-zero-int"
	KeywordLiteralInt              = "literal-int"
	KeywordIntMask                 = "int-mask"
	KeywordIntMaskOf               = "int-mask-of"
	KeywordKeyOf                   = "key-of"
	KeywordValueOf                 = "value-of"
	KeywordPropertiesOf            = "properties-of"
	KeywordTemplateType            = "template-type"
	KeywordNew                     = "new"
	KeywordEmpty                   = "empty"
	KeywordMax                     = "max"
	KeywordMin                     = "min"
	KeywordCallableObject          = "callable-object"
	KeywordCallableArray           = "callable-array"
	KeywordEmptyScalar             = "empty-scalar"
	KeywordNonEmptyScalar          = "non-empty-scalar"
	KeywordStringAndStringable     = "__stringandstringable"
	KeywordClosure                 = "closure"
	KeywordQualifiedClosure        = string(rune(token.CharBackslash)) + KeywordClosure
	KeywordPureClosure             = "pure-closure"
)

var keywords = set(
	token.TextInt, token.TextFloat, token.TextString, token.TextBool, token.TextTrue, token.TextFalse, token.TextNull, token.TextVoid, token.TextNever, token.TextMixed, token.TextObject, token.TextArray, token.TextIterable, token.TextCallable, token.TextStatic, token.TextSelf, token.TextParent,
	KeywordInteger, KeywordDouble, KeywordBoolean, KeywordNeverReturn, KeywordNeverReturns, KeywordNoReturn, KeywordNoreturn, KeywordNonEmptyMixed, KeywordPureCallable, KeywordResource, KeywordClosedResource, KeywordOpenResource, KeywordScalar, KeywordNumeric, KeywordNumber, KeywordArrayKey, KeywordList, KeywordNonEmptyList, KeywordNonEmptyArray, KeywordAssociativeArray, KeywordClassString, KeywordInterfaceString, KeywordTraitString, KeywordEnumString, KeywordCallableString, KeywordNumericString, KeywordNonEmptyString, KeywordNonFalsyString, KeywordTruthyString, KeywordLiteralString, KeywordNonEmptyLiteralString, KeywordLowercaseString, KeywordNonEmptyLowercaseString, KeywordUppercaseString, KeywordNonEmptyUppercaseString, KeywordPositiveInt, KeywordNegativeInt, KeywordNonPositiveInt, KeywordNonNegativeInt, KeywordNonZeroInt, KeywordLiteralInt, KeywordIntMask, KeywordIntMaskOf, KeywordKeyOf, KeywordValueOf, KeywordPropertiesOf, KeywordTemplateType, KeywordNew, KeywordEmpty, KeywordMax, KeywordMin, KeywordCallableObject, KeywordCallableArray, KeywordEmptyScalar, KeywordNonEmptyScalar, KeywordStringAndStringable,
)

var shapeKeywords = set(token.TextArray, KeywordList, token.TextObject, KeywordNonEmptyArray, KeywordNonEmptyList)

var callableKeywords = set(token.TextCallable, KeywordPureCallable, KeywordClosure, KeywordQualifiedClosure, KeywordPureClosure)

func set(words ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(words))
	for _, w := range words {
		m[w] = struct{}{}
	}
	return m
}

func isWordIn(words map[string]struct{}, text string, buf *[]byte) bool {
	b := (*buf)[:0]
	for i := range len(text) {
		b = append(b, token.LowerASCII(text[i]))
	}
	*buf = b
	_, ok := words[string(b)]
	return ok
}
