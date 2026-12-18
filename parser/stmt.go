package parser

import (
	"slices"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

func (p *parser) statements(stop func(token.Kind) bool) ast.Nodes[ast.Stmt] {
	stmts := ast.StartNodes[ast.Stmt](p.b)
	for k := p.peek(); k != eof && k != token.RightBrace && !stop(k) && !p.startsMember(k); k = p.peek() {
		before := p.pos
		if s := p.statement(); !s.IsNil() {
			stmts.Add(s)
		}
		p.ensureProgress(before)
	}
	return stmts.Finish()
}

func (p *parser) startsMember(k token.Kind) bool {
	return p.classBodies > 0 && k.IsVisibility()
}

func (p *parser) block() ast.Block {
	start := p.start()
	if !p.expect(token.LeftBrace) {
		return ast.Block{}
	}
	stmts := p.statements(noStop)
	p.expect(token.RightBrace)
	return p.b.AddBlock(ast.BlockData{Stmts: stmts, Span: p.span(start)})
}

func (p *parser) endStatement() {
	if p.accept(token.Semicolon) {
		return
	}
	p.unexpected(expectedKind(token.Semicolon))
	if p.onLaterLine() {
		return
	}
	p.skipTo(func(k token.Kind) bool { return k == token.Semicolon || k == token.CloseTag })
	p.accept(token.Semicolon)
}

func (p *parser) statement() ast.Stmt {
	if !p.incremental() {
		return p.untracedStatement()
	}
	return traced(p, callStatement, (*parser).untracedStatement)
}

func (p *parser) untracedStatement() ast.Stmt {
	start := p.start()
	if !p.enter() {
		return p.b.AddBadStmt(ast.BadStmtData{Span: p.span(start)}).Stmt()
	}
	s := p.statementBody()
	p.depth--
	return s
}

func (p *parser) exprStmt(e ast.Expr, start uint32) ast.Stmt {
	return p.b.AddExprStmt(ast.ExprStmtData{Expr: e, Span: p.span(start)}).Stmt()
}

func (p *parser) optionalExpr() ast.Expr {
	if p.peek() == token.Semicolon || p.peek() == token.CloseTag {
		return ast.Expr{}
	}
	return p.expr()
}

func (p *parser) statementBody() ast.Stmt {
	start, doc := p.start(), p.doc()
	switch k := p.peek(); k {
	case token.CloseTag:
		p.next()
		return ast.Stmt{}
	case token.InlineHTML:
		p.next()
		return p.b.AddInlineHTML(ast.InlineHTMLData{Span: p.span(start)}).Stmt()
	case token.OpenTagWithEcho:
		p.next()
		exprs := p.exprList(token.CloseTag)
		p.endStatement()
		return p.b.AddEcho(ast.EchoData{Exprs: exprs, Span: p.span(start)}).Stmt()
	case token.LeftBrace:
		return p.block().Stmt()
	case token.Semicolon:
		p.next()
		return p.b.AddNop(ast.NopData{Span: p.span(start)}).Stmt()
	case token.If:
		return p.ifStmt()
	case token.While:
		return p.whileStmt()
	case token.Do:
		return p.doWhile()
	case token.For:
		return p.forStmt()
	case token.Foreach:
		return p.foreachStmt()
	case token.Switch:
		return p.switchStmt()
	case token.Break, token.Continue:
		p.next()
		levels := p.optionalExpr()
		p.endStatement()
		if k == token.Break {
			return p.b.AddBreak(ast.BreakData{Levels: levels, Span: p.span(start)}).Stmt()
		}
		return p.b.AddContinue(ast.ContinueData{Levels: levels, Span: p.span(start)}).Stmt()
	case token.Throw:
		if p.version < token.PHP80 {
			p.next()
			operand := p.expr()
			e := p.b.AddThrow(ast.ThrowData{Operand: operand, Span: p.span(start)}).Expr()
			p.endStatement()
			return p.exprStmt(e, start)
		}
	case token.Return:
		p.next()
		value := p.optionalExpr()
		p.endStatement()
		return p.b.AddReturn(ast.ReturnData{Value: value, Span: p.span(start)}).Stmt()
	case token.Global:
		p.next()
		vars := ast.StartNodes[ast.Expr](p.b)
		vars.Add(p.simpleVariable())
		for p.accept(token.Comma) {
			vars.Add(p.simpleVariable())
		}
		list := vars.Finish()
		p.endStatement()
		return p.b.AddGlobal(ast.GlobalData{Vars: list, Span: p.span(start)}).Stmt()
	case token.Static:
		if p.peekAt(1) == token.Variable {
			return p.staticVars()
		}
	case token.Echo:
		p.next()
		exprs := ast.StartNodes[ast.Expr](p.b)
		exprs.Add(p.expr())
		for p.accept(token.Comma) {
			exprs.Add(p.expr())
		}
		list := exprs.Finish()
		p.endStatement()
		return p.b.AddEcho(ast.EchoData{Exprs: list, Span: p.span(start)}).Stmt()
	case token.Unset:
		p.next()
		p.expect(token.LeftParen)
		vars := p.exprList(token.RightParen)
		p.expect(token.RightParen)
		p.endStatement()
		return p.b.AddUnset(ast.UnsetData{Vars: vars, Span: p.span(start)}).Stmt()
	case token.Try:
		return p.tryStmt()
	case token.Goto:
		p.next()
		label := p.identifier()
		p.endStatement()
		return p.b.AddGoto(ast.GotoData{Label: label, Span: p.span(start)}).Stmt()
	case token.Declare:
		return p.declare()
	case token.HaltCompiler:
		p.next()
		p.expect(token.LeftParen)
		p.expect(token.RightParen)
		p.endStatement()
		p.pos = len(p.toks)
		return p.b.AddHaltCompiler(ast.HaltCompilerData{Span: p.span(start)}).Stmt()
	case token.Namespace:
		if p.nameTokens() == 0 {
			return p.namespace()
		}
	case token.Use:
		return p.use()
	case token.Const:
		return p.constStmt(start, doc, ast.Nodes[ast.AttributeGroup]{})
	case token.Function:
		if p.isFunctionDecl() {
			return p.functionDecl(start, doc, ast.Nodes[ast.AttributeGroup]{})
		}
	case token.Abstract, token.Final, token.Class:
		return p.classDecl(start, doc, ast.Nodes[ast.AttributeGroup]{})
	case token.Readonly:
		if p.peekAt(1) != token.LeftParen {
			return p.classDecl(start, doc, ast.Nodes[ast.AttributeGroup]{})
		}
	case token.Interface:
		return p.interfaceDecl(start, doc, ast.Nodes[ast.AttributeGroup]{})
	case token.Trait:
		return p.traitDecl(start, doc, ast.Nodes[ast.AttributeGroup]{})
	case token.Enum:
		return p.enumDecl(start, doc, ast.Nodes[ast.AttributeGroup]{})
	case token.Attribute:
		return p.attributedDecl(start)
	case token.Identifier:
		if p.peekAt(1) == token.Colon {
			name := p.identifier()
			p.next()
			return p.b.AddLabel(ast.LabelData{Name: name, Span: p.span(start)}).Stmt()
		}
	case token.VoidCast:
		e := p.voidCast()
		p.endStatement()
		return p.exprStmt(e, start)
	}
	e := p.expr()
	p.endStatement()
	return p.exprStmt(e, start)
}

func (p *parser) isFunctionDecl() bool {
	next := p.peekAt(1)
	if isAmpersand(next) {
		next = p.peekAt(2)
	}
	return next == token.Identifier || next == token.Readonly
}

func (p *parser) attributedDecl(start uint32) ast.Stmt {
	attrsAt := p.pos
	attrs := p.attributes()
	doc := p.docSince(attrsAt)
	switch p.peek() {
	case token.Function:
		if p.isFunctionDecl() {
			return p.functionDecl(start, doc, attrs)
		}
	case token.Abstract, token.Final, token.Class, token.Readonly:
		return p.classDecl(start, doc, attrs)
	case token.Interface:
		return p.interfaceDecl(start, doc, attrs)
	case token.Trait:
		return p.traitDecl(start, doc, attrs)
	case token.Enum:
		return p.enumDecl(start, doc, attrs)
	case token.Const:
		p.requires(token.PHP85, start, featureAttributesOnConsts)
		return p.constStmt(start, doc, attrs)
	}
	if !p.enter() {
		return p.exprStmt(p.badExpr(start), start)
	}
	e := p.operators(p.attributedClosure(start, attrs), bpLowest, start)
	p.depth--
	p.endStatement()
	return p.exprStmt(e, start)
}

func (p *parser) constStmt(start uint32, doc ast.Span, attrs ast.Nodes[ast.AttributeGroup]) ast.Stmt {
	p.next()
	items := p.constItems(p.identifier)
	p.endStatement()
	return p.b.AddConst(ast.ConstData{Attrs: attrs, Doc: doc, Items: items, Span: p.span(start)}).Stmt()
}

func (p *parser) staticVars() ast.Stmt {
	start := p.start()
	p.next()
	vars := ast.StartNodes[ast.StaticVar](p.b)
	for {
		varStart := p.start()
		p.next()
		v := ast.StaticVarData{Var: p.b.AddVariable(ast.VariableData{Span: p.span(varStart)})}
		if p.accept(token.Equals) {
			v.Default = p.expr()
		}
		v.Span = p.span(varStart)
		vars.Add(p.b.AddStaticVar(v))
		if !p.accept(token.Comma) || p.peek() != token.Variable {
			break
		}
	}
	list := vars.Finish()
	p.endStatement()
	return p.b.AddStatic(ast.StaticData{Vars: list, Span: p.span(start)}).Stmt()
}

func isAlternativeEnd(ends ...token.Kind) func(token.Kind) bool {
	return func(k token.Kind) bool {
		return slices.Contains(ends, k)
	}
}

func (p *parser) altBody(ends ...token.Kind) ast.Stmt {
	start := p.start()
	p.next()
	stmts := p.statements(isAlternativeEnd(ends...))
	return p.b.AddBlock(ast.BlockData{Stmts: stmts, Span: p.span(start)}).Stmt()
}

func (p *parser) closeAlternative(end token.Kind) {
	p.expect(end)
	p.endStatement()
}

func (p *parser) ifStmt() ast.Stmt {
	start := p.start()
	p.next()
	d := ast.IfData{Cond: p.parenthesized()}
	elseIfs := ast.StartNodes[ast.ElseIf](p.b)
	if p.peek() == token.Colon {
		d.Then = p.altBody(token.ElseIf, token.Else, token.EndIf)
		for p.peek() == token.ElseIf {
			elseStart := p.start()
			p.next()
			cond := p.parenthesized()
			if p.peek() != token.Colon {
				p.unexpected(expectedKind(token.Colon))
			}
			body := p.altBody(token.ElseIf, token.Else, token.EndIf)
			elseIfs.Add(p.b.AddElseIf(ast.ElseIfData{Cond: cond, Body: body, Span: p.span(elseStart)}))
		}
		d.ElseIfs = elseIfs.Finish()
		if p.accept(token.Else) {
			if p.peek() != token.Colon {
				p.unexpected(expectedKind(token.Colon))
			}
			d.Else = p.altBody(token.EndIf)
		}
		p.closeAlternative(token.EndIf)
		d.Span = p.span(start)
		return p.b.AddIf(d).Stmt()
	}
	d.Then = p.statement()
	for p.peek() == token.ElseIf {
		elseStart := p.start()
		p.next()
		cond := p.parenthesized()
		body := p.statement()
		elseIfs.Add(p.b.AddElseIf(ast.ElseIfData{Cond: cond, Body: body, Span: p.span(elseStart)}))
	}
	d.ElseIfs = elseIfs.Finish()
	if p.accept(token.Else) {
		d.Else = p.statement()
	}
	d.Span = p.span(start)
	return p.b.AddIf(d).Stmt()
}

func (p *parser) loopBody(end token.Kind) ast.Stmt {
	if p.peek() != token.Colon {
		return p.statement()
	}
	body := p.altBody(end)
	p.closeAlternative(end)
	return body
}

func (p *parser) whileStmt() ast.Stmt {
	start := p.start()
	p.next()
	cond := p.parenthesized()
	body := p.loopBody(token.EndWhile)
	return p.b.AddWhile(ast.WhileData{Cond: cond, Body: body, Span: p.span(start)}).Stmt()
}

func (p *parser) doWhile() ast.Stmt {
	start := p.start()
	p.next()
	body := p.statement()
	p.expect(token.While)
	cond := p.parenthesized()
	p.endStatement()
	return p.b.AddDoWhile(ast.DoWhileData{Body: body, Cond: cond, Span: p.span(start)}).Stmt()
}

func (p *parser) forStmt() ast.Stmt {
	start := p.start()
	p.next()
	var d ast.ForData
	p.expect(token.LeftParen)
	d.Init = p.forExprs(token.Semicolon, true)
	p.expect(token.Semicolon)
	d.Cond = p.forExprs(token.Semicolon, false)
	p.expect(token.Semicolon)
	d.Loop = p.forExprs(token.RightParen, true)
	p.expect(token.RightParen)
	d.Body = p.loopBody(token.EndFor)
	d.Span = p.span(start)
	return p.b.AddFor(d).Stmt()
}

func (p *parser) voidCast() ast.Expr {
	start := p.start()
	p.next()
	operand := p.expr()
	return p.b.AddCast(ast.CastData{Token: token.VoidCast, Operand: operand, Span: p.span(start)}).Expr()
}

func (p *parser) forExprs(end token.Kind, voidLast bool) ast.Nodes[ast.Expr] {
	exprs := ast.StartNodes[ast.Expr](p.b)
	for p.peek() != end && p.peek() != eof {
		void := p.peek() == token.VoidCast
		if void {
			exprs.Add(p.voidCast())
		} else {
			exprs.Add(p.expr())
		}
		if p.accept(token.Comma) {
			continue
		}
		if void && !voidLast {
			p.unexpected(expectedKind(token.Comma))
		}
		break
	}
	return exprs.Finish()
}

func (p *parser) foreachStmt() ast.Stmt {
	start := p.start()
	p.next()
	var d ast.ForeachData
	p.expect(token.LeftParen)
	d.Subject = p.expr()
	p.expect(token.As)
	value, byRef := p.foreachTarget()
	if p.accept(token.DoubleArrow) {
		d.Key = value
		value, byRef = p.foreachTarget()
	}
	d.Value, d.ByRef = value, byRef
	p.expect(token.RightParen)
	d.Body = p.loopBody(token.EndForeach)
	d.Span = p.span(start)
	return p.b.AddForeach(d).Stmt()
}

func (p *parser) foreachTarget() (ast.Expr, bool) {
	if isAmpersand(p.peek()) {
		p.next()
		return p.exprBP(bpAssign + 1), true
	}
	return p.destructure(p.exprBP(bpAssign + 1)), false
}

func (p *parser) switchStmt() ast.Stmt {
	start := p.start()
	p.next()
	subject := p.parenthesized()
	alternative := p.peek() == token.Colon
	if alternative {
		p.next()
	} else {
		p.expect(token.LeftBrace)
	}
	p.accept(token.Semicolon)
	cases := ast.StartNodes[ast.Case](p.b)
	for k := p.peek(); k == token.Case || k == token.Default; k = p.peek() {
		caseStart := p.start()
		p.next()
		var c ast.CaseData
		if k == token.Case {
			c.Cond = p.expr()
		}
		if !p.accept(token.Colon) && !p.accept(token.Semicolon) {
			p.unexpected(expectedKind(token.Colon))
		}
		c.Stmts = p.statements(isAlternativeEnd(token.Case, token.Default, token.EndSwitch))
		c.Span = p.span(caseStart)
		cases.Add(p.b.AddCase(c))
	}
	list := cases.Finish()
	if alternative {
		p.closeAlternative(token.EndSwitch)
	} else {
		p.expect(token.RightBrace)
	}
	return p.b.AddSwitch(ast.SwitchData{Subject: subject, Cases: list, Span: p.span(start)}).Stmt()
}

func (p *parser) tryStmt() ast.Stmt {
	start := p.start()
	p.next()
	d := ast.TryData{Body: p.block()}
	catches := ast.StartNodes[ast.Catch](p.b)
	for p.peek() == token.Catch {
		catches.Add(p.catch())
	}
	d.Catches = catches.Finish()
	if p.accept(token.Finally) {
		d.Finally = p.block()
	}
	d.Span = p.span(start)
	return p.b.AddTry(d).Stmt()
}

func (p *parser) catch() ast.Catch {
	start := p.start()
	p.next()
	p.expect(token.LeftParen)
	types := ast.StartNodes[ast.Name](p.b)
	types.Add(p.name())
	for p.accept(token.BitwiseOr) {
		types.Add(p.name())
	}
	d := ast.CatchData{Types: types.Finish()}
	if p.peek() == token.Variable {
		varStart := p.start()
		p.next()
		d.Var = p.b.AddVariable(ast.VariableData{Span: p.span(varStart)})
	} else {
		p.requires(token.PHP80, start, featureCatchWithoutVariable)
	}
	p.expect(token.RightParen)
	d.Body = p.block()
	d.Span = p.span(start)
	return p.b.AddCatch(d)
}

func (p *parser) declare() ast.Stmt {
	start := p.start()
	p.next()
	p.expect(token.LeftParen)
	directives := ast.StartNodes[ast.DeclareDirective](p.b)
	for p.peek() != token.RightParen && p.peek() != eof {
		dirStart := p.start()
		name := p.identifier()
		p.expect(token.Equals)
		value := p.expr()
		directives.Add(p.b.AddDeclareDirective(ast.DeclareDirectiveData{Name: name, Value: value, Span: p.span(dirStart)}))
		if !p.accept(token.Comma) {
			break
		}
	}
	d := ast.DeclareData{Directives: directives.Finish()}
	p.expect(token.RightParen)
	switch {
	case p.peek() == token.Colon:
		d.Body = p.altBody(token.EndDeclare)
		p.closeAlternative(token.EndDeclare)
	case p.peek() == token.Semicolon || p.peek() == token.CloseTag:
		p.endStatement()
	default:
		d.Body = p.statement()
	}
	d.Span = p.span(start)
	return p.b.AddDeclare(d).Stmt()
}

func (p *parser) namespace() ast.Stmt {
	start := p.start()
	p.next()
	var d ast.NamespaceData
	if p.peek() != token.LeftBrace {
		d.Name = p.nameOf(isDeclarableName)
	}
	if p.peek() == token.LeftBrace {
		d.Braced = true
		d.Stmts = p.block().Stmts()
	} else {
		p.endStatement()
	}
	d.Span = p.span(start)
	return p.b.AddNamespace(d).Stmt()
}

func (p *parser) use() ast.Stmt {
	start := p.start()
	p.next()
	d := ast.UseData{Token: token.Use}
	if k := p.peek(); k == token.Function || k == token.Const {
		d.Token = k
		p.next()
	}
	firstStart := p.start()
	first := p.nameOf(isImportableName)
	items := ast.StartNodes[ast.UseItem](p.b)
	if p.accept(token.NamespaceSeparator) {
		d.Prefix = first
		p.expect(token.LeftBrace)
		for p.peek() != token.RightBrace && p.peek() != eof {
			itemStart := p.start()
			kind := d.Token
			if k := p.peek(); d.Token == token.Use && (k == token.Function || k == token.Const) {
				kind = k
				p.next()
			}
			items.Add(p.useItem(itemStart, kind, p.nameOf(isDeclarableName)))
			if !p.accept(token.Comma) {
				break
			}
		}
		p.expect(token.RightBrace)
	} else {
		items.Add(p.useItem(firstStart, d.Token, first))
		for p.accept(token.Comma) {
			itemStart := p.start()
			items.Add(p.useItem(itemStart, d.Token, p.nameOf(isImportableName)))
		}
	}
	d.Items = items.Finish()
	p.endStatement()
	d.Span = p.span(start)
	return p.b.AddUse(d).Stmt()
}

func (p *parser) useItem(start uint32, kind token.Kind, name ast.Name) ast.UseItem {
	d := ast.UseItemData{Token: kind, Name: name}
	if p.accept(token.As) {
		d.Alias = p.identifier()
	}
	d.Span = p.span(start)
	return p.b.AddUseItem(d)
}
