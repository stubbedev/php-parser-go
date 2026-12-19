package types

import (
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	decimalDigits = "0123456789"
	unbounded     = 1<<31 - 1
	templateArgs  = 3
)

func (a *Arena) ArrayKeyLit(key string) Type {
	if v, ok := canonicalInt(key); ok {
		return a.IntLit(v)
	}
	return a.StringLit(key)
}

func canonicalInt(key string) (int64, bool) {
	digits := strings.TrimPrefix(key, string(rune(token.CharMinus)))
	if len(digits) == 0 || strings.TrimLeft(digits, decimalDigits) != token.TextNone {
		return 0, false
	}
	if digits[0] == token.CharDigitZero && (len(digits) > 1 || len(digits) != len(key)) {
		return 0, false
	}
	v, err := strconv.ParseInt(key, decimal, intBits)
	return v, err == nil
}

func (a *Arena) Keyword(lower string) (Type, bool) {
	build, ok := keywordTypes[lower]
	if !ok {
		return Type{}, false
	}
	return build(a), true
}

func (a *Arena) CastKey(t Type) Type {
	switch t.Kind() {
	case KindIntLit:
		return t
	case KindStringLit:
		return a.ArrayKeyLit(t.Literal())
	case KindTrue:
		return a.IntLit(1)
	case KindFalse:
		return a.IntLit(0)
	case KindNull:
		return a.StringLit(token.TextNone)
	case KindInt, KindString, KindClassString, KindClassStringLit:
		return a.Import(t)
	case KindBool:
		return a.IntRange(Range{Min: 0, Max: 1, HasMin: true, HasMax: true})
	case KindArrayKey:
		return a.ArrayKey()
	}
	return Type{}
}

func (a *Arena) anyArray(s Size) Type { return a.Array(a.ArrayKey(), a.Mixed(MixedAny), s) }

func (a *Arena) anyCallable() Type { return a.Callable(CallableSpec{}) }

func stringOf(f StringFlags) func(*Arena) Type { return func(a *Arena) Type { return a.String(f) } }

func rangeOf(r Range) func(*Arena) Type { return func(a *Arena) Type { return a.IntRange(r) } }

func classString(f ClassFilter) func(*Arena) Type {
	return func(a *Arena) Type { return a.ClassString(f, Type{}) }
}

func mixedOf(k MixedKind) func(*Arena) Type { return func(a *Arena) Type { return a.Mixed(k) } }

func resourceOf(s ResourceState) func(*Arena) Type {
	return func(a *Arena) Type { return a.Resource(s) }
}

var (
	positive    = Range{Min: 1, HasMin: true}
	negative    = Range{Max: -1, HasMax: true}
	nonPositive = Range{Max: 0, HasMax: true}
	nonNegative = Range{Min: 0, HasMin: true}
)

var keywordTypes = map[string]func(*Arena) Type{
	token.TextInt:                         (*Arena).Int,
	phpdoc.KeywordInteger:                 (*Arena).Int,
	phpdoc.KeywordLiteralInt:              (*Arena).Int,
	phpdoc.KeywordPositiveInt:             rangeOf(positive),
	phpdoc.KeywordNegativeInt:             rangeOf(negative),
	phpdoc.KeywordNonPositiveInt:          rangeOf(nonPositive),
	phpdoc.KeywordNonNegativeInt:          rangeOf(nonNegative),
	phpdoc.KeywordNonZeroInt:              func(a *Arena) Type { return a.Union(a.IntRange(negative), a.IntRange(positive)) },
	token.TextFloat:                       (*Arena).Float,
	phpdoc.KeywordDouble:                  (*Arena).Float,
	token.TextString:                      stringOf(0),
	phpdoc.KeywordNonEmptyString:          stringOf(NonEmpty),
	phpdoc.KeywordNonFalsyString:          stringOf(NonFalsy),
	phpdoc.KeywordTruthyString:            stringOf(NonFalsy),
	phpdoc.KeywordNumericString:           stringOf(Numeric),
	phpdoc.KeywordLiteralString:           stringOf(Literal),
	phpdoc.KeywordNonEmptyLiteralString:   stringOf(NonEmpty | Literal),
	phpdoc.KeywordLowercaseString:         stringOf(Lowercase),
	phpdoc.KeywordNonEmptyLowercaseString: stringOf(NonEmpty | Lowercase),
	phpdoc.KeywordUppercaseString:         stringOf(Uppercase),
	phpdoc.KeywordNonEmptyUppercaseString: stringOf(NonEmpty | Uppercase),
	phpdoc.KeywordCallableString:          stringOf(CallableString),
	token.TextBool:                        (*Arena).Bool,
	phpdoc.KeywordBoolean:                 (*Arena).Bool,
	token.TextTrue:                        (*Arena).True,
	token.TextFalse:                       (*Arena).False,
	token.TextNull:                        (*Arena).Null,
	token.TextVoid:                        (*Arena).Void,
	token.TextNever:                       (*Arena).Never,
	phpdoc.KeywordNeverReturn:             (*Arena).Never,
	phpdoc.KeywordNeverReturns:            (*Arena).Never,
	phpdoc.KeywordNoReturn:                (*Arena).Never,
	phpdoc.KeywordNoreturn:                (*Arena).Never,
	token.TextMixed:                       mixedOf(MixedAny),
	phpdoc.KeywordNonEmptyMixed:           mixedOf(MixedTruthy),
	phpdoc.KeywordEmpty:                   mixedOf(MixedFalsy),
	token.TextObject:                      (*Arena).Object,
	token.TextArray:                       func(a *Arena) Type { return a.anyArray(MaybeEmpty) },
	phpdoc.KeywordAssociativeArray:        func(a *Arena) Type { return a.anyArray(MaybeEmpty) },
	phpdoc.KeywordNonEmptyArray:           func(a *Arena) Type { return a.anyArray(NonEmptySize) },
	phpdoc.KeywordList:                    func(a *Arena) Type { return a.List(a.Mixed(MixedAny), MaybeEmpty) },
	phpdoc.KeywordNonEmptyList:            func(a *Arena) Type { return a.List(a.Mixed(MixedAny), NonEmptySize) },
	token.TextIterable:                    func(a *Arena) Type { return a.Iterable(a.Mixed(MixedAny), a.Mixed(MixedAny)) },
	token.TextCallable:                    (*Arena).anyCallable,
	phpdoc.KeywordPureCallable:            func(a *Arena) Type { return a.Callable(CallableSpec{Pure: true}) },
	phpdoc.KeywordResource:                resourceOf(AnyResource),
	phpdoc.KeywordOpenResource:            resourceOf(OpenResource),
	phpdoc.KeywordClosedResource:          resourceOf(ClosedResource),
	phpdoc.KeywordScalar:                  (*Arena).Scalar,
	phpdoc.KeywordNonEmptyScalar:          (*Arena).NonEmptyScalar,
	phpdoc.KeywordNumeric:                 (*Arena).Numeric,
	phpdoc.KeywordNumber:                  func(a *Arena) Type { return a.Union(a.Int(), a.Float()) },
	phpdoc.KeywordArrayKey:                (*Arena).ArrayKey,
	phpdoc.KeywordClassString:             classString(AnyClass),
	phpdoc.KeywordInterfaceString:         classString(InterfaceOnly),
	phpdoc.KeywordTraitString:             classString(TraitOnly),
	phpdoc.KeywordEnumString:              classString(EnumOnly),
	phpdoc.KeywordCallableObject:          func(a *Arena) Type { return a.Intersection(a.Object(), a.anyCallable()) },
	phpdoc.KeywordCallableArray:           func(a *Arena) Type { return a.Intersection(a.anyArray(NonEmptySize), a.anyCallable()) },
	phpdoc.KeywordEmptyScalar: func(a *Arena) Type {
		return a.Union(a.False(), a.IntLit(0), a.FloatLit(0), a.StringLit(token.TextNone), a.StringLit(falsyDigit))
	},
	phpdoc.KeywordStringAndStringable: func(a *Arena) Type { return a.Union(a.String(0), a.Named(ClassStringable, Exact)) },
	phpdoc.KeywordStringNotStringable: func(a *Arena) Type { return a.String(0) },
}

func arrayOf(s Size) func(*Arena, []Type) Type {
	return func(a *Arena, args []Type) Type {
		if len(args) == 1 {
			return a.Array(a.ArrayKey(), args[0], s)
		}
		return a.Array(args[0], args[1], s)
	}
}

func listOf(s Size) func(*Arena, []Type) Type {
	return func(a *Arena, args []Type) Type { return a.List(args[0], s) }
}

func classStringOf(f ClassFilter) func(*Arena, []Type) Type {
	return func(a *Arena, args []Type) Type { return a.ClassString(f, args[0]) }
}

func operator(op Operator) func(*Arena, []Type) Type {
	return func(a *Arena, args []Type) Type { return a.Operator(op, args...) }
}

var generics = map[string]generic{
	token.TextArray:                {1, maxArguments, arrayOf(MaybeEmpty)},
	phpdoc.KeywordAssociativeArray: {1, maxArguments, arrayOf(MaybeEmpty)},
	phpdoc.KeywordNonEmptyArray:    {1, maxArguments, arrayOf(NonEmptySize)},
	phpdoc.KeywordList:             {1, 1, listOf(MaybeEmpty)},
	phpdoc.KeywordNonEmptyList:     {1, 1, listOf(NonEmptySize)},
	token.TextIterable: {1, maxArguments, func(a *Arena, args []Type) Type {
		if len(args) == 1 {
			return a.Iterable(a.Mixed(MixedAny), args[0])
		}
		return a.Iterable(args[0], args[1])
	}},
	phpdoc.KeywordClassString:     {1, 1, classStringOf(AnyClass)},
	phpdoc.KeywordInterfaceString: {1, 1, classStringOf(InterfaceOnly)},
	phpdoc.KeywordTraitString:     {1, 1, classStringOf(TraitOnly)},
	phpdoc.KeywordEnumString:      {1, 1, classStringOf(EnumOnly)},
	phpdoc.KeywordKeyOf:           {1, 1, operator(KeyOf)},
	phpdoc.KeywordValueOf:         {1, 1, operator(ValueOf)},
	phpdoc.KeywordIntMask:         {1, unbounded, operator(IntMask)},
	phpdoc.KeywordIntMaskOf:       {1, 1, operator(IntMaskOf)},
	phpdoc.KeywordPropertiesOf:    {1, 1, operator(PropertiesOf)},
	phpdoc.KeywordNew:             {1, 1, operator(New)},
	phpdoc.KeywordTemplateType:    {templateArgs, templateArgs, operator(TemplateType)},
}
