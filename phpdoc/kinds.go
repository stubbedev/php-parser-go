package phpdoc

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

var typeKindNames = [numTypeKinds]string{
	KindNone: "None", KindName: "Name", KindKeyword: "Keyword", KindVariable: "Variable",
	KindInt: "Int", KindFloat: "Float", KindString: "String", KindNullable: "Nullable",
	KindUnion: "Union", KindIntersection: "Intersection", KindGeneric: "Generic", KindArray: "Array",
	KindOffset: "Offset", KindShape: "Shape", KindShapeItem: "ShapeItem", KindShapeRest: "ShapeRest",
	KindKey: "Key", KindCallable: "Callable", KindParam: "Param", KindConditional: "Conditional",
	KindConstFetch: "ConstFetch", KindConstName: "ConstName", KindWildcard: "Wildcard", KindVariance: "Variance",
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

var prefixTexts = [numPrefixes]string{Psalm: "psalm-", PHPStan: "phpstan-", Phan: "phan-"}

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
	TagSelfOut
	TagDeprecated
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
	TagOther:         {"other", nil, (*parser).noGrammar},
	TagParam:         {"param", []string{"param"}, (*parser).paramTag},
	TagReturn:        {"return", []string{"return"}, (*parser).typeTag},
	TagVar:           {"var", []string{"var"}, (*parser).varTag},
	TagThrows:        {"throws", []string{"throws"}, (*parser).typeTag},
	TagProperty:      {"property", []string{"property"}, (*parser).varTag},
	TagPropertyRead:  {"property-read", []string{"property-read"}, (*parser).varTag},
	TagPropertyWrite: {"property-write", []string{"property-write"}, (*parser).varTag},
	TagMethod:        {"method", []string{"method"}, (*parser).methodTag},
	TagTemplate:      {"template", []string{"template"}, (*parser).templateTag},
	TagExtends:       {"extends", []string{"extends", "template-extends", "inherits"}, (*parser).typeTag},
	TagImplements:    {"implements", []string{"implements", "template-implements"}, (*parser).typeTag},
	TagUse:           {"use", []string{"use", "template-use"}, (*parser).typeTag},
	TagMixin:         {"mixin", []string{"mixin"}, (*parser).typeTag},
	TagTypeAlias:     {"type", []string{"type"}, (*parser).typeAliasTag},
	TagImportType:    {"import-type", []string{"import-type"}, (*parser).importTypeTag},
	TagAssert:        {"assert", []string{"assert"}, (*parser).assertTag},
	TagAssertIfTrue:  {"assert-if-true", []string{"assert-if-true"}, (*parser).assertTag},
	TagAssertIfFalse: {"assert-if-false", []string{"assert-if-false"}, (*parser).assertTag},
	TagParamOut:      {"param-out", []string{"param-out"}, (*parser).varTag},
	TagSelfOut:       {"self-out", []string{"self-out", "this-out"}, (*parser).typeTag},
	TagDeprecated:    {"deprecated", []string{"deprecated"}, (*parser).noGrammar},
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
