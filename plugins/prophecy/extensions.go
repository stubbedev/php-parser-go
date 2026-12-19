package prophecy

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classObjectProphecy = `Prophecy\Prophecy\ObjectProphecy`
	classMethodProphecy = `Prophecy\Prophecy\MethodProphecy`
	classProphet        = `Prophecy\Prophet`
	classProphecyTrait  = `Prophecy\PhpUnit\ProphecyTrait`
	classTestCase       = `PHPUnit\Framework\TestCase`

	methodProphesize    = "prophesize"
	methodReveal        = "reveal"
	methodWillImplement = "willImplement"
	methodWillExtend    = "willExtend"
	extraArguments      = "arguments"
)

type resolver struct {
	cb     *codex.Codebase
	method types.Type
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	a := types.NewArena()
	r := &resolver{cb: cb, method: a.Callable(types.CallableSpec{
		Form: types.Closure, Signature: true,
		Params: []types.Type{a.Param(types.ParamSpec{Type: a.Mixed(types.MixedAny), Name: extraArguments, Variadic: true, Optional: true})},
		Return: a.Named(classMethodProphecy, types.Exact),
	})}
	return analyzer.Extensions{
		ReturnTypes: []analyzer.ReturnTypeExtension{
			returnExtension{[]analyzer.Callee{
				{Class: classProphecyTrait, Name: methodProphesize},
				{Class: classProphet, Name: methodProphesize},
				{Class: classTestCase, Name: methodProphesize},
			}, r.prophesize},
			returnExtension{[]analyzer.Callee{{Class: classObjectProphecy, Name: methodReveal}}, reveal},
			returnExtension{[]analyzer.Callee{
				{Class: classObjectProphecy, Name: methodWillImplement}, {Class: classObjectProphecy, Name: methodWillExtend},
			}, r.widen},
		},
		Methods: []analyzer.MethodsExtension{r},
	}
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classObjectProphecy) {
		return types.Type{}, false
	}
	return dst.Import(r.method), true
}

func (r *resolver) prophesize(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	t, ok := r.instance(c.Arena, c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(classObjectProphecy, types.Exact, t), true
}

func reveal(c analyzer.Call) (types.Type, bool) { return prophesied(c.Receiver) }

func (r *resolver) widen(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	added, ok := r.instance(c.Arena, c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	if t, ok := prophesied(c.Receiver); ok {
		added = c.Arena.Intersection(t, added)
	}
	return c.Arena.Named(classObjectProphecy, types.Exact, added), true
}

func prophesied(t types.Type) (types.Type, bool) {
	if t.Kind() != types.KindNamed || t.Len() == 0 || !strings.EqualFold(t.Class(), classObjectProphecy) {
		return types.Type{}, false
	}
	return t.At(0), true
}

func (r *resolver) instance(a *types.Arena, t types.Type) (types.Type, bool) {
	switch t.Kind() {
	case types.KindClassStringLit:
		return a.Named(t.Class(), types.Exact), true
	case types.KindClassString:
		if of := t.Of(); !of.IsNil() {
			return of, true
		}
	case types.KindStringLit:
		if k, ok := r.cb.Class(t.Literal()); ok {
			return a.Named(k.Name(), types.Exact), true
		}
	}
	return types.Type{}, false
}
