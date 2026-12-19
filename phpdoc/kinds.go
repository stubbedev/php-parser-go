package phpdoc

import "github.com/stubbedev/php-parser-go/token"

type TypeKind uint8

const (
	KindNone TypeKind = iota
	KindName
	KindKeyword
	KindVariable
	KindInt
	KindFloat
	KindString
	KindNullable
	KindUnion
	KindIntersection
	KindGeneric
	KindArray
	KindOffset
	KindShape
	KindShapeItem
	KindShapeRest
	KindKey
	KindCallable
	KindParam
	KindConditional
	KindConstFetch
	KindConstName
	KindWildcard
	KindVariance
	numTypeKinds
)

const (
	kindLabelNone         = "None"
	kindLabelName         = "Name"
	kindLabelKeyword      = "Keyword"
	kindLabelVariable     = "Variable"
	kindLabelInt          = "Int"
	kindLabelFloat        = "Float"
	kindLabelString       = "String"
	kindLabelNullable     = "Nullable"
	kindLabelUnion        = "Union"
	kindLabelIntersection = "Intersection"
	kindLabelGeneric      = "Generic"
	kindLabelArray        = "Array"
	kindLabelOffset       = "Offset"
	kindLabelShape        = "Shape"
	kindLabelShapeItem    = "ShapeItem"
	kindLabelShapeRest    = "ShapeRest"
	kindLabelKey          = "Key"
	kindLabelCallable     = "Callable"
	kindLabelParam        = "Param"
	kindLabelConditional  = "Conditional"
	kindLabelConstFetch   = "ConstFetch"
	kindLabelConstName    = "ConstName"
	kindLabelWildcard     = "Wildcard"
	kindLabelVariance     = "Variance"
)

var typeKindNames = [numTypeKinds]string{
	KindNone:         kindLabelNone,
	KindName:         kindLabelName,
	KindKeyword:      kindLabelKeyword,
	KindVariable:     kindLabelVariable,
	KindInt:          kindLabelInt,
	KindFloat:        kindLabelFloat,
	KindString:       kindLabelString,
	KindNullable:     kindLabelNullable,
	KindUnion:        kindLabelUnion,
	KindIntersection: kindLabelIntersection,
	KindGeneric:      kindLabelGeneric,
	KindArray:        kindLabelArray,
	KindOffset:       kindLabelOffset,
	KindShape:        kindLabelShape,
	KindShapeItem:    kindLabelShapeItem,
	KindShapeRest:    kindLabelShapeRest,
	KindKey:          kindLabelKey,
	KindCallable:     kindLabelCallable,
	KindParam:        kindLabelParam,
	KindConditional:  kindLabelConditional,
	KindConstFetch:   kindLabelConstFetch,
	KindConstName:    kindLabelConstName,
	KindWildcard:     kindLabelWildcard,
	KindVariance:     kindLabelVariance,
}

func (k TypeKind) String() string { return typeKindNames[k] }

type kindSet uint32

func kinds(ks ...TypeKind) kindSet {
	var s kindSet
	for _, k := range ks {
		s |= 1 << k
	}
	return s
}

func (s kindSet) has(k TypeKind) bool { return s&(1<<k) != 0 }

type Variance uint8

const (
	Invariant Variance = iota
	Covariant
	Contravariant
)

type Prefix uint8

const (
	NoPrefix Prefix = iota
	Psalm
	PHPStan
	Phan
	numPrefixes
)

var prefixTexts = [numPrefixes]string{Psalm: prefixPsalm, PHPStan: prefixPHPStan, Phan: prefixPhan}

type TagKind uint8

const (
	TagOther TagKind = iota
	TagParam
	TagReturn
	TagVar
	TagThrows
	TagProperty
	TagPropertyRead
	TagPropertyWrite
	TagMethod
	TagTemplate
	TagExtends
	TagImplements
	TagUse
	TagMixin
	TagTypeAlias
	TagImportType
	TagAssert
	TagAssertIfTrue
	TagAssertIfFalse
	TagParamOut
	TagParamClosureThis
	TagSelfOut
	TagDeprecated
	TagInternal
	TagFinal
	TagImmutable
	TagReadonly
	TagPure
	numTagKinds
)

type tagName struct {
	kind     TagKind
	variance Variance
}

type tagSpec struct {
	label   string
	names   []string
	grammar func(*parser, *Tag)
}

var tagSpecs = [numTagKinds]tagSpec{
	TagOther:            {tagLabelOther, nil, (*parser).noGrammar},
	TagParam:            {nameParam, []string{nameParam}, (*parser).paramTag},
	TagReturn:           {nameReturn, []string{nameReturn}, (*parser).typeTag},
	TagVar:              {nameVar, []string{nameVar}, (*parser).varTag},
	TagThrows:           {nameThrows, []string{nameThrows}, (*parser).typeTag},
	TagProperty:         {nameProperty, []string{nameProperty}, (*parser).varTag},
	TagPropertyRead:     {namePropertyRead, []string{namePropertyRead}, (*parser).varTag},
	TagPropertyWrite:    {namePropertyWrite, []string{namePropertyWrite}, (*parser).varTag},
	TagMethod:           {nameMethod, []string{nameMethod}, (*parser).methodTag},
	TagTemplate:         {nameTemplate, []string{nameTemplate}, (*parser).templateTag},
	TagExtends:          {nameExtends, []string{nameExtends, nameTemplateExtends, nameInherits}, (*parser).typeTag},
	TagImplements:       {nameImplements, []string{nameImplements, nameTemplateImplements}, (*parser).typeTag},
	TagUse:              {nameUse, []string{nameUse, nameTemplateUse}, (*parser).typeTag},
	TagMixin:            {nameMixin, []string{nameMixin}, (*parser).typeTag},
	TagTypeAlias:        {nameType, []string{nameType}, (*parser).typeAliasTag},
	TagImportType:       {nameImportType, []string{nameImportType}, (*parser).importTypeTag},
	TagAssert:           {nameAssert, []string{nameAssert}, (*parser).assertTag},
	TagAssertIfTrue:     {nameAssertIfTrue, []string{nameAssertIfTrue}, (*parser).assertTag},
	TagAssertIfFalse:    {nameAssertIfFalse, []string{nameAssertIfFalse}, (*parser).assertTag},
	TagParamOut:         {nameParamOut, []string{nameParamOut}, (*parser).varTag},
	TagParamClosureThis: {nameParamClosureThis, []string{nameParamClosureThis}, (*parser).varTag},
	TagSelfOut:          {nameSelfOut, []string{nameSelfOut, nameThisOut}, (*parser).typeTag},
	TagDeprecated:       {nameDeprecated, []string{nameDeprecated}, (*parser).noGrammar},
	TagInternal:         {nameInternal, []string{nameInternal}, (*parser).noGrammar},
	TagFinal:            {token.TextFinal, []string{token.TextFinal}, (*parser).noGrammar},
	TagImmutable:        {nameImmutable, []string{nameImmutable}, (*parser).noGrammar},
	TagReadonly:         {token.TextReadonly, []string{token.TextReadonly}, (*parser).noGrammar},
	TagPure:             {namePure, []string{namePure}, (*parser).noGrammar},
}

var tagNames = func() map[string]tagName {
	m := map[string]tagName{}
	for k, spec := range tagSpecs {
		for _, name := range spec.names {
			m[name] = tagName{kind: TagKind(k)}
		}
	}
	m[nameTemplateCovariant] = tagName{kind: TagTemplate, variance: Covariant}
	m[nameTemplateContravariant] = tagName{kind: TagTemplate, variance: Contravariant}
	return m
}()

func (k TagKind) String() string { return tagSpecs[k].label }
