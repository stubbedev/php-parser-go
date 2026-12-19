package assert

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	valueArg = 0
	limitArg = 1
)

type check struct {
	name    string
	need    int
	negated bool
	narrow  extension.Narrow
}

type variant struct {
	prefix string
	wrap   func(a *types.Arena, t types.Type) types.Type
}

type library struct {
	class    string
	variants []variant
	checks   []check
}

func (l library) rules() []*extension.Assertion {
	out := make([]*extension.Assertion, 0, len(l.checks)*len(l.variants))
	for _, v := range l.variants {
		for _, c := range l.checks {
			if c.negated && v.wrap != nil {
				continue
			}
			out = append(out, &extension.Assertion{
				On:  []analyzer.Callee{{Class: l.class, Name: v.method(c.name)}},
				Arg: valueArg, Need: c.need, Negated: c.negated, Narrow: v.narrowing(c.narrow),
			})
		}
	}
	return out
}

func (v variant) narrowing(narrow extension.Narrow) extension.Narrow {
	if v.wrap == nil {
		return narrow
	}
	return func(a *types.Arena, args []types.Type) (types.Type, bool) {
		t, ok := narrow(a, args)
		if !ok {
			return types.Type{}, false
		}
		return v.wrap(a, t), true
	}
}

func (v variant) method(name string) string {
	if v.prefix == token.TextNone {
		return name
	}
	return v.prefix + strings.ToUpper(name[:1]) + name[1:]
}

func plain() variant { return variant{prefix: token.TextNone} }

func nullOr(prefix string) variant {
	return variant{prefix: prefix, wrap: func(a *types.Arena, t types.Type) types.Type { return a.Union(t, a.Null()) }}
}

func all(prefix string) variant {
	return variant{prefix: prefix, wrap: func(a *types.Arena, t types.Type) types.Type { return a.Iterable(a.Mixed(types.MixedAny), t) }}
}

func allNullOr(prefix string) variant {
	return variant{prefix: prefix, wrap: func(a *types.Arena, t types.Type) types.Type {
		return a.Iterable(a.Mixed(types.MixedAny), a.Union(t, a.Null()))
	}}
}
