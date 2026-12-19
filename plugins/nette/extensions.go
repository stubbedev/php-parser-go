package nette

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodGetService   = "getService"
	methodGetByName    = "getByName"
	methodGetComponent = "getComponent"
	methodOffsetGet    = "offsetGet"
	methodFalseToNull  = "falseToNull"
	componentFactory   = "createComponent"
	componentPath      = "-"
	throwArg           = 1
	inlineAtoms        = 8
)

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

type resolver struct {
	cb  *codex.Codebase
	app *App
}

func Extensions(cb *codex.Codebase, app *App) analyzer.Extensions {
	r := resolver{cb: cb, app: app}
	return analyzer.Extensions{
		ReturnTypes: []analyzer.ReturnTypeExtension{
			returnExtension{[]analyzer.Callee{{Class: classContainer, Name: methodGetService}, {Class: classContainer, Name: methodGetByName}}, r.service},
			returnExtension{[]analyzer.Callee{{Class: classComponents, Name: methodGetComponent}, {Class: classComponents, Name: methodOffsetGet}}, r.component},
			returnExtension{[]analyzer.Callee{{Class: classHelpers, Name: methodFalseToNull}}, falseToNull},
		},
		Specifiers: []analyzer.TypeSpecifyingExtension{validation{r}},
		Methods:    []analyzer.MethodsExtension{r},
		Properties: []analyzer.PropertiesExtension{r},
	}
}

func literal(t types.Type) (string, bool) {
	if t.Kind() != types.KindStringLit && t.Kind() != types.KindClassStringLit {
		return token.TextNone, false
	}
	return t.Literal(), true
}

func (r resolver) service(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	name, ok := literal(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	s, ok := r.app.services[name]
	if !ok {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(s.class)
	if !ok {
		return types.Type{}, false
	}
	if s.method == token.TextNone {
		return c.Arena.Named(k.Name(), types.Exact), true
	}
	look, ok := k.Method(s.method)
	if !ok {
		return types.Type{}, false
	}
	t := look.Type(c.Arena)
	return t, !t.IsNil()
}

func (r resolver) component(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit || c.Receiver.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	t, ok := r.child(c.Arena, c.Receiver, c.Args[0].Literal())
	if !ok {
		return types.Type{}, false
	}
	if strings.EqualFold(c.Callee.Name, methodGetComponent) && len(c.Args) > throwArg && c.Args[throwArg].Kind() != types.KindTrue {
		t = c.Arena.Union(t, c.Arena.Null())
	}
	return t, true
}

func (r resolver) child(dst *types.Arena, owner types.Type, path string) (types.Type, bool) {
	for rest, more := path, true; more; {
		var name string
		name, rest, more = strings.Cut(rest, componentPath)
		if owner.Kind() != types.KindNamed {
			return types.Type{}, false
		}
		k, ok := r.cb.Class(owner.Class())
		if !ok {
			return types.Type{}, false
		}
		look, ok := k.Method(componentFactory + name)
		if !ok {
			if k.Extends(classFormContainer) {
				return dst.Named(classBaseControl, types.Exact), true
			}
			return types.Type{}, false
		}
		owner = look.Type(dst)
	}
	return owner, !owner.IsNil()
}

func falseToNull(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].IsNil() {
		return types.Type{}, false
	}
	dst := c.Arena
	var buf [inlineAtoms]types.Type
	parts := buf[:0]
	falsy := false
	for i := range c.Args[0].NumAtoms() {
		switch atom := c.Args[0].Atom(i); atom.Kind() {
		case types.KindFalse:
			falsy = true
		case types.KindBool:
			falsy = true
			parts = append(parts, dst.True())
		default:
			parts = append(parts, dst.Import(atom))
		}
	}
	if !falsy {
		return dst.Import(c.Args[0]), true
	}
	return dst.Union(append(parts, dst.Null())...), true
}
