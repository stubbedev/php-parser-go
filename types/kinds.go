package types

import "github.com/stubbedev/php-parser-go/token"

const falsyDigit = string(rune(token.CharDigitZero))

type Kind uint8

const (
	KindNone Kind = iota
	KindMixed
	KindNever
	KindVoid
	KindBool
	KindTrue
	KindFalse
	KindInt
	KindIntLit
	KindFloat
	KindFloatLit
	KindString
	KindStringLit
	KindClassString
	KindClassStringLit
	KindScalar
	KindNumeric
	KindArrayKey
	KindResource
	KindObject
	KindObjectShape
	KindNamed
	KindEnumCase
	KindIntersection
	KindArray
	KindList
	KindShape
	KindShapeItem
	KindIterable
	KindCallable
	KindParam
	KindTemplate
	KindParamRef
	KindConditional
	KindOperator
	KindClassConst
	KindAlias
	KindNull
	KindUnion
	numKinds
)

type kindSet uint64

func kinds(ks ...Kind) kindSet {
	var s kindSet
	for _, k := range ks {
		s |= 1 << k
	}
	return s
}

func (s kindSet) has(k Kind) bool { return s&(1<<k) != 0 }

var (
	textKinds     = kinds(KindStringLit, KindClassStringLit, KindParamRef, KindNamed, KindEnumCase, KindClassConst, KindAlias, KindTemplate)
	secondKinds   = kinds(KindEnumCase, KindClassConst, KindAlias, KindTemplate)
	listKinds     = kinds(KindUnion, KindIntersection, KindNamed, KindShape, KindObjectShape, KindCallable, KindConditional, KindOperator)
	keyedKinds    = kinds(KindArray, KindIterable, KindShape, KindShapeItem)
	valuedKinds   = kinds(KindArray, KindList, KindIterable, KindShape, KindShapeItem)
	objectKinds   = kinds(KindObject, KindObjectShape, KindNamed, KindEnumCase)
	arrayKinds    = kinds(KindArray, KindList, KindShape)
	intKinds      = kinds(KindInt, KindIntLit)
	floatKinds    = kinds(KindFloat, KindFloatLit)
	stringKinds   = kinds(KindString, KindStringLit, KindClassString, KindClassStringLit)
	boolKinds     = kinds(KindBool, KindTrue, KindFalse)
	scalarKinds   = intKinds | floatKinds | stringKinds | boolKinds | kinds(KindScalar, KindNumeric, KindArrayKey)
	numericKinds  = intKinds | floatKinds | kinds(KindNumeric)
	arrayKeyKinds = intKinds | stringKinds | kinds(KindArrayKey)
	unresolved    = kinds(KindTemplate, KindConditional, KindIntersection, KindOperator, KindClassConst, KindAlias)
)

type MixedKind uint8

const (
	MixedAny MixedKind = iota
	MixedNonNull
	MixedTruthy
	MixedFalsy
)

type StringFlags uint8

const (
	NonEmpty StringFlags = 1 << iota
	NonFalsy
	Numeric
	Lowercase
	Uppercase
	Literal
	CallableString
)

type ClassFilter uint8

const (
	AnyClass ClassFilter = iota
	ClassOnly
	InterfaceOnly
	TraitOnly
	EnumOnly
	numClassFilters
)

type Late uint8

const (
	Exact Late = iota
	Static
	This
)

type ResourceState uint8

const (
	AnyResource ResourceState = iota
	OpenResource
	ClosedResource
)

type CallableForm uint8

const (
	AnyCallable CallableForm = iota
	Closure
)

type Variance uint8

const (
	Invariant Variance = iota
	Covariant
	Contravariant
)

type Operator uint8

const (
	KeyOf Operator = iota
	ValueOf
	IntMask
	IntMaskOf
	PropertiesOf
	New
	TemplateType
	OffsetOf
	numOperators
)

type flag uint16

const (
	flagNonEmpty flag = 1 << iota
	flagOptional
	flagByRef
	flagVariadic
	flagUnsealed
	flagListShape
	flagNegated
	flagPure
	flagHasMin
	flagHasMax
	flagHasSignature
	flagTruthy
	flagTemplate
)
