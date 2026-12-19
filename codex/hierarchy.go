package codex

import (
	"strings"

	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

var filters = [...]types.ClassFilter{
	symbols.Class: types.ClassOnly, symbols.Interface: types.InterfaceOnly, symbols.Trait: types.TraitOnly, symbols.Enum: types.EnumOnly,
}

func (c *Codebase) Extends(class, ancestor string) bool {
	k, ok := c.Class(class)
	return ok && k.Extends(ancestor)
}

func (c *Codebase) Filter(class string) types.ClassFilter {
	k, ok := c.Class(class)
	if !ok {
		return types.AnyClass
	}
	return filters[k.Decl().Kind()]
}

func (c *Codebase) Final(class string) bool {
	k, ok := c.Class(class)
	return ok && (k.Decl().Flags()&symbols.Final != 0 || k.Decl().Kind() == symbols.Enum)
}

func (c *Codebase) Invokable(class string) bool {
	k, ok := c.Class(class)
	if !ok {
		return false
	}
	_, ok = k.Method(token.TextInvoke)
	return ok
}

func (c *Codebase) Variance(class string, i int) types.Variance {
	k, ok := c.Class(class)
	if !ok {
		return types.Invariant
	}
	if t, ok := nth(k.Decl().Templates(), i); ok {
		return t.Variance()
	}
	return types.Invariant
}

func (c *Codebase) Lift(dst *types.Arena, named types.Type, ancestor string) (types.Type, bool) {
	k, ok := c.Class(named.Class())
	if !ok {
		return types.Type{}, false
	}
	if strings.EqualFold(k.Name(), ancestor) {
		return named, true
	}
	args, ok := k.ArgsOf(ancestor)
	if !ok {
		return types.Type{}, false
	}
	given := make([]types.Type, 0, named.Len())
	for arg := range named.Elems() {
		given = append(given, arg)
	}
	bind := binding(k.Decl(), fill(dst, k.Decl(), given))
	lifted := make([]types.Type, len(args))
	for i, arg := range args {
		lifted[i] = dst.Map(arg, bind)
	}
	return dst.Named(ancestor, types.Exact, lifted...), true
}

func (c *Codebase) Property(dst *types.Arena, class, name string) (types.Type, bool) {
	k, ok := c.Class(class)
	if !ok {
		return types.Type{}, false
	}
	p, ok := k.Property(name)
	if !ok || p.Visibility() != symbols.Public {
		return types.Type{}, false
	}
	return p.Type(dst), true
}
