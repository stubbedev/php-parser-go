package difftest

import (
	"slices"

	"github.com/stubbedev/php-parser-go/analyzer"
)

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
)

type mapping struct {
	identifier string
	codes      []analyzer.Code
}

var (
	undefinedVariable = []analyzer.Code{analyzer.UndefinedVariable, analyzer.PossiblyUndefinedVariable}
	nonExistentClass  = []analyzer.Code{analyzer.NonExistentClass}
	argumentCount     = []analyzer.Code{analyzer.TooFewArguments, analyzer.TooManyArguments}
	argumentType      = []analyzer.Code{analyzer.InvalidArgument, analyzer.PossiblyInvalidArgument}
	returnType        = []analyzer.Code{analyzer.InvalidReturnStatement, analyzer.PossiblyInvalidReturnStatement}
	methodOnNonObject = []analyzer.Code{analyzer.NullMethodCall, analyzer.PossiblyNullMethodCall, analyzer.InvalidMethodCall}
	readOnNonObject   = []analyzer.Code{analyzer.NullPropertyAccess, analyzer.PossiblyNullPropertyAccess, analyzer.InvalidPropertyAccess}
	invalidDocblock   = []analyzer.Code{analyzer.InvalidDocblock}
)

var mappings = []mapping{
	{idVariableUndefined, undefinedVariable},
	{idClassNotFound, nonExistentClass},
	{idInterfaceNotFound, nonExistentClass},
	{idTraitNotFound, nonExistentClass},
	{idFunctionNotFound, []analyzer.Code{analyzer.NonExistentFunction}},
	{idMethodNotFound, []analyzer.Code{analyzer.NonExistentMethod}},
	{idStaticMethodNotFound, []analyzer.Code{analyzer.NonExistentMethod}},
	{idPropertyNotFound, []analyzer.Code{analyzer.NonExistentProperty}},
	{idStaticPropertyNotFound, []analyzer.Code{analyzer.NonExistentProperty}},
	{idClassConstantNotFound, []analyzer.Code{analyzer.NonExistentClassConstant}},
	{idConstantNotFound, []analyzer.Code{analyzer.NonExistentConstant}},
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
}

var codesByIdentifier = func() map[string][]analyzer.Code {
	m := make(map[string][]analyzer.Code, len(mappings))
	for _, e := range mappings {
		m[e.identifier] = e.codes
	}
	return m
}()

var mappedCodes = func() []analyzer.Code {
	var codes []analyzer.Code
	for _, e := range mappings {
		codes = append(codes, e.codes...)
	}
	slices.Sort(codes)
	return slices.Compact(codes)
}()
