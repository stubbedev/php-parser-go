package symfony

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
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

func (r *resolver) messengerReturns() []extension.Return {
	return []extension.Return{
		{On: []analyzer.Callee{{Class: classHandleTrait, Name: handleMethod}}, Of: r.handle},
		{On: []analyzer.Callee{{Class: classEnvelope, Name: lastMethod}}, Of: r.lastStamp},
		{On: []analyzer.Callee{{Class: classEnvelope, Name: allMethod}}, Of: r.allStamps},
		{On: []analyzer.Callee{{Class: classEventDispatcher, Name: dispatchMethod}}, Of: dispatched},
		{On: []analyzer.Callee{{Class: classSerializer, Name: deserializeMethod}, {Class: classDenormalizer, Name: denormalizeMethod}}, Of: r.deserialized},
		{On: []analyzer.Callee{{Class: classCache, Name: getMethod}}, Of: cached},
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
		key := token.ToLowerASCII(message)
		handler := token.ToLowerASCII(h.class + h.method)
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
		method = token.TextInvoke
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
	message := extension.Arg(c, 0)
	if message.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(message.Class())
	if !ok {
		return types.Type{}, false
	}
	t, ok := r.inherited(k, r.messages)
	if !ok {
		return types.Type{}, false
	}
	return extension.Imported(c.Arena, t)
}

func (r *resolver) stamp(c analyzer.Call) types.Type {
	class, ok := textArg(c, 0)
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
	event := extension.Arg(c, 0)
	if event.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	return event, true
}

func (r *resolver) deserialized(c analyzer.Call) (types.Type, bool) {
	class, ok := textArg(c, 1)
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
	callback := extension.Arg(c, 1)
	if callback.Kind() != types.KindCallable || !callback.HasSignature() || callback.Return().IsNil() {
		return types.Type{}, false
	}
	return callback.Return(), true
}
