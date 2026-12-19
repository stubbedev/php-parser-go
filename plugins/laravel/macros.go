package laravel

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/types"
)

const macroClosureArg = 1

type macroThis struct{ r *resolver }

func (macroThis) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: classMacroable, Name: macroMethod}, {Class: discovery.ClassFacade, Name: macroMethod}}
}

func (m macroThis) ClosureThis(c analyzer.Call, arg int) (types.Type, bool) {
	if arg != macroClosureArg {
		return types.Type{}, false
	}
	if target, ok := m.r.cb.Class(m.r.app.facades[c.Callee.Class]); ok {
		return c.Arena.Named(target.Name(), types.Exact), true
	}
	if c.Receiver.IsNil() {
		return c.Arena.Named(c.Callee.Class, types.Exact), true
	}
	return c.Receiver, true
}
