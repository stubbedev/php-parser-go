package prophecy

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/plugins/phpunit"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classObjectProphecy = `Prophecy\Prophecy\ObjectProphecy`
	classMethodProphecy = `Prophecy\Prophecy\MethodProphecy`
	classProphet        = `Prophecy\Prophet`
	classProphecyTrait  = `Prophecy\PhpUnit\ProphecyTrait`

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

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	a := types.NewArena()
	r := &resolver{cb: cb, method: extension.Variadic(a, extraArguments, a.Named(classMethodProphecy, types.Exact))}
	return analyzer.Extensions{
		ReturnTypes: extension.ReturnTypes([]extension.Return{
			{On: []analyzer.Callee{
				{Class: classProphecyTrait, Name: methodProphesize},
				{Class: classProphet, Name: methodProphesize},
				{Class: phpunit.ClassTestCase, Name: methodProphesize},
			}, Of: r.prophesize},
			{On: extension.Callees(classObjectProphecy, methodReveal), Of: reveal},
			{On: extension.Callees(classObjectProphecy, methodWillImplement, methodWillExtend), Of: r.widen},
		}),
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
	t, ok := extension.Instance(r.cb, c.Arena, extension.Arg(c, 0))
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(classObjectProphecy, types.Exact, t), true
}

func reveal(c analyzer.Call) (types.Type, bool) { return prophesied(c.Receiver) }

func (r *resolver) widen(c analyzer.Call) (types.Type, bool) {
	added, ok := extension.Instance(r.cb, c.Arena, extension.Arg(c, 0))
	if !ok {
		return types.Type{}, false
	}
	if t, ok := prophesied(c.Receiver); ok {
		added = c.Arena.Intersection(t, added)
	}
	return c.Arena.Named(classObjectProphecy, types.Exact, added), true
}

func prophesied(t types.Type) (types.Type, bool) {
	if !extension.IsClass(t, classObjectProphecy) {
		return types.Type{}, false
	}
	return extension.TypeArg(t)
}
