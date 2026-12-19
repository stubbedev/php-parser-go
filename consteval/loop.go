package consteval

import (
	"maps"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

var writers = map[ast.Kind]bool{
	ast.KindAssign: true, ast.KindPostfix: true, ast.KindList: true, ast.KindUnset: true, ast.KindGlobal: true,
	ast.KindStatic: true, ast.KindForeach: true, ast.KindInclude: true, ast.KindEval: true,
	ast.KindVariableVariable: true, ast.KindClosure: true, ast.KindArrowFunction: true,
}

func (e *Evaluator) Iterations(loop ast.Foreach) ([]Evaluator, bool) {
	value, ok := ast.As[ast.Variable](loop.Value())
	if !ok || loop.ByRef() || e.writes(loop.Body().Node()) {
		return nil, false
	}
	key, hasKey := ast.As[ast.Variable](loop.Key())
	if !hasKey && !loop.Key().IsNil() {
		return nil, false
	}
	subject, ok := e.Eval(loop.Subject())
	if !ok || subject.Kind() != Array {
		return nil, false
	}
	out := make([]Evaluator, 0, len(subject.Items()))
	for _, item := range subject.Items() {
		it := *e
		it.vars = maps.Clone(e.vars)
		if it.vars == nil {
			it.vars = map[string]Value{}
		}
		it.vars[e.variableName(value)] = item.Value
		if hasKey {
			it.vars[e.variableName(key)] = item.Key
		}
		out = append(out, it)
	}
	return out, true
}

func (e *Evaluator) Entering(loop ast.Foreach) Evaluator {
	inner := *e
	inner.vars = maps.Clone(e.vars)
	inner.forget(loop.Key().Node())
	inner.forget(loop.Value().Node())
	return inner
}

func (e *Evaluator) writes(body ast.Node) bool {
	found := false
	ast.Walk(body, func(n ast.Node) bool {
		switch kind := n.Kind(); {
		case writers[kind]:
			found = true
		case kind == ast.KindUnary:
			op := ast.Narrow[ast.Unary](n).Op()
			found = found || op == token.Increment || op == token.Decrement
		case kind == ast.KindCall:
			fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee())
			found = found || ok && scopeWriters[strings.ToLower(e.globalName(fetch.Name()))]
		}
		return !found
	})
	return found
}
