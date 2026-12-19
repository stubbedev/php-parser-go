package extension

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/types"
)

type Return struct {
	On []analyzer.Callee
	Of func(c analyzer.Call) (types.Type, bool)
}

func (r Return) Callees() []analyzer.Callee { return r.On }

func (r Return) ReturnType(c analyzer.Call) (types.Type, bool) { return r.Of(c) }

func ReturnTypes(groups ...[]Return) []analyzer.ReturnTypeExtension {
	n := 0
	for _, g := range groups {
		n += len(g)
	}
	out := make([]analyzer.ReturnTypeExtension, 0, n)
	for _, g := range groups {
		for _, r := range g {
			out = append(out, r)
		}
	}
	return out
}

func Callees(class string, names ...string) []analyzer.Callee {
	out := make([]analyzer.Callee, len(names))
	for i, name := range names {
		out[i] = analyzer.Callee{Class: class, Name: name}
	}
	return out
}
