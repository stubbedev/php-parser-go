package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type asserting struct {
	kind     CallKind
	declared declared
	asserts  bool
	specs    bool
}

func (a *Analyzer) noteCall(e ast.Expr, kind CallKind, d declared) {
	if !d.ok {
		return
	}
	a.throwsOf(e.Span(), d.member)
	asserts := d.member.NumAssertions() > 0
	specs := a.specifies(kind, d)
	if !asserts && !specs {
		return
	}
	a.asserting[e.ID()] = asserting{kind: kind, declared: d, asserts: asserts, specs: specs}
}

func (a *Analyzer) specifies(kind CallKind, d declared) bool {
	sp := &a.hooks.specifiers
	switch {
	case kind == FunctionCall && sp.functions != nil:
		return len(sp.functions[string(a.hooks.lowered(d.member.Name()))]) > 0
	case kind != FunctionCall && sp.methods != nil:
		for range sp.method(d.class, a.hooks.lowered(d.member.Name())) {
			return true
		}
	}
	return false
}

type callSite struct {
	args   ast.ArgList
	object ast.Expr
}

func callSiteOf(e ast.Expr) callSite {
	switch e.Kind() {
	case ast.KindCall:
		return callSite{args: ast.Narrow[ast.Call](e).Args()}
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](e)
		return callSite{args: m.Args(), object: m.Object()}
	case ast.KindStaticCall:
		return callSite{args: ast.Narrow[ast.StaticCall](e).Args()}
	}
	return callSite{}
}

func (a *Analyzer) applyAssertions(e ast.Expr, s *scope, want codex.AssertKind) {
	call, ok := a.asserting[e.ID()]
	if !ok {
		return
	}
	site := callSiteOf(e)
	probe := a.clone(s)
	a.quiet++
	mark := len(a.typeBuf)
	for _, arg := range site.args.Args().All() {
		a.typeBuf = append(a.typeBuf, a.expr(arg.Value(), probe))
	}
	var receiver types.Type
	if !site.object.IsNil() {
		receiver = a.expr(site.object, probe)
	}
	a.quiet--
	a.release(probe)
	argTypes := a.typeBuf[mark:len(a.typeBuf):len(a.typeBuf)]
	if call.asserts {
		a.assertions(call, site, argTypes, s, want)
	}
	if call.specs {
		a.specify(call, site, argTypes, receiver, s, want)
	}
	a.typeBuf = a.typeBuf[:mark]
}

func (a *Analyzer) assertions(call asserting, site callSite, argTypes []types.Type, s *scope, want codex.AssertKind) {
	mark := len(a.flow.asserted)
	for _, target := range a.asserted(call, site, argTypes, want) {
		if target.negated {
			a.refine(target.arg, s, refinement{removed: target.typ})
		} else {
			a.refine(target.arg, s, refinement{to: target.typ})
		}
	}
	a.flow.asserted = a.flow.asserted[:mark]
}

type assertedArg struct {
	arg      ast.Expr
	index    int
	typ      types.Type
	kind     codex.AssertKind
	negated  bool
	equality bool
}

func (a *Analyzer) asserted(call asserting, site callSite, argTypes []types.Type, want codex.AssertKind) []assertedArg {
	mark := len(a.flow.asserted)
	var params []parameter
	if call.kind == FunctionCall {
		params = a.memberParams(call.declared.member)
	} else {
		params = a.lookupParams(call.declared.class, call.declared.look)
	}
	var binds []bound
	c := callee{params: params}
	for i, arg := range site.args.Args().All() {
		name := token.TextNone
		if !arg.Name().IsNil() {
			name = arg.Name().Span().Text(a.src.Text)
		}
		if p, ok := c.paramFor(i, name); ok && i < len(argTypes) {
			a.infer(p.typ, argTypes[i], &binds)
		}
	}
	for n := range call.declared.member.NumAssertions() {
		assertion := call.declared.member.Assertion(n)
		negated, applies := assertion.Negated(), assertion.Kind() == want
		if !applies && !assertion.Equality() && opposite(assertion.Kind(), want) {
			negated, applies = !negated, true
		}
		if !applies {
			continue
		}
		for i, p := range params {
			if p.name != assertion.Target() || i >= site.args.Args().Len() {
				continue
			}
			asserted := a.expand(a.bind(assertion.Type(), binds, callee{}))
			a.flow.asserted = append(a.flow.asserted, assertedArg{arg: assigned(site.args.Args().At(i).Value()), index: i, typ: asserted, kind: assertion.Kind(), negated: negated, equality: assertion.Equality()})
		}
	}
	return a.flow.asserted[mark:len(a.flow.asserted):len(a.flow.asserted)]
}

func opposite(x, y codex.AssertKind) bool {
	return x == codex.AssertsIfTrue && y == codex.AssertsIfFalse || x == codex.AssertsIfFalse && y == codex.AssertsIfTrue
}

func (a *Analyzer) specify(call asserting, site callSite, argTypes []types.Type, receiver types.Type, s *scope, want codex.AssertKind) {
	d := call.declared
	c := Call{Kind: call.kind, Callee: Callee{Name: d.member.Name()}, Receiver: receiver, Args: argTypes, Arena: a.arena}
	apply := func(e TypeSpecifyingExtension) {
		for _, n := range e.Specify(c, want) {
			target := site.object
			if n.Arg != Receiver {
				if n.Arg < 0 || n.Arg >= site.args.Args().Len() {
					continue
				}
				target = assigned(site.args.Args().At(n.Arg).Value())
			}
			if target.IsNil() {
				continue
			}
			if n.Negated {
				a.refine(target, s, refinement{removed: n.Type})
			} else {
				a.refine(target, s, refinement{to: n.Type})
			}
		}
	}
	if call.kind == FunctionCall {
		for _, e := range a.hooks.specifiers.functions[string(a.hooks.lowered(d.member.Name()))] {
			apply(e)
		}
		return
	}
	c.Callee.Class = d.class.Name()
	for e := range a.hooks.specifiers.method(d.class, a.hooks.lowered(d.member.Name())) {
		apply(e)
	}
}
