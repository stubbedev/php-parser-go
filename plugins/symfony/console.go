package symfony

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	getArgumentMethod = "getArgument"
	getOptionMethod   = "getOption"
	flagRequired      = "REQUIRED"
	flagOptional      = "OPTIONAL"
	flagIsArray       = "IS_ARRAY"
	flagValueNone     = "VALUE_NONE"
	flagValueRequired = "VALUE_REQUIRED"
	flagValueOptional = "VALUE_OPTIONAL"
	flagValueIsArray  = "VALUE_IS_ARRAY"
	flagNegatable     = "VALUE_NEGATABLE"
)

var implicitModes = [...]string{argumentInput: flagOptional, optionInput: flagValueNone}

func (r *resolver) consoleReturns() []extension.Return {
	return []extension.Return{
		{On: []analyzer.Callee{{Class: classInput, Name: getArgumentMethod}}, Of: func(c analyzer.Call) (types.Type, bool) { return lookup(c, r.arguments) }},
		{On: []analyzer.Callee{{Class: classInput, Name: getOptionMethod}}, Of: func(c analyzer.Call) (types.Type, bool) { return lookup(c, r.options) }},
	}
}

func lookup(c analyzer.Call, defined map[string]types.Type) (types.Type, bool) {
	name, ok := textArg(c, 0)
	if !ok {
		return types.Type{}, false
	}
	return extension.Imported(c.Arena, defined[name])
}

func (r *resolver) inputTypes() (arguments, options map[string]types.Type) {
	defined := [...]map[string]types.Type{argumentInput: {}, optionInput: {}}
	add := func(in input) {
		t := r.inputType(in)
		seen, ok := defined[in.kind][in.name]
		if ok && !types.Equal(seen, t) {
			t = types.Type{}
		}
		defined[in.kind][in.name] = t
	}
	for _, in := range r.app.defaults {
		add(in)
	}
	for _, cmd := range r.app.commands {
		if k, ok := r.cb.Class(cmd.class); cmd.attributed || ok && k.Extends(classCommand) {
			for _, in := range cmd.inputs {
				add(in)
			}
		}
	}
	return defined[argumentInput], defined[optionInput]
}

type flags struct {
	r     *resolver
	class string
	bits  int64
}

func (r *resolver) modeOf(in input) (flags, bool) {
	f := flags{r: r, class: inputShapes[in.kind].class, bits: in.mode.bits}
	names := in.mode.flags
	if !in.mode.given {
		names = implicitModes[in.kind : in.kind+1]
	}
	for _, name := range names {
		v, ok := r.intConstant(f.class, name)
		if !ok {
			return f, false
		}
		f.bits |= v
	}
	return f, true
}

func (f flags) has(name string) bool {
	v, ok := f.r.intConstant(f.class, name)
	return ok && f.bits&v != 0
}

func (r *resolver) inputType(in input) types.Type {
	f, ok := r.modeOf(in)
	if !ok || in.value.IsNil() {
		return types.Type{}
	}
	value := r.arena.Import(in.value)
	if in.kind == argumentInput {
		return r.argumentType(f, value)
	}
	return r.optionType(f, value)
}

func (r *resolver) argumentType(f flags, value types.Type) types.Type {
	dst := r.arena
	required := f.has(flagRequired)
	if f.has(flagIsArray) {
		t := dst.List(dst.String(0), types.MaybeEmpty)
		if required || value.Kind() == types.KindNull || emptyArray(value) {
			return t
		}
		return dst.Union(t, value)
	}
	if required {
		return dst.String(0)
	}
	return dst.Union(dst.String(0), value)
}

func (r *resolver) optionType(f flags, value types.Type) types.Type {
	dst := r.arena
	if !f.has(flagValueRequired) && !f.has(flagValueOptional) {
		if f.has(flagNegatable) {
			return dst.Union(dst.Bool(), dst.Null())
		}
		return dst.Bool()
	}
	array := f.has(flagValueIsArray)
	t := dst.Union(dst.String(0), dst.Null())
	if f.has(flagValueRequired) && (array || value.Kind() != types.KindNull) {
		t = dst.String(0)
	}
	if !array {
		return dst.Union(t, value)
	}
	if f.has(flagValueOptional) {
		return dst.List(t, types.MaybeEmpty)
	}
	return dst.List(dst.String(0), types.MaybeEmpty)
}

func emptyArray(t types.Type) bool { return t.Kind() == types.KindShape && t.Len() == 0 }
