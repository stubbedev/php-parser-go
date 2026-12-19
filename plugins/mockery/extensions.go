package mockery

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodMock          = "mock"
	methodSpy           = "spy"
	methodNamedMock     = "namedMock"
	methodPartialMock   = "partialMock"
	methodShouldReceive = "shouldReceive"
	methodShouldNot     = "shouldNotReceive"
	methodAllows        = "allows"
	methodExpects       = "expects"
	methodMakePartial   = "makePartial"
	methodIgnoreMissing = "shouldIgnoreMissing"
	methodDeferMissing  = "shouldDeferMissing"
	methodProtected     = "shouldAllowMockingProtectedMethods"
	methodByDefault     = "byDefault"
	extraArguments      = "args"
)

type resolver struct {
	cb      *codex.Codebase
	arena   *types.Arena
	message types.Type
	parts   []types.Type
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	r := &resolver{cb: cb, arena: types.NewArena()}
	r.message = r.arena.Callable(types.CallableSpec{
		Form: types.Closure, Signature: true,
		Params: []types.Type{r.arena.Param(types.ParamSpec{Type: r.arena.Mixed(types.MixedAny), Name: extraArguments, Variadic: true, Optional: true})},
		Return: r.arena.Named(classExpectation, types.Exact),
	})
	return analyzer.Extensions{
		ReturnTypes: []analyzer.ReturnTypeExtension{
			returnExtension{[]analyzer.Callee{
				{Class: classMockery, Name: methodMock},
				{Class: classMockery, Name: methodSpy},
				{Name: methodMock},
				{Name: methodSpy},
				{Class: classContainerConcern, Name: methodMock},
				{Class: classContainerConcern, Name: methodPartialMock},
				{Class: classContainerConcern, Name: methodSpy},
			}, r.mock},
			returnExtension{[]analyzer.Callee{{Class: classMockery, Name: methodNamedMock}, {Name: methodNamedMock}}, r.namedMock},
			returnExtension{[]analyzer.Callee{
				{Class: classLegacyMock, Name: methodShouldReceive}, {Class: classLegacyMock, Name: methodShouldNot},
			}, expectationOr(classHigherOrder)},
			returnExtension{[]analyzer.Callee{{Class: classMockInterface, Name: methodAllows}}, expectationOr(classHigherOrder)},
			returnExtension{[]analyzer.Callee{{Class: classMockInterface, Name: methodExpects}}, expectationOr(classExpectsHigher)},
			returnExtension{[]analyzer.Callee{
				{Class: classLegacyMock, Name: methodMakePartial},
				{Class: classLegacyMock, Name: methodIgnoreMissing},
				{Class: classLegacyMock, Name: methodDeferMissing},
				{Class: classLegacyMock, Name: methodProtected},
				{Class: classLegacyMock, Name: methodByDefault},
			}, receiver},
		},
		Methods: []analyzer.MethodsExtension{r},
	}
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classHigherOrder) {
		return types.Type{}, false
	}
	return dst.Import(r.message), true
}

func expectationOr(higher string) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return c.Arena.Named(higher, types.Exact), true
		}
		return c.Arena.Named(classExpectation, types.Exact), true
	}
}

func receiver(c analyzer.Call) (types.Type, bool) { return c.Receiver, !c.Receiver.IsNil() }
