package mockery

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	prefixAlias    = "alias:"
	prefixOverload = "overload:"
	methodsOpen    = "["
	classSeparator = ","
	blank          = " "
)

func (r *resolver) mock(c analyzer.Call) (types.Type, bool) { return r.mocked(c.Arena, c.Args) }

func (r *resolver) namedMock(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) > 1 {
		return r.mocked(c.Arena, c.Args[1:])
	}
	return r.mocked(c.Arena, c.Args)
}

func (r *resolver) mocked(a *types.Arena, args []types.Type) (types.Type, bool) {
	r.parts = append(r.parts[:0], a.Named(classMockInterface, types.Exact))
	for _, arg := range args {
		switch arg.Kind() {
		case types.KindClassStringLit:
			r.appendClass(a, arg.Class())
		case types.KindStringLit:
			r.appendSpec(a, arg.Literal())
		}
	}
	if len(r.parts) == 1 {
		return types.Type{}, false
	}
	return a.Intersection(r.parts...), true
}

func (r *resolver) appendSpec(a *types.Arena, spec string) {
	spec = strings.TrimPrefix(strings.TrimPrefix(spec, prefixAlias), prefixOverload)
	spec, _, _ = strings.Cut(spec, methodsOpen)
	for spec != token.TextNone {
		var name string
		name, spec, _ = strings.Cut(spec, classSeparator)
		r.appendClass(a, strings.Trim(name, blank))
	}
}

func (r *resolver) appendClass(a *types.Arena, name string) {
	if t := extension.Named(r.cb, a, strings.TrimPrefix(name, token.TextNamespaceSeparator)); !t.IsNil() {
		r.parts = append(r.parts, t)
	}
}
