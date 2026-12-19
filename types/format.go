package types

import (
	"math"
	"strconv"

	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	ClassClosure     = "Closure"
	ClassTraversable = "Traversable"
	ClassStringable  = "Stringable"

	wordNonNull   = "nonnull"
	wordThis      = string(rune(token.CharDollar)) + "this"
	floatPoint    = string(rune(token.CharDot)) + string(rune(token.CharDigitZero))
	decimal       = 10
	floatFormat   = 'f'
	shortestFloat = -1
	float64Bits   = 64
	keywordBuffer = 64
)

var (
	resourceWords = [...]string{AnyResource: phpdoc.KeywordResource, OpenResource: phpdoc.KeywordOpenResource, ClosedResource: phpdoc.KeywordClosedResource}
	filterWords   = [numClassFilters]string{
		AnyClass: phpdoc.KeywordClassString, ClassOnly: phpdoc.KeywordClassString, InterfaceOnly: phpdoc.KeywordInterfaceString,
		TraitOnly: phpdoc.KeywordTraitString, EnumOnly: phpdoc.KeywordEnumString,
	}
	mixedWords = [...]string{
		MixedAny: token.TextMixed, MixedNonNull: wordNonNull, MixedTruthy: phpdoc.KeywordNonEmptyMixed, MixedFalsy: phpdoc.KeywordEmpty,
	}
	operatorWords = [numOperators]string{
		KeyOf: phpdoc.KeywordKeyOf, ValueOf: phpdoc.KeywordValueOf, IntMask: phpdoc.KeywordIntMask, IntMaskOf: phpdoc.KeywordIntMaskOf,
		PropertiesOf: phpdoc.KeywordPropertiesOf, New: phpdoc.KeywordNew, TemplateType: phpdoc.KeywordTemplateType,
	}
	simpleWords = [numKinds]string{
		KindNever: token.TextNever, KindVoid: token.TextVoid, KindNull: token.TextNull, KindBool: token.TextBool,
		KindTrue: token.TextTrue, KindFalse: token.TextFalse, KindFloat: token.TextFloat, KindNumeric: phpdoc.KeywordNumeric,
		KindArrayKey: phpdoc.KeywordArrayKey, KindObject: token.TextObject,
	}
	stringWords = map[StringFlags]string{
		0: token.TextString, NonEmpty: phpdoc.KeywordNonEmptyString, NonEmpty | NonFalsy: phpdoc.KeywordNonFalsyString,
		NonEmpty | Numeric: phpdoc.KeywordNumericString, Lowercase: phpdoc.KeywordLowercaseString,
		NonEmpty | Lowercase: phpdoc.KeywordNonEmptyLowercaseString, Uppercase: phpdoc.KeywordUppercaseString,
		NonEmpty | Uppercase: phpdoc.KeywordNonEmptyUppercaseString, Literal: phpdoc.KeywordLiteralString,
		NonEmpty | Literal: phpdoc.KeywordNonEmptyLiteralString, NonEmpty | CallableString: phpdoc.KeywordCallableString,
	}
	stringFlagOrder = [...]StringFlags{NonFalsy, Numeric, Lowercase, Uppercase, Literal, CallableString}
	grouped         = kinds(KindUnion, KindIntersection)
)

func (t Type) String() string { return string(t.AppendTo(nil)) }

func (t Type) AppendTo(b []byte) []byte {
	if t.IsNil() {
		return b
	}
	k := t.Kind()
	if w := simpleWords[k]; w != token.TextNone {
		return append(b, w...)
	}
	switch k {
	case KindMixed:
		return append(b, mixedWords[t.Mixed()]...)
	case KindScalar:
		if t.Truthy() {
			return append(b, phpdoc.KeywordNonEmptyScalar...)
		}
		return append(b, phpdoc.KeywordScalar...)
	case KindInt:
		return t.appendRange(b)
	case KindIntLit:
		return strconv.AppendInt(b, t.IntValue(), decimal)
	case KindFloatLit:
		return appendFloat(b, t.FloatValue())
	case KindString:
		return appendStringFlags(b, t.StringFlags())
	case KindStringLit:
		return appendQuoted(b, t.Literal())
	case KindClassString:
		b = append(b, filterWords[t.Filter()]...)
		if of := t.Of(); !of.IsNil() {
			b = appendAngled(b, of)
		}
		return b
	case KindClassStringLit:
		return append(append(append(b, t.Class()...), token.TextDoubleColon...), token.TextClass...)
	case KindResource:
		return append(b, resourceWords[t.Resource()]...)
	case KindObjectShape:
		return t.appendShape(append(b, token.TextObject...))
	case KindNamed:
		return t.appendNamed(b)
	case KindEnumCase, KindClassConst:
		if class := t.Class(); class != token.TextNone {
			b = append(append(b, class...), token.TextDoubleColon...)
		}
		return append(b, t.Name()...)
	case KindAlias, KindTemplate:
		return append(b, t.Name()...)
	case KindParamRef:
		return append(append(b, token.CharDollar), t.Name()...)
	case KindIntersection:
		return t.appendJoined(b, phpdoc.TextIntersection)
	case KindUnion:
		return t.appendJoined(b, phpdoc.TextUnion)
	case KindArray:
		return t.appendArray(b)
	case KindList:
		return t.appendList(b)
	case KindIterable:
		b = append(b, token.TextIterable...)
		if !isMixed(t.Key()) || !isMixed(t.Value()) {
			b = append(t.appendKeyValue(append(b, token.CharLessThan)), token.CharGreaterThan)
		}
		return b
	case KindShape:
		word := token.TextArray
		if t.has(flagListShape) {
			word = phpdoc.KeywordList
		}
		return t.appendShape(append(b, word...))
	case KindShapeItem:
		return t.appendItem(b)
	case KindCallable:
		return t.appendCallable(b)
	case KindParam:
		return t.appendParam(b)
	case KindConditional:
		return t.appendConditional(b)
	case KindOperator:
		return t.appendOperator(b)
	}
	return b
}

func isMixed(t Type) bool { return t.Kind() == KindMixed && t.Mixed() == MixedAny }

func appendAngled(b []byte, t Type) []byte {
	return append(t.AppendTo(append(b, token.CharLessThan)), token.CharGreaterThan)
}

func (t Type) appendRange(b []byte) []byte {
	r := t.Range()
	b = append(b, token.TextInt...)
	if !r.HasMin && !r.HasMax {
		return b
	}
	b = append(b, token.CharLessThan)
	if r.HasMin {
		b = strconv.AppendInt(b, r.Min, decimal)
	} else {
		b = append(b, phpdoc.KeywordMin...)
	}
	b = append(b, phpdoc.TextListSeparator...)
	if r.HasMax {
		b = strconv.AppendInt(b, r.Max, decimal)
	} else {
		b = append(b, phpdoc.KeywordMax...)
	}
	return append(b, token.CharGreaterThan)
}

func appendFloat(b []byte, v float64) []byte {
	b = strconv.AppendFloat(b, v, floatFormat, shortestFloat, float64Bits)
	if v == math.Trunc(v) && !math.IsInf(v, 0) {
		b = append(b, floatPoint...)
	}
	return b
}

func appendStringFlags(b []byte, f StringFlags) []byte {
	if w, ok := stringWords[f]; ok {
		return append(b, w...)
	}
	rest, first := f, true
	for _, part := range stringFlagOrder {
		if rest&part == 0 {
			continue
		}
		if !first {
			b = append(b, phpdoc.TextIntersection...)
		}
		b = append(b, stringWords[normalFlags(part)]...)
		rest &^= normalFlags(part)
		first = false
	}
	if rest&NonEmpty != 0 {
		b = append(append(b, phpdoc.TextIntersection...), phpdoc.KeywordNonEmptyString...)
	}
	return b
}

func appendQuoted(b []byte, s string) []byte {
	b = append(b, token.CharSingleQuote)
	for i := range len(s) {
		if s[i] == token.CharSingleQuote || s[i] == token.CharBackslash {
			b = append(b, token.CharBackslash)
		}
		b = append(b, s[i])
	}
	return append(b, token.CharSingleQuote)
}

func (t Type) appendNamed(b []byte) []byte {
	late := t.Late()
	switch late {
	case Static:
		b = append(append(b, token.TextStatic...), token.CharLeftParen)
	case This:
		b = append(append(b, wordThis...), token.CharLeftParen)
	}
	if class := t.Class(); keywordName(class) {
		b = append(append(b, token.CharBackslash), class...)
	} else {
		b = append(b, class...)
	}
	if t.Len() > 0 {
		b = append(t.appendElems(append(b, token.CharLessThan)), token.CharGreaterThan)
	}
	if late != Exact {
		b = append(b, token.CharRightParen)
	}
	return b
}

func keywordName(class string) bool {
	if len(class) > keywordBuffer {
		return false
	}
	var buf [keywordBuffer]byte
	_, ok := keywordTypes[string(token.AppendLowerASCII(buf[:0], class))]
	return ok
}

func (t Type) appendElems(b []byte) []byte {
	for i, id := range t.ids() {
		if i > 0 {
			b = append(b, phpdoc.TextListSeparator...)
		}
		b = Type{t.a, id}.AppendTo(b)
	}
	return b
}

func appendOperand(b []byte, t Type) []byte {
	if t.is(grouped) {
		return append(t.AppendTo(append(b, token.CharLeftParen)), token.CharRightParen)
	}
	return t.AppendTo(b)
}

func (t Type) appendJoined(b []byte, sep string) []byte {
	for i, id := range t.ids() {
		if i > 0 {
			b = append(b, sep...)
		}
		b = appendOperand(b, Type{t.a, id})
	}
	return b
}

func (t Type) appendKeyValue(b []byte) []byte {
	b = append(t.Key().AppendTo(b), phpdoc.TextListSeparator...)
	return t.Value().AppendTo(b)
}

func (t Type) appendArray(b []byte) []byte {
	word := token.TextArray
	if t.NonEmpty() {
		word = phpdoc.KeywordNonEmptyArray
	}
	b = append(b, word...)
	key, value := t.Key(), t.Value()
	switch {
	case key.Kind() == KindArrayKey && isMixed(value):
		return b
	case key.Kind() == KindArrayKey:
		return appendAngled(b, value)
	}
	return append(t.appendKeyValue(append(b, token.CharLessThan)), token.CharGreaterThan)
}

func (t Type) appendList(b []byte) []byte {
	word := phpdoc.KeywordList
	if t.NonEmpty() {
		word = phpdoc.KeywordNonEmptyList
	}
	b = append(b, word...)
	if v := t.Value(); !isMixed(v) {
		b = appendAngled(b, v)
	}
	return b
}

func (t Type) appendShape(b []byte) []byte {
	b = t.appendElems(append(b, token.CharLeftBrace))
	if !t.Unsealed() {
		return append(b, token.CharRightBrace)
	}
	if t.Len() > 0 {
		b = append(b, phpdoc.TextListSeparator...)
	}
	b = append(b, token.TextEllipsis...)
	if value := t.Value(); !value.IsNil() {
		b = append(b, token.CharLessThan)
		if key := t.Key(); !key.IsNil() && !t.IsList() {
			b = append(key.AppendTo(b), phpdoc.TextListSeparator...)
		}
		b = append(value.AppendTo(b), token.CharGreaterThan)
	}
	return append(b, token.CharRightBrace)
}

func (t Type) appendItem(b []byte) []byte {
	key := t.Key()
	if key.Kind() == KindStringLit && lexer.IsLabel(key.Literal()) {
		b = append(b, key.Literal()...)
	} else {
		b = key.AppendTo(b)
	}
	if t.Optional() {
		b = append(b, token.CharQuestion)
	}
	return t.Value().AppendTo(append(b, phpdoc.TextTypeSeparator...))
}

func (t Type) appendCallable(b []byte) []byte {
	word := token.TextCallable
	switch {
	case t.Form() == Closure && t.Pure():
		word = phpdoc.KeywordPureClosure
	case t.Form() == Closure:
		word = ClassClosure
	case t.Pure():
		word = phpdoc.KeywordPureCallable
	}
	b = append(b, word...)
	if !t.HasSignature() {
		return b
	}
	b = append(t.appendElems(append(b, token.CharLeftParen)), token.CharRightParen)
	if r := t.Return(); !r.IsNil() {
		b = appendOperand(append(b, phpdoc.TextTypeSeparator...), r)
	}
	return b
}

func (t Type) appendParam(b []byte) []byte {
	b = t.ParamType().AppendTo(b)
	name := t.Name()
	if t.ByRef() || t.Variadic() || name != token.TextNone {
		b = append(b, token.CharSpace)
	}
	if t.ByRef() {
		b = append(b, token.CharAmpersand)
	}
	if t.Variadic() {
		b = append(b, token.TextEllipsis...)
	}
	if name != token.TextNone {
		b = append(append(b, token.CharDollar), name...)
	}
	if t.Optional() {
		b = append(b, token.CharEquals)
	}
	return b
}

func (t Type) appendConditional(b []byte) []byte {
	b = t.Subject().AppendTo(append(b, token.CharLeftParen))
	b = append(b, phpdoc.TextIs...)
	if t.Negated() {
		b = append(b, phpdoc.TextNot...)
	}
	b = t.Target().AppendTo(b)
	b = t.Then().AppendTo(append(b, phpdoc.TextThen...))
	b = t.Else().AppendTo(append(b, phpdoc.TextElse...))
	return append(b, token.CharRightParen)
}

func (t Type) appendOperator(b []byte) []byte {
	if t.Operator() == OffsetOf {
		b = t.At(0).AppendTo(b)
		return append(t.At(1).AppendTo(append(b, token.CharLeftBracket)), token.CharRightBracket)
	}
	b = append(b, operatorWords[t.Operator()]...)
	return append(t.appendElems(append(b, token.CharLessThan)), token.CharGreaterThan)
}
