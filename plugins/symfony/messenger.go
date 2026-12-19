package symfony

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	handleMethod      = "handle"
	lastMethod        = "last"
	allMethod         = "all"
	dispatchMethod    = "dispatch"
	deserializeMethod = "deserialize"
	denormalizeMethod = "denormalize"
	collectionSuffix  = "[]"
)

func (r *resolver) messengerReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Class: classHandleTrait, Name: handleMethod}}, r.handle},
		{[]analyzer.Callee{{Class: classEnvelope, Name: lastMethod}}, r.lastStamp},
		{[]analyzer.Callee{{Class: classEnvelope, Name: allMethod}}, r.allStamps},
		{[]analyzer.Callee{{Class: classEventDispatcher, Name: dispatchMethod}}, dispatched},
		{[]analyzer.Callee{{Class: classSerializer, Name: deserializeMethod}, {Class: classDenormalizer, Name: denormalizeMethod}}, r.deserialized},
		{[]analyzer.Callee{{Class: classCache, Name: getMethod}}, cached},
	}
}

type handled struct {
	handler string
	returns types.Type
}

func (r *resolver) messageTypes() map[string]types.Type {
	seen := map[string]handled{}
	for _, h := range r.app.handlers {
		message, returns, ok := r.handlerOf(h)
		if !ok {
			continue
		}
		key := lowerKey(message)
		handler := lowerKey(h.class + h.method)
		if prior, ok := seen[key]; ok && prior.handler != handler {
			returns = types.Type{}
		}
		seen[key] = handled{handler, returns}
	}
	out := make(map[string]types.Type, len(seen))
	for message, h := range seen {
		out[message] = h.returns
	}
	return out
}

func (r *resolver) handlerOf(h handler) (string, types.Type, bool) {
	k, ok := r.cb.Class(h.class)
	if !ok {
		return token.TextNone, types.Type{}, false
	}
	method := h.method
	if method == token.TextNone {
		method = invokeMethod
	}
	look, ok := k.Method(method)
	if !ok {
		return token.TextNone, types.Type{}, false
	}
	message := h.message
	if message == token.TextNone {
		if look.Member().NumParams() == 0 {
			return token.TextNone, types.Type{}, false
		}
		param := look.ParamType(r.arena, 0)
		if param.Kind() != types.KindNamed {
			return token.TextNone, types.Type{}, false
		}
		message = param.Class()
	}
	returns := look.Type(r.arena)
	if returns.Kind() == types.KindVoid {
		returns = r.arena.Null()
	}
	return message, returns, true
}

func (r *resolver) handle(c analyzer.Call) (types.Type, bool) {
	message := arg(c, 0)
	if message.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(message.Class())
	if !ok {
		return types.Type{}, false
	}
	if t, ok := r.messages[string(r.lowered(k.Name()))]; ok {
		return imported(c, t)
	}
	for a := range k.Ancestors() {
		if t, ok := r.messages[string(r.lowered(a.Name()))]; ok {
			return imported(c, t)
		}
	}
	return types.Type{}, false
}

func (r *resolver) stamp(c analyzer.Call) types.Type {
	class, ok := literal(arg(c, 0))
	if !ok {
		return types.Type{}
	}
	k, ok := r.cb.Class(class)
	if !ok || !k.Extends(classStamp) {
		return types.Type{}
	}
	return c.Arena.Named(k.Name(), types.Exact)
}

func (r *resolver) lastStamp(c analyzer.Call) (types.Type, bool) {
	t := r.stamp(c)
	if t.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.Union(t, c.Arena.Null()), true
}

func (r *resolver) allStamps(c analyzer.Call) (types.Type, bool) {
	t := r.stamp(c)
	if t.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.List(t, types.MaybeEmpty), true
}

func dispatched(c analyzer.Call) (types.Type, bool) {
	event := arg(c, 0)
	if event.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	return event, true
}

func (r *resolver) deserialized(c analyzer.Call) (types.Type, bool) {
	class, ok := literal(arg(c, 1))
	if !ok {
		return types.Type{}, false
	}
	element, many := strings.CutSuffix(class, collectionSuffix)
	k, ok := r.cb.Class(element)
	if !ok {
		return types.Type{}, false
	}
	t := c.Arena.Named(k.Name(), types.Exact)
	if many {
		return c.Arena.Array(c.Arena.ArrayKey(), t, types.MaybeEmpty), true
	}
	return t, true
}

func cached(c analyzer.Call) (types.Type, bool) {
	callback := arg(c, 1)
	if callback.Kind() != types.KindCallable || !callback.HasSignature() || callback.Return().IsNil() {
		return types.Type{}, false
	}
	return callback.Return(), true
}
