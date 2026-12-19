package analyzer

import "iter"

const (
	idVariableUndefined         = "variable.undefined"
	idClassNotFound             = "class.notFound"
	idInterfaceNotFound         = "interface.notFound"
	idTraitNotFound             = "trait.notFound"
	idFunctionNotFound          = "function.notFound"
	idMethodNotFound            = "method.notFound"
	idStaticMethodNotFound      = "staticMethod.notFound"
	idPropertyNotFound          = "property.notFound"
	idStaticPropertyNotFound    = "staticProperty.notFound"
	idClassConstantNotFound     = "classConstant.notFound"
	idConstantNotFound          = "constant.notFound"
	idArgumentsCount            = "arguments.count"
	idArgumentType              = "argument.type"
	idReturnType                = "return.type"
	idMethodNonObject           = "method.nonObject"
	idStaticMethodNonObject     = "staticMethod.nonObject"
	idPropertyNonObject         = "property.nonObject"
	idStaticPropertyNonObject   = "staticProperty.nonObject"
	idPhpDocParseError          = "phpDoc.parseError"
	idParameterUnresolvableType = "parameter.unresolvableType"
	idReturnUnresolvableType    = "return.unresolvableType"
	idPropertyUnresolvableType  = "property.unresolvableType"
	idVarTagUnresolvableType    = "varTag.unresolvableType"
	idIgnoreUnmatched           = "ignore.unmatched"
)

type identifier struct {
	name  string
	codes []Code
}

var (
	undefinedVariable = []Code{UndefinedVariable, PossiblyUndefinedVariable}
	nonExistentClass  = []Code{NonExistentClass}
	nonExistentMethod = []Code{NonExistentMethod}
	nonExistentProp   = []Code{NonExistentProperty}
	argumentCount     = []Code{TooFewArguments, TooManyArguments}
	argumentType      = []Code{InvalidArgument, PossiblyInvalidArgument}
	returnType        = []Code{InvalidReturnStatement, PossiblyInvalidReturnStatement}
	methodOnNonObject = []Code{NullMethodCall, PossiblyNullMethodCall, InvalidMethodCall}
	readOnNonObject   = []Code{NullPropertyAccess, PossiblyNullPropertyAccess, InvalidPropertyAccess}
	invalidDocblock   = []Code{InvalidDocblock}
)

var phpstanIdentifiers = [...]identifier{
	{idVariableUndefined, undefinedVariable},
	{idClassNotFound, nonExistentClass},
	{idInterfaceNotFound, nonExistentClass},
	{idTraitNotFound, nonExistentClass},
	{idFunctionNotFound, []Code{NonExistentFunction}},
	{idMethodNotFound, nonExistentMethod},
	{idStaticMethodNotFound, nonExistentMethod},
	{idPropertyNotFound, nonExistentProp},
	{idStaticPropertyNotFound, nonExistentProp},
	{idClassConstantNotFound, []Code{NonExistentClassConstant}},
	{idConstantNotFound, []Code{NonExistentConstant}},
	{idArgumentsCount, argumentCount},
	{idArgumentType, argumentType},
	{idReturnType, returnType},
	{idMethodNonObject, methodOnNonObject},
	{idStaticMethodNonObject, methodOnNonObject},
	{idPropertyNonObject, readOnNonObject},
	{idStaticPropertyNonObject, readOnNonObject},
	{idPhpDocParseError, invalidDocblock},
	{idParameterUnresolvableType, invalidDocblock},
	{idReturnUnresolvableType, invalidDocblock},
	{idPropertyUnresolvableType, invalidDocblock},
	{idVarTagUnresolvableType, invalidDocblock},
	{idIgnoreUnmatched, []Code{UnusedPragma}},
}

var identifierCodes = func() map[string]codeSet {
	m := make(map[string]codeSet, len(phpstanIdentifiers))
	for _, id := range phpstanIdentifiers {
		m[id.name] = codes(id.codes...)
	}
	return m
}()

func PHPStanIdentifiers() iter.Seq2[string, []Code] {
	return func(yield func(string, []Code) bool) {
		for _, id := range phpstanIdentifiers {
			if !yield(id.name, id.codes) {
				return
			}
		}
	}
}
