package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type evaluation struct {
	id    ast.NodeID
	typ   types.Type
	truth types.Truth
}

type flow struct {
	evaluated []evaluation
	last      ast.NodeID
	statement ast.NodeID
	catches   []catching
	base      int
	thrown    []throwSite
	asserted  []assertedArg
	uses      []variableUse
	aliases   uint32
	returned  []types.Type
	result    types.Type
}

func (a *Analyzer) settle(e ast.Expr, s *scope) types.Type {
	mark := len(a.flow.evaluated)
	if e.Kind() == ast.KindMatch {
		a.flow.last = lastArm(ast.Narrow[ast.Match](e))
	}
	t, truth := a.conclude(e, a.exprType(e, s), mark)
	if v, ok := stepped(e); ok {
		a.step(v, s)
	}
	if as, ok := ast.As[ast.Assign](e); ok && as.ByRef() {
		a.link(as, s)
	}
	if a.extracts(e) {
		s.extract()
	}
	if throwPoint(e) {
		a.mayThrow(s)
	}
	a.flow.evaluated = append(a.flow.evaluated[:mark], evaluation{e.ID(), t, truth})
	return t
}

func stepped(e ast.Expr) (ast.Variable, bool) {
	var operand ast.Expr
	switch e.Kind() {
	case ast.KindPostfix:
		operand = ast.Narrow[ast.Postfix](e).Operand()
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](e)
		if u.Op() != token.Increment && u.Op() != token.Decrement {
			return ast.Variable{}, false
		}
		operand = u.Operand()
	default:
		return ast.Variable{}, false
	}
	return ast.As[ast.Variable](operand)
}

func (a *Analyzer) step(v ast.Variable, s *scope) {
	name := variableName(v, a.src.Text)
	current, ok := s.get(name)
	if !ok {
		return
	}
	var next types.Type
	switch {
	case a.allOf(current.typ, isInt):
		next = a.arena.Int()
	case a.allOf(current.typ, isFloat):
		next = a.arena.Float()
	case a.allOf(current.typ, isNumber):
		next = a.arena.Union(a.arena.Int(), a.arena.Float())
	}
	s.set(name, next)
}

func (a *Analyzer) extracts(e ast.Expr) bool {
	c, ok := ast.As[ast.Call](e)
	if !ok {
		return false
	}
	callee := c.Callee().Span().Text(a.src.Text)
	if len(callee) < len(functionExtract) || !strings.EqualFold(callee[len(callee)-len(functionExtract):], functionExtract) {
		return false
	}
	name, _, ok := a.calledFunction(e)
	return ok && name == functionExtract
}

func (a *Analyzer) link(as ast.Assign, s *scope) {
	target, ok := ast.As[ast.Variable](as.Target())
	if !ok {
		return
	}
	source, ok := ast.As[ast.Variable](as.Value())
	if !ok {
		return
	}
	ti, si := s.find(variableName(target, a.src.Text)), s.find(variableName(source, a.src.Text))
	if ti < 0 || si < 0 {
		return
	}
	if s.vars[si].alias == 0 {
		a.flow.aliases++
		s.vars[si].alias = a.flow.aliases
	}
	s.vars[ti].alias = s.vars[si].alias
}

func throwPoint(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew, ast.KindThrow, ast.KindInclude:
		return true
	}
	return false
}

func (a *Analyzer) evaluatedType(e ast.Expr, mark int) (types.Type, bool) {
	ev, ok := a.evaluation(e, mark)
	return ev.typ, ok
}

func (a *Analyzer) evaluation(e ast.Expr, mark int) (evaluation, bool) {
	if e.IsNil() {
		return evaluation{}, false
	}
	id := e.ID()
	for _, ev := range a.flow.evaluated[mark:] {
		if ev.id == id {
			return ev, true
		}
	}
	return evaluation{}, false
}

func (a *Analyzer) truthAfter(e ast.Expr) types.Truth {
	n := len(a.flow.evaluated)
	if n == 0 || a.flow.evaluated[n-1].id != e.ID() {
		return types.MaybeTruthy
	}
	return a.flow.evaluated[n-1].decided()
}

func (a *Analyzer) walkBody(body ast.Block, s *scope) {
	base, thrown, returned := a.flow.base, len(a.flow.thrown), len(a.flow.returned)
	a.flow.base = len(a.flow.catches)
	a.block(body.Stmts(), s)
	if !s.exited {
		a.missingReturn(body)
		a.flow.returned = append(a.flow.returned, a.arena.Void())
	}
	a.flow.result = types.Type{}
	if a.inClosure() {
		a.flow.result = a.inferredReturn(a.flow.returned[returned:])
	}
	a.flow.returned = a.flow.returned[:returned]
	a.undeclaredThrows(thrown)
	a.flow.thrown, a.flow.base = a.flow.thrown[:thrown], base
	a.unused(body)
}

func (a *Analyzer) block(stmts ast.Nodes[ast.Stmt], s *scope) {
	live := !s.exited
	var last ast.Stmt
	for i, st := range stmts.All() {
		if st.Kind() == ast.KindLabel {
			s.exited, live = false, true
		}
		if !s.exited {
			a.flow.last = 0
			if i+1 < stmts.Len() {
				a.flow.last = lastCondition(st, stmts.At(i+1))
			}
			a.stmt(st, s)
			last = st
			continue
		}
		if live && reachable(st) {
			a.report(named(UnreachableCode, st.Span(), terminator(last, a.src.Text)))
			live = false
		}
		a.declaration(st.Node())
	}
}

func reachable(st ast.Stmt) bool {
	switch st.Kind() {
	case ast.KindNop, ast.KindInlineHTML, ast.KindFunctionDecl, ast.KindHaltCompiler:
		return false
	}
	return !isDeclaration(st.Node())
}

func lastCondition(st, next ast.Stmt) ast.NodeID {
	i, ok := ast.As[ast.If](st)
	if !ok || !i.Else().IsNil() || !throws(next) {
		return 0
	}
	if n := i.ElseIfs().Len(); n > 0 {
		return i.ElseIfs().At(n - 1).Cond().ID()
	}
	return i.Cond().ID()
}

func throws(st ast.Stmt) bool {
	e, ok := ast.As[ast.ExprStmt](st)
	return ok && e.Expr().Kind() == ast.KindThrow
}

func terminator(st ast.Stmt, src string) string {
	switch st.Kind() {
	case ast.KindReturn:
		return token.TextReturn
	case ast.KindBreak:
		return token.TextBreak
	case ast.KindContinue:
		return token.TextContinue
	case ast.KindIf:
		return token.TextIf
	case ast.KindSwitch:
		return token.TextSwitch
	case ast.KindTry:
		return token.TextTry
	case ast.KindWhile:
		return token.TextWhile
	case ast.KindDoWhile:
		return token.TextDo
	case ast.KindFor:
		return token.TextFor
	case ast.KindForeach:
		return token.TextForeach
	case ast.KindGoto:
		return token.TextGoto
	case ast.KindExprStmt:
		e := ast.Narrow[ast.ExprStmt](st).Expr()
		switch e.Kind() {
		case ast.KindThrow:
			return token.TextThrow
		case ast.KindExit:
			return token.TextExit
		case ast.KindCall:
			return ast.Narrow[ast.Call](e).Callee().Span().Text(src)
		}
		return e.Span().Text(src)
	}
	return st.Span().Text(src)
}

func (a *Analyzer) inferredReturn(returned []types.Type) types.Type {
	if len(returned) == 0 || a.generator() {
		return types.Type{}
	}
	values := false
	for _, t := range returned {
		if t.IsNil() {
			return t
		}
		values = values || t.Kind() != types.KindVoid
	}
	mark := len(a.typeBuf)
	for _, t := range returned {
		if values && t.Kind() == types.KindVoid {
			t = a.arena.Null()
		}
		a.typeBuf = append(a.typeBuf, t)
	}
	t := a.arena.Union(a.typeBuf[mark:]...)
	a.typeBuf = a.typeBuf[:mark]
	return t
}

func (a *Analyzer) inferred(declared types.Type) types.Type {
	if declared.IsNil() {
		return a.flow.result
	}
	return declared
}

func (a *Analyzer) missingReturn(body ast.Block) {
	if a.fn.returns.IsNil() || a.anyOf(a.fn.returns, returnsNothing) || !a.reports(codes(MissingReturnStatement)) || a.generator() {
		return
	}
	declared := a.declaredReturn()
	if a.anyOf(declared, returnsNothing) {
		return
	}
	span := body.Span()
	if n := body.Stmts().Len(); n > 0 {
		span = body.Stmts().At(n - 1).Span()
	}
	a.report(typed(MissingReturnStatement, span, a.fn.subject.String(), declared))
}

func returnsNothing(t types.Type) bool {
	switch t.Kind() {
	case types.KindVoid, types.KindNever, types.KindMixed:
		return true
	}
	return false
}
