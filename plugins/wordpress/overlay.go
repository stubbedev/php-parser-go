package wordpress

import (
	"fmt"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/plugins/wordpress/internal/stubfile"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type owned struct {
	class  string
	member codex.Member
}

type overlay struct {
	functions map[string]codex.Member
	methods   map[string][]owned
	returns   []analyzer.Callee
	asserts   []analyzer.Callee
}

func (o *overlay) add(class string, m codex.Member) {
	c := analyzer.Callee{Class: class, Name: m.Name()}
	o.returns = append(o.returns, c)
	if m.NumAssertions() > 0 {
		o.asserts = append(o.asserts, c)
	}
}

var overlays = sync.OnceValue(func() *overlay {
	src := mustEmbedded(stubfile.Overlay)
	o := &overlay{functions: map[string]codex.Member{}, methods: map[string][]owned{}}
	err := parser.Inspect(src, builtins.Syntax, func(tree *ast.File) {
		f := codex.Scan(tree, src, names.Resolve(tree, src))
		for fn := range f.Functions() {
			o.functions[string(token.AppendLowerASCII(nil, fn.Name()))] = fn
			o.add(token.TextNone, fn)
		}
		for k := range f.Classes() {
			for m := range k.Members() {
				key := string(token.AppendLowerASCII(nil, m.Name()))
				o.methods[key] = append(o.methods[key], owned{k.Name(), m})
				o.add(k.Name(), m)
			}
		}
	})
	if err != nil {
		panic(fmt.Errorf(errEmbedded, stubfile.Overlay, err))
	}
	return o
})

type refined struct {
	o        *overlay
	cb       *codex.Codebase
	check    *types.Checker
	arena    *types.Arena
	defaults map[param]types.Type
	lower    []byte
}

func newRefined(cb *codex.Codebase) *refined {
	return &refined{o: overlays(), cb: cb, check: types.NewChecker(cb), arena: types.NewArena(), defaults: map[param]types.Type{}}
}

func (r *refined) Callees() []analyzer.Callee { return r.o.returns }

func (r *refined) member(c analyzer.Call) (codex.Member, bool) {
	r.lower = token.AppendLowerASCII(r.lower[:0], c.Callee.Name)
	if c.Kind == analyzer.FunctionCall {
		m, ok := r.o.functions[string(r.lower)]
		return m, ok
	}
	for _, m := range r.o.methods[string(r.lower)] {
		if r.cb.Extends(c.Callee.Class, m.class) {
			return m.member, true
		}
	}
	return codex.Member{}, false
}

func (r *refined) ReturnType(c analyzer.Call) (types.Type, bool) {
	m, ok := r.member(c)
	if !ok {
		return types.Type{}, false
	}
	t := m.Type()
	if t.IsNil() || types.HasTemplate(t) {
		return types.Type{}, false
	}
	return r.resolve(c, m, t), true
}

type branch uint8

const (
	thenBranch branch = 1 << iota
	elseBranch
)

func (r *refined) resolve(c analyzer.Call, m codex.Member, t types.Type) types.Type {
	a := c.Arena
	return a.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindConditional {
			return types.Type{}, false
		}
		then, otherwise := atom.Then(), atom.Else()
		if atom.Negated() {
			then, otherwise = otherwise, then
		}
		switch r.decide(c, m, atom) {
		case thenBranch:
			return r.resolve(c, m, then), true
		case elseBranch:
			return r.resolve(c, m, otherwise), true
		}
		return a.Union(r.resolve(c, m, then), r.resolve(c, m, otherwise)), true
	})
}

func (r *refined) decide(c analyzer.Call, m codex.Member, conditional types.Type) branch {
	subject := conditional.Subject()
	if subject.Kind() == types.KindParamRef {
		subject = r.argument(c, m, subject.Name())
	}
	target := conditional.Target()
	switch {
	case subject.IsNil() || subject.Kind() == types.KindMixed || subject.Kind() == types.KindTemplate:
		return thenBranch | elseBranch
	case r.check.Contains(target, subject):
		return thenBranch
	}
	for atom := range subject.Atoms() {
		if r.check.Contains(target, atom) {
			return thenBranch | elseBranch
		}
	}
	return elseBranch
}

type param struct {
	member codex.Member
	index  int
}

func (r *refined) argument(c analyzer.Call, m codex.Member, name string) types.Type {
	i, ok := paramIndex(m, name)
	switch {
	case !ok:
		return types.Type{}
	case i < len(c.Args):
		return c.Args[i]
	}
	key := param{m, i}
	if def, ok := r.defaults[key]; ok {
		return def
	}
	def := m.Param(i).Default()
	if !def.IsNil() {
		def = r.cb.Expand(r.arena, r.arena.Import(def))
	}
	r.defaults[key] = def
	return def
}

func paramIndex(m codex.Member, name string) (int, bool) {
	name = strings.TrimPrefix(name, variablePrefix)
	for i := range m.NumParams() {
		if m.Param(i).Name() == name {
			return i, true
		}
	}
	return 0, false
}

type refinedAsserts struct{ *refined }

func (r refinedAsserts) Callees() []analyzer.Callee { return r.o.asserts }

func (r refinedAsserts) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	m, ok := r.member(c)
	if !ok {
		return nil
	}
	var out []analyzer.Narrowing
	for assertion := range m.Assertions() {
		negated, applies := assertion.Negated(), assertion.Kind() == when
		if !applies && !assertion.Equality() && opposite(assertion.Kind(), when) {
			negated, applies = !negated, true
		}
		i, found := paramIndex(m, assertion.Target())
		if !applies || !found || types.HasTemplate(assertion.Type()) {
			continue
		}
		out = append(out, analyzer.Narrowing{Arg: i, Type: c.Arena.Import(assertion.Type()), Negated: negated})
	}
	return out
}

func opposite(x, y codex.AssertKind) bool {
	return x == codex.AssertsIfTrue && y == codex.AssertsIfFalse || x == codex.AssertsIfFalse && y == codex.AssertsIfTrue
}

const variablePrefix = string(rune(token.CharDollar))
