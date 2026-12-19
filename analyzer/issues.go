package analyzer

import "github.com/stubbedev/php-parser-go/ast"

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
	numCodes
)

const (
	codeInvalidDocblock                = "invalid-docblock"
	codeUndefinedVariable              = "undefined-variable"
	codePossiblyUndefinedVariable      = "possibly-undefined-variable"
	codeNonExistentClass               = "non-existent-class"
	codeNonExistentFunction            = "non-existent-function"
	codeNonExistentMethod              = "non-existent-method"
	codeNonExistentProperty            = "non-existent-property"
	codeNonExistentClassConstant       = "non-existent-class-constant"
	codeNonExistentConstant            = "non-existent-constant"
	codeTooFewArguments                = "too-few-arguments"
	codeTooManyArguments               = "too-many-arguments"
	codeInvalidArgument                = "invalid-argument"
	codePossiblyInvalidArgument        = "possibly-invalid-argument"
	codeInvalidReturnStatement         = "invalid-return-statement"
	codePossiblyInvalidReturnStatement = "possibly-invalid-return-statement"
	codeNullMethodCall                 = "null-method-call"
	codePossiblyNullMethodCall         = "possibly-null-method-call"
	codeNullPropertyAccess             = "null-property-access"
	codePossiblyNullPropertyAccess     = "possibly-null-property-access"
	codeInvalidMethodCall              = "invalid-method-call"
	codeInvalidPropertyAccess          = "invalid-property-access"
)

var codeNames = [numCodes]string{
	InvalidDocblock: codeInvalidDocblock, UndefinedVariable: codeUndefinedVariable,
	PossiblyUndefinedVariable: codePossiblyUndefinedVariable, NonExistentClass: codeNonExistentClass,
	NonExistentFunction: codeNonExistentFunction, NonExistentMethod: codeNonExistentMethod,
	NonExistentProperty: codeNonExistentProperty, NonExistentClassConstant: codeNonExistentClassConstant,
	NonExistentConstant: codeNonExistentConstant, TooFewArguments: codeTooFewArguments,
	TooManyArguments: codeTooManyArguments, InvalidArgument: codeInvalidArgument,
	PossiblyInvalidArgument: codePossiblyInvalidArgument, InvalidReturnStatement: codeInvalidReturnStatement,
	PossiblyInvalidReturnStatement: codePossiblyInvalidReturnStatement, NullMethodCall: codeNullMethodCall,
	PossiblyNullMethodCall: codePossiblyNullMethodCall, NullPropertyAccess: codeNullPropertyAccess,
	PossiblyNullPropertyAccess: codePossiblyNullPropertyAccess, InvalidMethodCall: codeInvalidMethodCall,
	InvalidPropertyAccess: codeInvalidPropertyAccess,
}

func (c Code) String() string { return codeNames[c] }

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

type Issue struct {
	Code    Code
	Span    ast.Span
	Message string
}

const (
	enumName      = "name"
	enumValue     = "value"
	classStdClass = "stdClass"
	argv          = "argv"
	argc          = "argc"

	msgUndefinedVariable         = "variable $%s is not defined"
	msgPossiblyUndefinedVariable = "variable $%s might not be defined"
	msgNonExistentClass          = "class %s does not exist"
	msgNonExistentFunction       = "function %s does not exist"
	msgNonExistentMethod         = "method %s::%s() does not exist"
	msgNonExistentProperty       = "property %s::$%s does not exist"
	msgNonExistentClassConstant  = "constant %s::%s does not exist"
	msgNonExistentConstant       = "constant %s does not exist"
	msgTooFewArguments           = "%s expects at least %d arguments, %d given"
	msgTooManyArguments          = "%s expects at most %d arguments, %d given"
	msgInvalidArgument           = "argument $%s of %s expects %s, %s given"
	msgInvalidReturn             = "%s returns %s, declared %s"
	msgNullMethodCall            = "method %s() called on null"
	msgPossiblyNullMethodCall    = "method %s() called on %s, which might be null"
	msgNullPropertyAccess        = "property $%s read on null"
	msgPossiblyNullPropertyRead  = "property $%s read on %s, which might be null"
	msgInvalidMethodCall         = "method %s() called on %s"
	msgInvalidPropertyAccess     = "property $%s read on %s"
)
