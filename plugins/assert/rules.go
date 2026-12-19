package assert

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	valueArg = 0
	limitArg = 1
)

type narrowing func(a *types.Arena, args []types.Type) (types.Type, bool)

type check struct {
	name    string
	need    int
	negated bool
	narrow  narrowing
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

type rule struct {
	callees []analyzer.Callee
	check   check
	wrap    func(a *types.Arena, t types.Type) types.Type
	out     [1]analyzer.Narrowing
}

func (r *rule) Callees() []analyzer.Callee { return r.callees }

func (r *rule) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.Asserts || len(c.Args) <= r.check.need {
		return nil
	}
	t, ok := r.check.narrow(c.Arena, c.Args)
	if !ok {
		return nil
	}
	if r.wrap != nil {
		t = r.wrap(c.Arena, t)
	}
	r.out[0] = analyzer.Narrowing{Arg: valueArg, Type: t, Negated: r.check.negated}
	return r.out[:]
}

func (l library) rules() []*rule {
	out := make([]*rule, 0, len(l.checks)*len(l.variants))
	for _, v := range l.variants {
		for _, c := range l.checks {
			if c.negated && v.wrap != nil {
				continue
			}
			out = append(out, &rule{callees: []analyzer.Callee{{Class: l.class, Name: v.method(c.name)}}, check: c, wrap: v.wrap})
		}
	}
	return out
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
