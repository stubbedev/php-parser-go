package phpdoc

import "github.com/stubbedev/php-parser-go/token"

const (
	utf8Start = 0x80

	textDoubleColon           = "::"
	textCommentStart          = "/**"
	nameTemplateCovariant     = "template-covariant"
	nameTemplateContravariant = "template-contravariant"

	textUnion         = string(rune(token.CharVerticalBar))
	textIntersection  = string(rune(token.CharAmpersand))
	textListSeparator = string(rune(token.CharComma)) + string(rune(token.CharSpace))
	textTypeSeparator = string(rune(token.CharColon)) + string(rune(token.CharSpace))
	textArraySuffix   = string(rune(token.CharLeftBracket)) + string(rune(token.CharRightBracket))
	textIs            = string(rune(token.CharSpace)) + wordIs + string(rune(token.CharSpace))
	textNot           = wordNot + string(rune(token.CharSpace))
	textThen          = string(rune(token.CharSpace)) + string(rune(token.CharQuestion)) + string(rune(token.CharSpace))
	textElse          = string(rune(token.CharSpace)) + string(rune(token.CharColon)) + string(rune(token.CharSpace))

	wordIs            = "is"
	wordNot           = "not"
	wordOf            = "of"
	wordAs            = "as"
	wordFrom          = "from"
	wordStatic        = "static"
	wordCovariant     = "covariant"
	wordContravariant = "contravariant"
)

var keywords = set(
	"int", "integer", "float", "double", "string", "bool", "boolean", "true", "false", "null", "void",
	"never", "never-return", "never-returns", "no-return", "noreturn", "mixed", "non-empty-mixed",
	"object", "array", "iterable", "callable", "pure-callable", "resource", "closed-resource",
	"open-resource", "scalar", "numeric", "number", "array-key", "list", "non-empty-list",
	"non-empty-array", "associative-array", "class-string", "interface-string", "trait-string",
	"enum-string", "callable-string", "numeric-string", "non-empty-string", "non-falsy-string",
	"truthy-string", "literal-string", "non-empty-literal-string", "lowercase-string",
	"non-empty-lowercase-string", "uppercase-string", "non-empty-uppercase-string",
	"positive-int", "negative-int", "non-positive-int", "non-negative-int", "non-zero-int",
	"literal-int", "int-mask", "int-mask-of", "key-of", "value-of", "properties-of",
	"template-type", "new", "static", "self", "parent", "empty", "max", "min", "callable-object",
	"callable-array", "empty-scalar", "non-empty-scalar", "__stringandstringable",
)

var shapeKeywords = set("array", "list", "object", "non-empty-array", "non-empty-list")

var callableKeywords = set("callable", "pure-callable", "closure", `\closure`, "pure-closure")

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
