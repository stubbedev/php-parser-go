package analysis

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	authFunction = "auth"
	userMethod   = "user"
	routeMethod  = "route"
	guardMethod  = guardKey
)

func (r *resolver) authReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Name: authFunction}}, r.authHelper},
		{[]analyzer.Callee{{Class: classAuthFactory, Name: guardMethod}, {Class: classAuthFacade, Name: guardMethod}}, r.guard},
		{[]analyzer.Callee{{Class: classGuard, Name: userMethod}, {Class: classAuthFacade, Name: userMethod}}, r.guardUser},
		{[]analyzer.Callee{{Class: classRequest, Name: userMethod}}, r.requestUser},
		{[]analyzer.Callee{{Class: classRequest, Name: routeMethod}}, r.route},
	}
}

func (r *resolver) authHelper(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	return r.namedGuard(c.Arena, c.Args[0])
}

func (r *resolver) guard(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		g, ok := r.app.defaultGuardOf()
		return guardType(c.Arena, g), ok
	}
	return r.namedGuard(c.Arena, c.Args[0])
}

func (r *resolver) namedGuard(dst *types.Arena, name types.Type) (types.Type, bool) {
	if name.Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	g, ok := r.app.guardOf(name.Literal())
	return guardType(dst, g), ok
}

func guardType(dst *types.Arena, g guard) types.Type {
	class := classGuard
	if g.stateful {
		class = classStatefulGuard
	}
	if g.model == token.TextNone {
		return dst.Named(class, types.Exact)
	}
	return dst.Named(class, types.Exact, dst.Named(g.model, types.Exact))
}

func (r *resolver) guardUser(c analyzer.Call) (types.Type, bool) {
	if c.Receiver.Kind() == types.KindNamed && c.Receiver.Len() > 0 && c.Receiver.At(0).Kind() == types.KindNamed {
		return c.Arena.Union(c.Arena.Import(c.Receiver.At(0)), c.Arena.Null()), true
	}
	g, ok := r.app.defaultGuardOf()
	return user(c.Arena, g, ok)
}

func (r *resolver) requestUser(c analyzer.Call) (types.Type, bool) {
	g, ok := r.app.defaultGuardOf()
	if len(c.Args) > 0 && c.Args[0].Kind() == types.KindStringLit {
		g, ok = r.app.guardOf(c.Args[0].Literal())
	}
	return user(c.Arena, g, ok)
}

func user(dst *types.Arena, g guard, ok bool) (types.Type, bool) {
	if !ok || g.model == token.TextNone {
		return types.Type{}, false
	}
	return dst.Union(dst.Named(g.model, types.Exact), dst.Null()), true
}

func (r *resolver) route(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	return c.Arena.Mixed(types.MixedAny), true
}
