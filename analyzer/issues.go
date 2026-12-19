package analyzer

import (
	"fmt"
	"iter"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type Code uint8

const (
	InvalidDocblock Code = iota
	UndefinedVariable
	PossiblyUndefinedVariable
	NonExistentClass
	NonExistentFunction
	NonExistentMethod
	NonExistentProperty
	NonExistentClassConstant
	NonExistentConstant
	TooFewArguments
	TooManyArguments
	InvalidArgument
	PossiblyInvalidArgument
	InvalidReturnStatement
	PossiblyInvalidReturnStatement
	NullMethodCall
	PossiblyNullMethodCall
	NullPropertyAccess
	PossiblyNullPropertyAccess
	InvalidMethodCall
	InvalidPropertyAccess
	UnusedPragma
	MissingReturnStatement
	UnreachableCode
	RedundantCondition
	ImpossibleCondition
	MatchNotExhaustive
	UnusedVariable
	UnusedParameter
	InaccessibleMethod
	InaccessibleProperty
	InaccessibleClassConstant
	StaticCallToInstanceMethod
	ReadonlyPropertyWrite
	InvalidPropertyAssignmentValue
	PossiblyInvalidPropertyAssignmentValue
	AbstractInstantiation
	InterfaceInstantiation
	EnumInstantiation
	UnimplementedAbstractMethod
	IncompatibleParameterType
	IncompatibleReturnType
	OverrideFinalMethod
	ExtendFinalClass
	InvalidOverrideAttribute
	InvalidNamedArgument
	UndefinedArrayIndex
	PossiblyUndefinedArrayIndex
	InvalidArrayAccess
	InvalidOperand
	ArrayToStringConversion
	DeprecatedUsage
	InternalUsage
	MissingThrowsDocblock
	ImpureFunctionCall
	InvalidYield
	MismatchingDocblockParamType
	MismatchingDocblockReturnType
	InvalidEnumCaseValue
	MissingTemplateParameter
	numCodes
)

const (
	codeInvalidDocblock                        = "invalid-docblock"
	codeUndefinedVariable                      = "undefined-variable"
	codePossiblyUndefinedVariable              = "possibly-undefined-variable"
	codeNonExistentClass                       = "non-existent-class"
	codeNonExistentFunction                    = "non-existent-function"
	codeNonExistentMethod                      = "non-existent-method"
	codeNonExistentProperty                    = "non-existent-property"
	codeNonExistentClassConstant               = "non-existent-class-constant"
	codeNonExistentConstant                    = "non-existent-constant"
	codeTooFewArguments                        = "too-few-arguments"
	codeTooManyArguments                       = "too-many-arguments"
	codeInvalidArgument                        = "invalid-argument"
	codePossiblyInvalidArgument                = "possibly-invalid-argument"
	codeInvalidReturnStatement                 = "invalid-return-statement"
	codePossiblyInvalidReturnStatement         = "possibly-invalid-return-statement"
	codeNullMethodCall                         = "null-method-call"
	codePossiblyNullMethodCall                 = "possibly-null-method-call"
	codeNullPropertyAccess                     = "null-property-access"
	codePossiblyNullPropertyAccess             = "possibly-null-property-access"
	codeInvalidMethodCall                      = "invalid-method-call"
	codeInvalidPropertyAccess                  = "invalid-property-access"
	codeUnusedPragma                           = "unused-pragma"
	codeMissingReturnStatement                 = "missing-return-statement"
	codeUnreachableCode                        = "unreachable-code"
	codeRedundantCondition                     = "redundant-condition"
	codeImpossibleCondition                    = "impossible-condition"
	codeMatchNotExhaustive                     = "match-not-exhaustive"
	codeUnusedVariable                         = "unused-variable"
	codeUnusedParameter                        = "unused-parameter"
	codeInaccessibleMethod                     = "inaccessible-method"
	codeInaccessibleProperty                   = "inaccessible-property"
	codeInaccessibleClassConstant              = "inaccessible-class-constant"
	codeStaticCallToInstanceMethod             = "static-call-to-instance-method"
	codeReadonlyPropertyWrite                  = "readonly-property-write"
	codeInvalidPropertyAssignmentValue         = "invalid-property-assignment-value"
	codePossiblyInvalidPropertyAssignmentValue = "possibly-invalid-property-assignment-value"
	codeAbstractInstantiation                  = "abstract-instantiation"
	codeInterfaceInstantiation                 = "interface-instantiation"
	codeEnumInstantiation                      = "enum-instantiation"
	codeUnimplementedAbstractMethod            = "unimplemented-abstract-method"
	codeIncompatibleParameterType              = "incompatible-parameter-type"
	codeIncompatibleReturnType                 = "incompatible-return-type"
	codeOverrideFinalMethod                    = "override-final-method"
	codeExtendFinalClass                       = "extend-final-class"
	codeInvalidOverrideAttribute               = "invalid-override-attribute"
	codeInvalidNamedArgument                   = "invalid-named-argument"
	codeUndefinedArrayIndex                    = "undefined-array-index"
	codePossiblyUndefinedArrayIndex            = "possibly-undefined-array-index"
	codeInvalidArrayAccess                     = "invalid-array-access"
	codeInvalidOperand                         = "invalid-operand"
	codeArrayToStringConversion                = "array-to-string-conversion"
	codeDeprecatedUsage                        = "deprecated-usage"
	codeInternalUsage                          = "internal-usage"
	codeMissingThrowsDocblock                  = "missing-throws-docblock"
	codeImpureFunctionCall                     = "impure-function-call"
	codeInvalidYield                           = "invalid-yield"
	codeMismatchingDocblockParamType           = "mismatching-docblock-param-type"
	codeMismatchingDocblockReturnType          = "mismatching-docblock-return-type"
	codeInvalidEnumCaseValue                   = "invalid-enum-case-value"
	codeMissingTemplateParameter               = "missing-template-parameter"

	psalmInvalidDocblock                        = "InvalidDocblock"
	psalmUndefinedVariable                      = "UndefinedVariable"
	psalmPossiblyUndefinedVariable              = "PossiblyUndefinedVariable"
	psalmUndefinedClass                         = "UndefinedClass"
	psalmUndefinedFunction                      = "UndefinedFunction"
	psalmUndefinedMethod                        = "UndefinedMethod"
	psalmUndefinedPropertyFetch                 = "UndefinedPropertyFetch"
	psalmUndefinedConstant                      = "UndefinedConstant"
	psalmTooFewArguments                        = "TooFewArguments"
	psalmTooManyArguments                       = "TooManyArguments"
	psalmInvalidArgument                        = "InvalidArgument"
	psalmPossiblyInvalidArgument                = "PossiblyInvalidArgument"
	psalmInvalidReturnStatement                 = "InvalidReturnStatement"
	psalmNullReference                          = "NullReference"
	psalmPossiblyNullReference                  = "PossiblyNullReference"
	psalmNullPropertyFetch                      = "NullPropertyFetch"
	psalmPossiblyNullPropertyFetch              = "PossiblyNullPropertyFetch"
	psalmInvalidMethodCall                      = "InvalidMethodCall"
	psalmInvalidPropertyFetch                   = "InvalidPropertyFetch"
	psalmUnusedPsalmSuppress                    = "UnusedPsalmSuppress"
	psalmMissingReturnStatement                 = "InvalidReturnType"
	psalmUnreachableCode                        = "UnevaluatedCode"
	psalmRedundantCondition                     = "RedundantCondition"
	psalmImpossibleCondition                    = "TypeDoesNotContainType"
	psalmMatchNotExhaustive                     = "UnhandledMatchCondition"
	psalmUnusedVariable                         = "UnusedVariable"
	psalmUnusedParameter                        = "UnusedParam"
	psalmInaccessibleMethod                     = "InaccessibleMethod"
	psalmInaccessibleProperty                   = "InaccessibleProperty"
	psalmInaccessibleClassConstant              = "InaccessibleClassConstant"
	psalmStaticCallToInstanceMethod             = "InvalidStaticInvocation"
	psalmReadonlyPropertyWrite                  = "InaccessibleProperty"
	psalmInvalidPropertyAssignmentValue         = "InvalidPropertyAssignmentValue"
	psalmPossiblyInvalidPropertyAssignmentValue = "PossiblyInvalidPropertyAssignmentValue"
	psalmAbstractInstantiation                  = "AbstractInstantiation"
	psalmInterfaceInstantiation                 = "InterfaceInstantiation"
	psalmEnumInstantiation                      = "EnumInstantiation"
	psalmUnimplementedAbstractMethod            = "UnimplementedAbstractMethod"
	psalmIncompatibleParameterType              = "MethodSignatureMismatch"
	psalmIncompatibleReturnType                 = "ImplementedReturnTypeMismatch"
	psalmOverrideFinalMethod                    = "OverriddenFinalMethod"
	psalmExtendFinalClass                       = "InvalidExtendClass"
	psalmInvalidOverrideAttribute               = "InvalidOverride"
	psalmInvalidNamedArgument                   = "InvalidNamedArgument"
	psalmUndefinedArrayIndex                    = "UndefinedArrayOffset"
	psalmPossiblyUndefinedArrayIndex            = "PossiblyUndefinedArrayOffset"
	psalmInvalidArrayAccess                     = "InvalidArrayAccess"
	psalmInvalidOperand                         = "InvalidOperand"
	psalmArrayToStringConversion                = "InvalidCast"
	psalmDeprecatedUsage                        = "DeprecatedMethod"
	psalmInternalUsage                          = "InternalMethod"
	psalmMissingThrowsDocblock                  = "MissingThrowsDocblock"
	psalmImpureFunctionCall                     = "ImpureFunctionCall"
	psalmInvalidYield                           = "InvalidYield"
	psalmMismatchingDocblockParamType           = "MismatchingDocblockParamType"
	psalmMismatchingDocblockReturnType          = "MismatchingDocblockReturnType"
	psalmInvalidEnumCaseValue                   = "InvalidEnumCaseValue"
	psalmMissingTemplateParameter               = "MissingTemplateParam"

	msgUndefinedVariable             = "variable $%s is not defined"
	msgPossiblyUndefinedVariable     = "variable $%s might not be defined"
	msgNonExistentClass              = "class %s does not exist"
	msgNonExistentFunction           = "function %s does not exist"
	msgNonExistentMethod             = "method %s::%s() does not exist"
	msgNonExistentProperty           = "property %s::$%s does not exist"
	msgNonExistentClassConstant      = "constant %s::%s does not exist"
	msgNonExistentConstant           = "constant %s does not exist"
	msgTooFewArguments               = "%s expects at least %d arguments, %d given"
	msgTooManyArguments              = "%s expects at most %d arguments, %d given"
	msgInvalidArgument               = "argument $%s of %s expects %s, %s given"
	msgInvalidReturn                 = "%s returns %s, declared %s"
	msgNullMethodCall                = "method %s() called on null"
	msgPossiblyNullMethodCall        = "method %s() called on %s, which might be null"
	msgNullPropertyAccess            = "property $%s read on null"
	msgPossiblyNullPropertyRead      = "property $%s read on %s, which might be null"
	msgInvalidMethodCall             = "method %s() called on %s"
	msgInvalidPropertyAccess         = "property $%s read on %s"
	msgUnusedPragma                  = "%s suppresses no issue"
	msgDocblock                      = "%s"
	msgMissingReturn                 = "%s can end without returning %s"
	msgUnreachableCode               = "code after %s is unreachable"
	msgRedundantCondition            = "%s is always true"
	msgImpossibleCondition           = "%s is always false"
	msgMatchNotExhaustive            = "match on %s does not handle %s"
	msgUnusedVariable                = "variable $%s is never read"
	msgUnusedParameter               = "parameter $%s is never read"
	msgInaccessibleMethod            = "method %s::%s() is not visible here"
	msgInaccessibleProperty          = "property %s::$%s is not visible here"
	msgInaccessibleClassConstant     = "constant %s::%s is not visible here"
	msgStaticCallToInstanceMethod    = "method %s::%s() is not static"
	msgReadonlyPropertyWrite         = "property %s::$%s is readonly here"
	msgInvalidPropertyAssignment     = "property $%s of %s expects %s, %s given"
	msgAbstractInstantiation         = "class %s is abstract and cannot be instantiated"
	msgInterfaceInstantiation        = "%s is an interface and cannot be instantiated"
	msgEnumInstantiation             = "enum %s cannot be instantiated"
	msgUnimplementedAbstractMethod   = "class %s does not implement method %s()"
	msgIncompatibleParameterType     = "parameter $%s of %s accepts %s, which does not cover the overridden %s"
	msgIncompatibleReturnType        = "%s returns %s, which the overridden %s does not cover"
	msgOverrideFinalMethod           = "method %s::%s() is final and cannot be overridden"
	msgExtendFinalClass              = "class %s is final and cannot be extended"
	msgInvalidOverrideAttribute      = "method %s::%s() is marked #[Override] but overrides nothing"
	msgInvalidNamedArgument          = "%s has no parameter $%s"
	msgUndefinedArrayIndex           = "offset %s does not exist on %s"
	msgPossiblyUndefinedArrayIndex   = "offset %s might not exist on %s"
	msgInvalidArrayAccess            = "offset %s read on %s"
	msgInvalidOperand                = "%s on %s and %s"
	msgArrayToStringConversion       = "%s converts %s to a string"
	msgDeprecatedUsage               = "%s is deprecated"
	msgInternalUsage                 = "%s is internal"
	msgMissingThrowsDocblock         = "%s can throw %s, which it does not declare"
	msgImpureFunctionCall            = "pure %s calls impure code"
	msgInvalidYield                  = "%s yields %s, declared %s"
	msgMismatchingDocblockParamType  = "@param of $%s in %s is %s, which the native %s does not allow"
	msgMismatchingDocblockReturnType = "@return of %s is %s, which the native %s does not allow"
	msgInvalidEnumCaseValue          = "case %s has a value of type %s, which the backing type does not allow"
	msgMissingTemplateParameter      = "%s is generic but its type arguments are not given"
)

type shape uint8

const (
	shapeName shape = iota
	shapeMember
	shapeCount
	shapeArgument
	shapeReturn
	shapeNameType
	shapeFormatted
)

type codeInfo struct {
	name   string
	psalm  string
	level  Level
	shape  shape
	format string
}

var codeTable = [MaxCodes]codeInfo{
	InvalidDocblock:                        {codeInvalidDocblock, psalmInvalidDocblock, 2, shapeName, msgDocblock},
	UndefinedVariable:                      {codeUndefinedVariable, psalmUndefinedVariable, 0, shapeName, msgUndefinedVariable},
	PossiblyUndefinedVariable:              {codePossiblyUndefinedVariable, psalmPossiblyUndefinedVariable, 1, shapeName, msgPossiblyUndefinedVariable},
	NonExistentClass:                       {codeNonExistentClass, psalmUndefinedClass, 0, shapeName, msgNonExistentClass},
	NonExistentFunction:                    {codeNonExistentFunction, psalmUndefinedFunction, 0, shapeName, msgNonExistentFunction},
	NonExistentMethod:                      {codeNonExistentMethod, psalmUndefinedMethod, 0, shapeMember, msgNonExistentMethod},
	NonExistentProperty:                    {codeNonExistentProperty, psalmUndefinedPropertyFetch, 2, shapeMember, msgNonExistentProperty},
	NonExistentClassConstant:               {codeNonExistentClassConstant, psalmUndefinedConstant, 0, shapeMember, msgNonExistentClassConstant},
	NonExistentConstant:                    {codeNonExistentConstant, psalmUndefinedConstant, 0, shapeName, msgNonExistentConstant},
	TooFewArguments:                        {codeTooFewArguments, psalmTooFewArguments, 0, shapeCount, msgTooFewArguments},
	TooManyArguments:                       {codeTooManyArguments, psalmTooManyArguments, 0, shapeCount, msgTooManyArguments},
	InvalidArgument:                        {codeInvalidArgument, psalmInvalidArgument, 5, shapeArgument, msgInvalidArgument},
	PossiblyInvalidArgument:                {codePossiblyInvalidArgument, psalmPossiblyInvalidArgument, 7, shapeArgument, msgInvalidArgument},
	InvalidReturnStatement:                 {codeInvalidReturnStatement, psalmInvalidReturnStatement, 3, shapeReturn, msgInvalidReturn},
	PossiblyInvalidReturnStatement:         {codePossiblyInvalidReturnStatement, psalmInvalidReturnStatement, 7, shapeReturn, msgInvalidReturn},
	NullMethodCall:                         {codeNullMethodCall, psalmNullReference, 2, shapeName, msgNullMethodCall},
	PossiblyNullMethodCall:                 {codePossiblyNullMethodCall, psalmPossiblyNullReference, 8, shapeNameType, msgPossiblyNullMethodCall},
	NullPropertyAccess:                     {codeNullPropertyAccess, psalmNullPropertyFetch, 2, shapeName, msgNullPropertyAccess},
	PossiblyNullPropertyAccess:             {codePossiblyNullPropertyAccess, psalmPossiblyNullPropertyFetch, 8, shapeNameType, msgPossiblyNullPropertyRead},
	InvalidMethodCall:                      {codeInvalidMethodCall, psalmInvalidMethodCall, 2, shapeNameType, msgInvalidMethodCall},
	InvalidPropertyAccess:                  {codeInvalidPropertyAccess, psalmInvalidPropertyFetch, 2, shapeNameType, msgInvalidPropertyAccess},
	UnusedPragma:                           {codeUnusedPragma, psalmUnusedPsalmSuppress, optional, shapeName, msgUnusedPragma},
	MissingReturnStatement:                 {codeMissingReturnStatement, psalmMissingReturnStatement, 0, shapeNameType, msgMissingReturn},
	UnreachableCode:                        {codeUnreachableCode, psalmUnreachableCode, 4, shapeName, msgUnreachableCode},
	RedundantCondition:                     {codeRedundantCondition, psalmRedundantCondition, 4, shapeName, msgRedundantCondition},
	ImpossibleCondition:                    {codeImpossibleCondition, psalmImpossibleCondition, 4, shapeName, msgImpossibleCondition},
	MatchNotExhaustive:                     {codeMatchNotExhaustive, psalmMatchNotExhaustive, 0, shapeNameType, msgMatchNotExhaustive},
	UnusedVariable:                         {codeUnusedVariable, psalmUnusedVariable, optional, shapeName, msgUnusedVariable},
	UnusedParameter:                        {codeUnusedParameter, psalmUnusedParameter, optional, shapeName, msgUnusedParameter},
	InaccessibleMethod:                     {codeInaccessibleMethod, psalmInaccessibleMethod, 0, shapeMember, msgInaccessibleMethod},
	InaccessibleProperty:                   {codeInaccessibleProperty, psalmInaccessibleProperty, 0, shapeMember, msgInaccessibleProperty},
	InaccessibleClassConstant:              {codeInaccessibleClassConstant, psalmInaccessibleClassConstant, 0, shapeMember, msgInaccessibleClassConstant},
	StaticCallToInstanceMethod:             {codeStaticCallToInstanceMethod, psalmStaticCallToInstanceMethod, 0, shapeMember, msgStaticCallToInstanceMethod},
	ReadonlyPropertyWrite:                  {codeReadonlyPropertyWrite, psalmReadonlyPropertyWrite, 0, shapeMember, msgReadonlyPropertyWrite},
	InvalidPropertyAssignmentValue:         {codeInvalidPropertyAssignmentValue, psalmInvalidPropertyAssignmentValue, 3, shapeArgument, msgInvalidPropertyAssignment},
	PossiblyInvalidPropertyAssignmentValue: {codePossiblyInvalidPropertyAssignmentValue, psalmPossiblyInvalidPropertyAssignmentValue, 7, shapeArgument, msgInvalidPropertyAssignment},
	AbstractInstantiation:                  {codeAbstractInstantiation, psalmAbstractInstantiation, 0, shapeName, msgAbstractInstantiation},
	InterfaceInstantiation:                 {codeInterfaceInstantiation, psalmInterfaceInstantiation, 0, shapeName, msgInterfaceInstantiation},
	EnumInstantiation:                      {codeEnumInstantiation, psalmEnumInstantiation, 0, shapeName, msgEnumInstantiation},
	UnimplementedAbstractMethod:            {codeUnimplementedAbstractMethod, psalmUnimplementedAbstractMethod, 0, shapeMember, msgUnimplementedAbstractMethod},
	IncompatibleParameterType:              {codeIncompatibleParameterType, psalmIncompatibleParameterType, 3, shapeArgument, msgIncompatibleParameterType},
	IncompatibleReturnType:                 {codeIncompatibleReturnType, psalmIncompatibleReturnType, 3, shapeReturn, msgIncompatibleReturnType},
	OverrideFinalMethod:                    {codeOverrideFinalMethod, psalmOverrideFinalMethod, 0, shapeMember, msgOverrideFinalMethod},
	ExtendFinalClass:                       {codeExtendFinalClass, psalmExtendFinalClass, 0, shapeName, msgExtendFinalClass},
	InvalidOverrideAttribute:               {codeInvalidOverrideAttribute, psalmInvalidOverrideAttribute, 0, shapeMember, msgInvalidOverrideAttribute},
	InvalidNamedArgument:                   {codeInvalidNamedArgument, psalmInvalidNamedArgument, 0, shapeMember, msgInvalidNamedArgument},
	UndefinedArrayIndex:                    {codeUndefinedArrayIndex, psalmUndefinedArrayIndex, 3, shapeNameType, msgUndefinedArrayIndex},
	PossiblyUndefinedArrayIndex:            {codePossiblyUndefinedArrayIndex, psalmPossiblyUndefinedArrayIndex, 7, shapeNameType, msgPossiblyUndefinedArrayIndex},
	InvalidArrayAccess:                     {codeInvalidArrayAccess, psalmInvalidArrayAccess, 3, shapeNameType, msgInvalidArrayAccess},
	InvalidOperand:                         {codeInvalidOperand, psalmInvalidOperand, 2, shapeReturn, msgInvalidOperand},
	ArrayToStringConversion:                {codeArrayToStringConversion, psalmArrayToStringConversion, 2, shapeNameType, msgArrayToStringConversion},
	DeprecatedUsage:                        {codeDeprecatedUsage, psalmDeprecatedUsage, optional, shapeName, msgDeprecatedUsage},
	InternalUsage:                          {codeInternalUsage, psalmInternalUsage, optional, shapeName, msgInternalUsage},
	MissingThrowsDocblock:                  {codeMissingThrowsDocblock, psalmMissingThrowsDocblock, optional, shapeNameType, msgMissingThrowsDocblock},
	ImpureFunctionCall:                     {codeImpureFunctionCall, psalmImpureFunctionCall, optional, shapeName, msgImpureFunctionCall},
	InvalidYield:                           {codeInvalidYield, psalmInvalidYield, 3, shapeReturn, msgInvalidYield},
	MismatchingDocblockParamType:           {codeMismatchingDocblockParamType, psalmMismatchingDocblockParamType, 2, shapeArgument, msgMismatchingDocblockParamType},
	MismatchingDocblockReturnType:          {codeMismatchingDocblockReturnType, psalmMismatchingDocblockReturnType, 2, shapeReturn, msgMismatchingDocblockReturnType},
	InvalidEnumCaseValue:                   {codeInvalidEnumCaseValue, psalmInvalidEnumCaseValue, 0, shapeNameType, msgInvalidEnumCaseValue},
	MissingTemplateParameter:               {codeMissingTemplateParameter, psalmMissingTemplateParameter, 6, shapeName, msgMissingTemplateParameter},
}

const (
	MaxCodes          = 1 << 8
	errCodeRegistered = "analyzer: code %q is already registered"
	errCodesExhausted = "analyzer: registering %q: all %d codes are taken"
)

type CodeSpec struct {
	Name    string
	Level   Level
	Format  string
	PHPStan string
}

var registry = struct {
	sync.Mutex
	next int
}{next: int(numCodes)}

func RegisterCode(spec CodeSpec) Code {
	registry.Lock()
	defer registry.Unlock()
	if _, taken := ParseCode(spec.Name); taken {
		panic(fmt.Sprintf(errCodeRegistered, spec.Name))
	}
	if registry.next == MaxCodes {
		panic(fmt.Sprintf(errCodesExhausted, spec.Name, MaxCodes))
	}
	c := Code(registry.next)
	registry.next++
	codeTable[c] = codeInfo{name: spec.Name, level: spec.Level, shape: shapeFormatted, format: spec.Format}
	if spec.PHPStan != token.TextNone {
		addIdentifier(identifier{spec.PHPStan, []Code{c}})
	}
	return c
}

func registeredCodes() iter.Seq[Code] {
	return func(yield func(Code) bool) {
		for c := range registry.next {
			if !yield(Code(c)) {
				return
			}
		}
	}
}

func (c Code) String() string { return codeTable[c].name }

func ParseCode(name string) (Code, bool) {
	for c := range registeredCodes() {
		if codeTable[c].name == name {
			return c, true
		}
	}
	return 0, false
}

type Severity uint8

const (
	Off Severity = iota
	Info
	Warning
	Error
)

type subject struct {
	class string
	name  string
	value types.Type
}

func (s subject) String() string {
	switch {
	case !s.value.IsNil():
		return s.value.String()
	case s.class != token.TextNone:
		return s.class + memberSeparator + s.name
	}
	return s.name
}

type Issue struct {
	Code     Code
	Severity Severity
	Span     ast.Span
	subject  subject
	name     string
	types    [2]types.Type
	counts   [2]int
}

func (i Issue) Message() string {
	info := &codeTable[i.Code]
	switch info.shape {
	case shapeMember:
		return fmt.Sprintf(info.format, i.subject.class, i.subject.name)
	case shapeCount:
		return fmt.Sprintf(info.format, i.subject, i.counts[0], i.counts[1])
	case shapeArgument:
		return fmt.Sprintf(info.format, i.name, i.subject, i.types[0], i.types[1])
	case shapeReturn:
		return fmt.Sprintf(info.format, i.subject, i.types[0], i.types[1])
	case shapeNameType:
		return fmt.Sprintf(info.format, i.name, i.types[0])
	case shapeFormatted:
		return i.name
	}
	return fmt.Sprintf(info.format, i.name)
}

func named(code Code, at ast.Span, name string) Issue {
	return Issue{Code: code, Span: at, name: name}
}

func member(code Code, at ast.Span, class, name string) Issue {
	return Issue{Code: code, Span: at, subject: subject{class: class, name: name}}
}

func typed(code Code, at ast.Span, name string, t types.Type) Issue {
	return Issue{Code: code, Span: at, name: name, types: [2]types.Type{t}}
}

const (
	superGlobals = "GLOBALS"
	superServer  = "_SERVER"
	superGet     = "_GET"
	superPost    = "_POST"
	superFiles   = "_FILES"
	superCookie  = "_COOKIE"
	superSession = "_SESSION"
	superRequest = "_REQUEST"
	superEnv     = "_ENV"
)

var superglobals = map[string]bool{
	superGlobals: true, superServer: true, superGet: true, superPost: true, superFiles: true,
	superCookie: true, superSession: true, superRequest: true, superEnv: true,
}

const (
	enumName      = "name"
	enumValue     = "value"
	classStdClass = "stdClass"
	argv          = "argv"
	argc          = "argc"
)
