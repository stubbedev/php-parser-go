package analyzer

import "iter"

const (
	idVariableUndefined           = "variable.undefined"
	idClassNotFound               = "class.notFound"
	idInterfaceNotFound           = "interface.notFound"
	idTraitNotFound               = "trait.notFound"
	idFunctionNotFound            = "function.notFound"
	idMethodNotFound              = "method.notFound"
	idStaticMethodNotFound        = "staticMethod.notFound"
	idPropertyNotFound            = "property.notFound"
	idStaticPropertyNotFound      = "staticProperty.notFound"
	idClassConstantNotFound       = "classConstant.notFound"
	idConstantNotFound            = "constant.notFound"
	idArgumentsCount              = "arguments.count"
	idArgumentType                = "argument.type"
	idReturnType                  = "return.type"
	idMethodNonObject             = "method.nonObject"
	idStaticMethodNonObject       = "staticMethod.nonObject"
	idPropertyNonObject           = "property.nonObject"
	idStaticPropertyNonObject     = "staticProperty.nonObject"
	idPhpDocParseError            = "phpDoc.parseError"
	idParameterUnresolvableType   = "parameter.unresolvableType"
	idReturnUnresolvableType      = "return.unresolvableType"
	idPropertyUnresolvableType    = "property.unresolvableType"
	idVarTagUnresolvableType      = "varTag.unresolvableType"
	idIgnoreUnmatched             = "ignore.unmatched"
	idReturnMissing               = "return.missing"
	idDeadCodeUnreachable         = "deadCode.unreachable"
	idIfAlwaysTrue                = "if.alwaysTrue"
	idIfAlwaysFalse               = "if.alwaysFalse"
	idElseIfAlwaysTrue            = "elseif.alwaysTrue"
	idElseIfAlwaysFalse           = "elseif.alwaysFalse"
	idTernaryAlwaysTrue           = "ternary.alwaysTrue"
	idTernaryAlwaysFalse          = "ternary.alwaysFalse"
	idBooleanAndAlwaysTrue        = "booleanAnd.alwaysTrue"
	idBooleanAndAlwaysFalse       = "booleanAnd.alwaysFalse"
	idBooleanOrAlwaysTrue         = "booleanOr.alwaysTrue"
	idBooleanOrAlwaysFalse        = "booleanOr.alwaysFalse"
	idBooleanNotAlwaysTrue        = "booleanNot.alwaysTrue"
	idBooleanNotAlwaysFalse       = "booleanNot.alwaysFalse"
	idIdenticalAlwaysTrue         = "identical.alwaysTrue"
	idIdenticalAlwaysFalse        = "identical.alwaysFalse"
	idNotIdenticalAlwaysTrue      = "notIdentical.alwaysTrue"
	idNotIdenticalAlwaysFalse     = "notIdentical.alwaysFalse"
	idInstanceofAlwaysTrue        = "instanceof.alwaysTrue"
	idInstanceofAlwaysFalse       = "instanceof.alwaysFalse"
	idFunctionAlreadyNarrowed     = "function.alreadyNarrowedType"
	idFunctionImpossible          = "function.impossibleType"
	idMethodAlreadyNarrowed       = "method.alreadyNarrowedType"
	idMethodImpossible            = "method.impossibleType"
	idStaticMethodAlreadyNarrowed = "staticMethod.alreadyNarrowedType"
	idStaticMethodImpossible      = "staticMethod.impossibleType"
	idMatchUnhandled              = "match.unhandled"
	idMethodPrivate               = "method.private"
	idMethodProtected             = "method.protected"
	idStaticMethodPrivate         = "staticMethod.private"
	idStaticMethodProtected       = "staticMethod.protected"
	idPropertyPrivate             = "property.private"
	idPropertyProtected           = "property.protected"
	idStaticPropertyPrivate       = "staticProperty.private"
	idStaticPropertyProtected     = "staticProperty.protected"
	idClassConstantPrivate        = "classConstant.private"
	idClassConstantProtected      = "classConstant.protected"
	idStaticMethodNonStatic       = "staticMethod.nonStatic"
	idReadOnlyOutOfClass          = "property.readOnlyAssignOutOfClass"
	idReadOnlyNotInConstructor    = "property.readOnlyAssignNotInConstructor"
	idAssignPropertyType          = "assign.propertyType"
	idNewAbstract                 = "new.abstract"
	idNewInterface                = "new.interface"
	idNewEnum                     = "new.enum"
	idChildParameterType          = "method.childParameterType"
	idChildReturnType             = "method.childReturnType"
	idParentMethodFinal           = "method.parentMethodFinal"
	idExtendsFinalClass           = "class.extendsFinalClass"
	idArgumentUnknown             = "argument.unknown"
	idOffsetNotFound              = "offsetAccess.notFound"
	idOffsetNonAccessible         = "offsetAccess.nonOffsetAccessible"
	idBinaryOpInvalid             = "binaryOp.invalid"
	idEchoNonString               = "echo.nonString"
	idCastString                  = "cast.string"
	idGeneratorValueType          = "generator.valueType"
	idParameterPhpDocType         = "parameter.phpDocType"
	idReturnPhpDocType            = "return.phpDocType"
	idMissingGenerics             = "missingType.generics"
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

var phpstanIdentifiers = []identifier{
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
	{idReturnMissing, []Code{MissingReturnStatement}},
	{idDeadCodeUnreachable, []Code{UnreachableCode}},
	{idIfAlwaysTrue, []Code{RedundantCondition}},
	{idIfAlwaysFalse, []Code{ImpossibleCondition}},
	{idElseIfAlwaysTrue, []Code{RedundantCondition}},
	{idElseIfAlwaysFalse, []Code{ImpossibleCondition}},
	{idTernaryAlwaysTrue, []Code{RedundantCondition}},
	{idTernaryAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanAndAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanNotAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanNotAlwaysFalse, []Code{ImpossibleCondition}},
	{idIdenticalAlwaysTrue, []Code{RedundantCondition}},
	{idIdenticalAlwaysFalse, []Code{ImpossibleCondition}},
	{idNotIdenticalAlwaysTrue, []Code{RedundantCondition}},
	{idNotIdenticalAlwaysFalse, []Code{ImpossibleCondition}},
	{idInstanceofAlwaysTrue, []Code{RedundantCondition}},
	{idInstanceofAlwaysFalse, []Code{ImpossibleCondition}},
	{idFunctionAlreadyNarrowed, []Code{RedundantCondition}},
	{idFunctionImpossible, []Code{ImpossibleCondition}},
	{idMethodAlreadyNarrowed, []Code{RedundantCondition}},
	{idMethodImpossible, []Code{ImpossibleCondition}},
	{idStaticMethodAlreadyNarrowed, []Code{RedundantCondition}},
	{idStaticMethodImpossible, []Code{ImpossibleCondition}},
	{idMatchUnhandled, []Code{MatchNotExhaustive}},
	{idMethodPrivate, []Code{InaccessibleMethod}},
	{idMethodProtected, []Code{InaccessibleMethod}},
	{idStaticMethodPrivate, []Code{InaccessibleMethod}},
	{idStaticMethodProtected, []Code{InaccessibleMethod}},
	{idPropertyPrivate, []Code{InaccessibleProperty}},
	{idPropertyProtected, []Code{InaccessibleProperty}},
	{idStaticPropertyPrivate, []Code{InaccessibleProperty}},
	{idStaticPropertyProtected, []Code{InaccessibleProperty}},
	{idClassConstantPrivate, []Code{InaccessibleClassConstant}},
	{idClassConstantProtected, []Code{InaccessibleClassConstant}},
	{idStaticMethodNonStatic, []Code{StaticCallToInstanceMethod}},
	{idReadOnlyOutOfClass, []Code{ReadonlyPropertyWrite}},
	{idReadOnlyNotInConstructor, []Code{ReadonlyPropertyWrite}},
	{idAssignPropertyType, []Code{InvalidPropertyAssignmentValue, PossiblyInvalidPropertyAssignmentValue}},
	{idNewAbstract, []Code{AbstractInstantiation}},
	{idNewInterface, []Code{InterfaceInstantiation}},
	{idNewEnum, []Code{EnumInstantiation}},
	{idChildParameterType, []Code{IncompatibleParameterType}},
	{idChildReturnType, []Code{IncompatibleReturnType}},
	{idParentMethodFinal, []Code{OverrideFinalMethod}},
	{idExtendsFinalClass, []Code{ExtendFinalClass}},
	{idArgumentUnknown, []Code{InvalidNamedArgument}},
	{idOffsetNotFound, []Code{UndefinedArrayIndex, PossiblyUndefinedArrayIndex}},
	{idOffsetNonAccessible, []Code{InvalidArrayAccess}},
	{idBinaryOpInvalid, []Code{InvalidOperand}},
	{idEchoNonString, []Code{ArrayToStringConversion}},
	{idCastString, []Code{ArrayToStringConversion}},
	{idGeneratorValueType, []Code{InvalidYield}},
	{idParameterPhpDocType, []Code{MismatchingDocblockParamType}},
	{idReturnPhpDocType, []Code{MismatchingDocblockReturnType}},
	{idMissingGenerics, []Code{MissingTemplateParameter}},
}

var identifierCodes = func() map[string]codeSet {
	m := make(map[string]codeSet, len(phpstanIdentifiers))
	for _, id := range phpstanIdentifiers {
		m[id.name] = m[id.name].union(codes(id.codes...))
	}
	return m
}()

func addIdentifier(id identifier) {
	phpstanIdentifiers = append(phpstanIdentifiers, id)
	identifierCodes[id.name] = identifierCodes[id.name].union(codes(id.codes...))
}

func PHPStanIdentifiers() iter.Seq2[string, []Code] {
	return func(yield func(string, []Code) bool) {
		for _, id := range phpstanIdentifiers {
			if !yield(id.name, id.codes) {
				return
			}
		}
	}
}
