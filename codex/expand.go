package codex

import (
	"strings"

	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	wildcard    = string(rune(token.CharAsterisk))
	maxExpanded = 32
)

func (c *Codebase) Expand(dst *types.Arena, t types.Type) types.Type {
	return c.expand(dst, t, 0)
}

func (c *Codebase) expand(dst *types.Arena, t types.Type, depth int) types.Type {
	if depth > maxExpanded {
		return dst.Import(t)
	}
	return dst.Map(t, func(atom types.Type) (types.Type, bool) {
		out, ok := c.expandAtom(dst, atom, depth)
		if !ok {
			return types.Type{}, false
		}
		return c.expand(dst, out, depth+1), true
	})
}

func (c *Codebase) expandAtom(dst *types.Arena, atom types.Type, depth int) (types.Type, bool) {
	switch atom.Kind() {
	case types.KindAlias:
		return c.alias(atom.Class(), atom.Name())
	case types.KindClassConst:
		return c.classConst(dst, atom.Class(), atom.Name())
	case types.KindOperator:
		return c.operator(dst, atom, depth)
	case types.KindNamed:
		return c.namedConstant(atom)
	}
	return types.Type{}, false
}

func (c *Codebase) namedConstant(atom types.Type) (types.Type, bool) {
	name := atom.Class()
	if atom.Len() > 0 || atom.Late() != types.Exact || !constantShaped(name) {
		return types.Type{}, false
	}
	if _, ok := c.index.Class(name); ok {
		return types.Type{}, false
	}
	k, ok := c.namespacedConstant(name)
	if !ok || k.Type().IsNil() {
		return types.Type{}, false
	}
	return k.Type(), true
}

func (c *Codebase) namespacedConstant(name string) (Constant, bool) {
	if k, ok := c.Constant(name); ok {
		return k, true
	}
	return c.Constant(lexer.LastSegment(name))
}

func constantShaped(name string) bool {
	last := lexer.LastSegment(name)
	upper := false
	for i := range len(last) {
		switch c := last[i]; {
		case token.CharUpperA <= c && c <= token.CharUpperZ:
			upper = true
		case token.CharLowerA <= c && c <= token.CharLowerZ:
			return false
		}
	}
	return upper
}

func (c *Codebase) alias(class, name string) (types.Type, bool) {
	k, ok := c.Class(class)
	if !ok {
		return types.Type{}, false
	}
	for a := range k.Decl().Aliases() {
		if a.Name() == name && !a.Type().IsNil() {
			return a.Type(), true
		}
	}
	return types.Type{}, false
}

func matches(pattern, name string) bool {
	before, after, glob := strings.Cut(pattern, wildcard)
	if !glob {
		return pattern == name
	}
	return len(name) >= len(before)+len(after) && strings.HasPrefix(name, before) && strings.HasSuffix(name, after)
}

func (c *Codebase) classConst(dst *types.Arena, class, pattern string) (types.Type, bool) {
	if class == token.TextNone {
		k, ok := c.namespacedConstant(pattern)
		if !ok || k.Type().IsNil() {
			return types.Type{}, false
		}
		return k.Type(), true
	}
	k, ok := c.Class(class)
	if !ok {
		return types.Type{}, false
	}
	var found []types.Type
	for l := range k.Members() {
		if !matches(pattern, l.Name()) {
			continue
		}
		switch l.Member().Kind() {
		case symbols.Case:
			found = append(found, dst.EnumCase(l.Declaring().Name(), l.Name()))
		case symbols.Constant:
			if t := l.Type(dst); !t.IsNil() {
				found = append(found, t)
			}
		}
	}
	if len(found) == 0 {
		return types.Type{}, false
	}
	return dst.Union(found...), true
}

func (c *Codebase) operator(dst *types.Arena, op types.Type, depth int) (types.Type, bool) {
	if op.Len() != 1 {
		return types.Type{}, false
	}
	arg := c.expand(dst, op.At(0), depth+1)
	var parts []types.Type
	for atom := range arg.Atoms() {
		part, ok := c.project(dst, op.Operator(), atom)
		if !ok {
			return types.Type{}, false
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return types.Type{}, false
	}
	return dst.Union(parts...), true
}

func (c *Codebase) project(dst *types.Arena, op types.Operator, atom types.Type) (types.Type, bool) {
	switch atom.Kind() {
	case types.KindShape:
		var parts []types.Type
		for item := range atom.Elems() {
			parts = append(parts, pick(op, item.Key(), item.Value()))
		}
		if len(parts) == 0 {
			return dst.Never(), true
		}
		return dst.Union(parts...), op == types.KeyOf || op == types.ValueOf
	case types.KindArray, types.KindList:
		key := atom.Key()
		if atom.Kind() == types.KindList {
			key = dst.IntRange(types.Range{HasMin: true})
		}
		return pick(op, key, atom.Value()), op == types.KeyOf || op == types.ValueOf
	case types.KindNamed:
		if op != types.ValueOf {
			return types.Type{}, false
		}
		return c.caseValues(dst, atom.Class())
	}
	return types.Type{}, false
}

func pick(op types.Operator, key, value types.Type) types.Type {
	if op == types.KeyOf {
		return key
	}
	return value
}

func (c *Codebase) caseValues(dst *types.Arena, enum string) (types.Type, bool) {
	k, ok := c.Class(enum)
	if !ok || k.Decl().Kind() != symbols.Enum {
		return types.Type{}, false
	}
	var values []types.Type
	for l := range k.Members() {
		if l.Member().Kind() == symbols.Case && !l.Member().Value().IsNil() {
			values = append(values, l.Member().Value())
		}
	}
	if len(values) == 0 {
		return types.Type{}, false
	}
	return dst.Union(values...), true
}
