package analyzer

import (
	"fmt"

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
	codeUnusedPragma                   = "unused-pragma"

	psalmInvalidDocblock           = "InvalidDocblock"
	psalmUndefinedVariable         = "UndefinedVariable"
	psalmPossiblyUndefinedVariable = "PossiblyUndefinedVariable"
	psalmUndefinedClass            = "UndefinedClass"
	psalmUndefinedFunction         = "UndefinedFunction"
	psalmUndefinedMethod           = "UndefinedMethod"
	psalmUndefinedPropertyFetch    = "UndefinedPropertyFetch"
	psalmUndefinedConstant         = "UndefinedConstant"
	psalmTooFewArguments           = "TooFewArguments"
	psalmTooManyArguments          = "TooManyArguments"
	psalmInvalidArgument           = "InvalidArgument"
	psalmPossiblyInvalidArgument   = "PossiblyInvalidArgument"
	psalmInvalidReturnStatement    = "InvalidReturnStatement"
	psalmNullReference             = "NullReference"
	psalmPossiblyNullReference     = "PossiblyNullReference"
	psalmNullPropertyFetch         = "NullPropertyFetch"
	psalmPossiblyNullPropertyFetch = "PossiblyNullPropertyFetch"
	psalmInvalidMethodCall         = "InvalidMethodCall"
	psalmInvalidPropertyFetch      = "InvalidPropertyFetch"
	psalmUnusedPsalmSuppress       = "UnusedPsalmSuppress"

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
	msgUnusedPragma              = "%s suppresses no issue"
	msgDocblock                  = "%s"
)

type shape uint8

const (
	shapeName shape = iota
	shapeMember
	shapeCount
	shapeArgument
	shapeReturn
	shapeNameType
)

type codeInfo struct {
	name   string
	psalm  string
	level  Level
	shape  shape
	format string
}

var codeTable = [numCodes]codeInfo{
	InvalidDocblock:                {codeInvalidDocblock, psalmInvalidDocblock, 2, shapeName, msgDocblock},
	UndefinedVariable:              {codeUndefinedVariable, psalmUndefinedVariable, 0, shapeName, msgUndefinedVariable},
	PossiblyUndefinedVariable:      {codePossiblyUndefinedVariable, psalmPossiblyUndefinedVariable, 1, shapeName, msgPossiblyUndefinedVariable},
	NonExistentClass:               {codeNonExistentClass, psalmUndefinedClass, 0, shapeName, msgNonExistentClass},
	NonExistentFunction:            {codeNonExistentFunction, psalmUndefinedFunction, 0, shapeName, msgNonExistentFunction},
	NonExistentMethod:              {codeNonExistentMethod, psalmUndefinedMethod, 0, shapeMember, msgNonExistentMethod},
	NonExistentProperty:            {codeNonExistentProperty, psalmUndefinedPropertyFetch, 2, shapeMember, msgNonExistentProperty},
	NonExistentClassConstant:       {codeNonExistentClassConstant, psalmUndefinedConstant, 0, shapeMember, msgNonExistentClassConstant},
	NonExistentConstant:            {codeNonExistentConstant, psalmUndefinedConstant, 0, shapeName, msgNonExistentConstant},
	TooFewArguments:                {codeTooFewArguments, psalmTooFewArguments, 0, shapeCount, msgTooFewArguments},
	TooManyArguments:               {codeTooManyArguments, psalmTooManyArguments, 0, shapeCount, msgTooManyArguments},
	InvalidArgument:                {codeInvalidArgument, psalmInvalidArgument, 5, shapeArgument, msgInvalidArgument},
	PossiblyInvalidArgument:        {codePossiblyInvalidArgument, psalmPossiblyInvalidArgument, 7, shapeArgument, msgInvalidArgument},
	InvalidReturnStatement:         {codeInvalidReturnStatement, psalmInvalidReturnStatement, 3, shapeReturn, msgInvalidReturn},
	PossiblyInvalidReturnStatement: {codePossiblyInvalidReturnStatement, psalmInvalidReturnStatement, 7, shapeReturn, msgInvalidReturn},
	NullMethodCall:                 {codeNullMethodCall, psalmNullReference, 2, shapeName, msgNullMethodCall},
	PossiblyNullMethodCall:         {codePossiblyNullMethodCall, psalmPossiblyNullReference, 8, shapeNameType, msgPossiblyNullMethodCall},
	NullPropertyAccess:             {codeNullPropertyAccess, psalmNullPropertyFetch, 2, shapeName, msgNullPropertyAccess},
	PossiblyNullPropertyAccess:     {codePossiblyNullPropertyAccess, psalmPossiblyNullPropertyFetch, 8, shapeNameType, msgPossiblyNullPropertyRead},
	InvalidMethodCall:              {codeInvalidMethodCall, psalmInvalidMethodCall, 2, shapeNameType, msgInvalidMethodCall},
	InvalidPropertyAccess:          {codeInvalidPropertyAccess, psalmInvalidPropertyFetch, 2, shapeNameType, msgInvalidPropertyAccess},
	UnusedPragma:                   {codeUnusedPragma, psalmUnusedPsalmSuppress, optional, shapeName, msgUnusedPragma},
}

func (c Code) String() string { return codeTable[c].name }

func ParseCode(name string) (Code, bool) {
	for c := range numCodes {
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
