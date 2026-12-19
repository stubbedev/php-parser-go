package phpunit

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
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

func (r *resolver) mockReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(ClassTestCase, methodCreateMock, methodCreateConfiguredMock, methodCreatePartialMock,
			methodCreateTestProxy, methodGetMockForAbstractClass, methodCreateMockIntersection), Of: r.doubleOf(classMockObject)},
		{On: extension.Callees(ClassTestCase, methodCreateStub, methodCreateConfiguredStub, methodCreateStubIntersection), Of: r.doubleOf(classStub)},
		{On: extension.Callees(ClassTestCase, methodGetMockBuilder), Of: r.builder},
		{On: extension.Callees(classMockBuilder, methodGetMock, methodGetMockForAbstractClass), Of: r.built},
		{On: extension.Callees(classMockBuilder, token.TextNone), Of: chained},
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
		if double, ok := extension.Instance(r.cb, a, t); ok {
			r.parts = append(r.parts, double)
		}
		return
	}
	for item := range t.Elems() {
		if double, ok := extension.Instance(r.cb, a, item.Value()); ok {
			r.parts = append(r.parts, double)
		}
	}
}

func (r *resolver) builder(c analyzer.Call) (types.Type, bool) {
	double, ok := extension.Instance(r.cb, c.Arena, extension.Arg(c, 0))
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
	if _, ok := builderDouble(c.Receiver); !ok || !extension.IsClass(c.Returns, classMockBuilder) || c.Returns.Len() > 0 {
		return types.Type{}, false
	}
	return c.Receiver, true
}

func builderDouble(t types.Type) (types.Type, bool) {
	if !extension.IsClass(t, classMockBuilder) {
		return types.Type{}, false
	}
	return extension.TypeArg(t)
}
