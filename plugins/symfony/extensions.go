package symfony

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type resolver struct {
	cb        *codex.Codebase
	app       *App
	arena     *types.Arena
	services  extension.Memo[types.Type]
	arguments map[string]types.Type
	options   map[string]types.Type
	forms     map[string]types.Type
	messages  map[string]types.Type
	lower     []byte
}

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := &resolver{cb: cb, app: app, arena: types.NewArena(), services: extension.Memo[types.Type]{}}
	r.arguments, r.options = r.inputTypes()
	r.forms = r.formTypes()
	r.messages = r.messageTypes()
	return analyzer.Extensions{
		ReturnTypes: extension.ReturnTypes(r.containerReturns(), r.httpReturns(), r.consoleReturns(), r.formReturns(), r.messengerReturns()),
	}
}

func (r *resolver) lowered(class string) []byte {
	r.lower = token.AppendLowerASCII(r.lower[:0], class)
	return r.lower
}

func (r *resolver) inherited(k codex.Class, in map[string]types.Type) (types.Type, bool) {
	for decl := range extension.Declarations(k) {
		if t, ok := in[string(r.lowered(decl.Name()))]; ok {
			return t, true
		}
	}
	return types.Type{}, false
}

func textArg(c analyzer.Call, i int) (string, bool) { return extension.Text(extension.Arg(c, i)) }

func (r *resolver) intConstant(class, name string) (int64, bool) {
	k, ok := r.cb.Class(class)
	if !ok {
		return 0, false
	}
	look, ok := k.Constant(name)
	if !ok {
		return 0, false
	}
	v := look.Member().Value()
	if v.Kind() != types.KindIntLit {
		return 0, false
	}
	return v.IntValue(), true
}
