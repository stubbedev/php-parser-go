package symfony

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/types"
)

const getContentMethod = "getContent"

func (r *resolver) httpReturns() []extension.Return {
	return []extension.Return{
		{On: []analyzer.Callee{{Class: classRequest, Name: getContentMethod}}, Of: content},
		{On: []analyzer.Callee{{Class: classInputBag, Name: getMethod}, {Class: classHeaderBag, Name: getMethod}}, Of: withDefault},
	}
}

func content(c analyzer.Call) (types.Type, bool) {
	if extension.Arg(c, 0).Kind() == types.KindTrue {
		return c.Arena.Resource(types.AnyResource), true
	}
	if asResource := extension.Arg(c, 0); asResource.IsNil() || asResource.Kind() == types.KindFalse {
		return c.Arena.String(0), true
	}
	return types.Type{}, false
}

func withDefault(c analyzer.Call) (types.Type, bool) {
	def := extension.Arg(c, 1)
	if def.IsNil() || mayBeNull(def) || c.Returns.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.Union(c.Arena.Map(c.Returns, withoutNull), def), true
}

func withoutNull(atom types.Type) (types.Type, bool) {
	if atom.Kind() == types.KindNull {
		return atom.Arena().Never(), true
	}
	return types.Type{}, false
}

func mayBeNull(t types.Type) bool {
	if !t.IsUnion() {
		return nullable(t)
	}
	for i := range t.Len() {
		if nullable(t.At(i)) {
			return true
		}
	}
	return false
}

func nullable(atom types.Type) bool {
	return atom.Kind() == types.KindNull || atom.Kind() == types.KindMixed
}
