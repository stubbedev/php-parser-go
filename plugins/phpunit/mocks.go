package phpunit

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodCreateMock              = "createMock"
	methodCreateConfiguredMock    = "createConfiguredMock"
	methodCreatePartialMock       = "createPartialMock"
	methodCreateTestProxy         = "createTestProxy"
	methodGetMockForAbstractClass = "getMockForAbstractClass"
	methodCreateMockIntersection  = "createMockForIntersectionOfInterfaces"
	methodCreateStub              = "createStub"
	methodCreateConfiguredStub    = "createConfiguredStub"
	methodCreateStubIntersection  = "createStubForIntersectionOfInterfaces"
	methodGetMockBuilder          = "getMockBuilder"
	methodGetMock                 = "getMock"
)

func callees(class string, names ...string) []analyzer.Callee {
	out := make([]analyzer.Callee, len(names))
	for i, name := range names {
		out[i] = analyzer.Callee{Class: class, Name: name}
	}
	return out
}

func (r *resolver) mockReturns() []analyzer.ReturnTypeExtension {
	return []analyzer.ReturnTypeExtension{
		returnExtension{callees(classTestCase, methodCreateMock, methodCreateConfiguredMock, methodCreatePartialMock,
			methodCreateTestProxy, methodGetMockForAbstractClass, methodCreateMockIntersection), r.doubleOf(classMockObject)},
		returnExtension{callees(classTestCase, methodCreateStub, methodCreateConfiguredStub, methodCreateStubIntersection), r.doubleOf(classStub)},
		returnExtension{callees(classTestCase, methodGetMockBuilder), r.builder},
		returnExtension{callees(classMockBuilder, methodGetMock, methodGetMockForAbstractClass), r.built},
		returnExtension{callees(classMockBuilder, token.TextNone), chained},
	}
}

func (r *resolver) doubleOf(kind string) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		if len(c.Args) == 0 {
			return types.Type{}, false
		}
		r.parts = append(r.parts[:0], c.Arena.Named(kind, types.Exact))
		r.appendDoubled(c.Arena, c.Args[0])
		if len(r.parts) == 1 {
			return types.Type{}, false
		}
		return c.Arena.Intersection(r.parts...), true
	}
}

func (r *resolver) appendDoubled(a *types.Arena, t types.Type) {
	if t.Kind() != types.KindShape {
		if double, ok := r.instance(a, t); ok {
			r.parts = append(r.parts, double)
		}
		return
	}
	for item := range t.Elems() {
		if double, ok := r.instance(a, item.Value()); ok {
			r.parts = append(r.parts, double)
		}
	}
}

func (r *resolver) builder(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	double, ok := r.instance(c.Arena, c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(classMockBuilder, types.Exact, double), true
}

func (r *resolver) built(c analyzer.Call) (types.Type, bool) {
	double, ok := builderDouble(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Intersection(c.Arena.Named(classMockObject, types.Exact), double), true
}

func chained(c analyzer.Call) (types.Type, bool) {
	if _, ok := builderDouble(c.Receiver); !ok || !isBuilder(c.Returns) || c.Returns.Len() > 0 {
		return types.Type{}, false
	}
	return c.Receiver, true
}

func builderDouble(t types.Type) (types.Type, bool) {
	if !isBuilder(t) || t.Len() == 0 {
		return types.Type{}, false
	}
	return t.At(0), true
}

func isBuilder(t types.Type) bool {
	return t.Kind() == types.KindNamed && strings.EqualFold(t.Class(), classMockBuilder)
}
