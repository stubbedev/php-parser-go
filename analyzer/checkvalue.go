package analyzer

import (
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classArrayAccess        = "ArrayAccess"
	methodOffsetGet         = "offsetGet"
	methodOffsetSet         = "offsetSet"
	conversionInterpolation = "interpolation"
	conversionCast          = "(string)"
	numericStart            = "0123456789+-."
)

var (
	propertyCodes = codes(InvalidPropertyAssignmentValue, PossiblyInvalidPropertyAssignmentValue)
	offsetCodes   = codes(UndefinedArrayIndex, PossiblyUndefinedArrayIndex, InvalidArrayAccess)
)

func (a *Analyzer) assignable(k codex.Class, declared types.Type, x access) {
	if !a.reports(propertyCodes) {
		return
	}
	issue := Issue{Span: x.at, subject: subject{name: k.Name()}, name: x.name, types: [2]types.Type{declared, x.value}}
	switch a.accepts(declared, x.value) {
	case acceptsNone:
		issue.Code = InvalidPropertyAssignmentValue
	case acceptsSome:
		issue.Code = PossiblyInvalidPropertyAssignmentValue
	default:
		return
	}
	a.report(issue)
}

func (a *Analyzer) stringable(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindArray, types.KindList, types.KindShape, types.KindObject, types.KindEnumCase:
		return false
	case types.KindCallable:
		return atom.Form() != types.Closure
	case types.KindNamed:
		k, ok := a.cb.Class(atom.Class())
		return !ok || convertsItself(k)
	}
	return true
}

func (a *Analyzer) convertsToString(t types.Type, context string, at ast.Span) {
	if isUnknown(t) || !a.enabled.has(ArrayToStringConversion) {
		return
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(t, a.typeBuf)
	for _, atom := range a.typeBuf[mark:] {
		if !a.stringable(atom) {
			a.report(typed(ArrayToStringConversion, at, context, t))
			return
		}
	}
}

func (a *Analyzer) interpolated(parts ast.Nodes[ast.Expr], s *scope) {
	for _, part := range parts.All() {
		t := a.expr(part, s)
		if part.Kind() != ast.KindLiteral {
			a.convertsToString(t, conversionInterpolation, part.Span())
		}
	}
}

func (a *Analyzer) offsetAccessible(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindInt, types.KindIntLit, types.KindFloat, types.KindFloatLit, types.KindBool, types.KindTrue, types.KindFalse,
		types.KindEnumCase, types.KindResource, types.KindCallable:
		return false
	case types.KindNamed:
		k, ok := a.cb.Class(atom.Class())
		return !ok || k.Extends(classArrayAccess)
	case types.KindIntersection:
		for i := range atom.Len() {
			if a.offsetAccessible(atom.At(i)) {
				return true
			}
		}
		return false
	}
	return true
}

type presence uint8

const (
	present presence = iota
	maybePresent
	absent
)

func (a *Analyzer) offsetRead(d ast.ArrayDimFetch, array, key types.Type) {
	if isUnknown(array) || !a.reports(offsetCodes) {
		return
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(array, a.typeBuf)
	atoms := a.typeBuf[mark:]
	for _, atom := range atoms {
		if !a.offsetAccessible(atom) {
			a.report(typed(InvalidArrayAccess, d.Span(), offsetText(d.Dim(), key, a.src.Text), array))
			return
		}
	}
	if key.IsNil() {
		return
	}
	key = a.arena.CastKey(key)
	if !a.allOf(key, literalKey) || !key.IsUnion() && !constant(d.Dim()) {
		return
	}
	found, missing, maybe := false, false, false
	for _, atom := range atoms {
		switch atom.Kind() {
		case types.KindShape:
			switch shapePresence(atom, key) {
			case present:
				found = true
			case maybePresent:
				maybe = true
			case absent:
				missing = true
			}
		case types.KindArray, types.KindList, types.KindIterable, types.KindString, types.KindStringLit, types.KindNamed,
			types.KindClassString, types.KindClassStringLit, types.KindMixed, types.KindNull:
			found = true
		}
	}
	switch {
	case missing && !found && !maybe:
		a.report(typed(UndefinedArrayIndex, d.Span(), key.String(), array))
	case missing || maybe:
		a.report(typed(PossiblyUndefinedArrayIndex, d.Span(), key.String(), array))
	}
}

func constant(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindLiteral, ast.KindClassConstFetch, ast.KindConstFetch:
		return true
	case ast.KindUnary:
		return constant(ast.Narrow[ast.Unary](e).Operand())
	}
	return false
}

func offsetText(dim ast.Expr, key types.Type, src string) string {
	if !key.IsNil() {
		return key.String()
	}
	return dim.Span().Text(src)
}

func shapePresence(shape, key types.Type) presence {
	seen, missing, optional := false, false, false
	for i := range key.NumAtoms() {
		item, ok := shapeEntry(shape, key.Atom(i))
		switch {
		case !ok && shape.Unsealed():
			seen = true
		case !ok:
			missing = true
		case item.Optional():
			optional = true
		default:
			seen = true
		}
	}
	switch {
	case missing && !seen && !optional:
		return absent
	case missing || optional:
		return maybePresent
	}
	return present
}

func shapeEntry(shape, key types.Type) (types.Type, bool) {
	for i := range shape.Len() {
		if item := shape.At(i); types.Equal(item.Key(), key) {
			return item, true
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) operands(op token.Kind, l, r types.Type, at ast.Span) {
	if isUnknown(l) || isUnknown(r) || l.Kind() == types.KindNever || r.Kind() == types.KindNever || !a.enabled.has(InvalidOperand) {
		return
	}
	switch op {
	case token.Dot:
		if a.anyOf(l, isArray) || a.anyOf(r, isArray) || !a.anyOf(l, a.stringable) || !a.anyOf(r, a.stringable) {
			a.report(Issue{Code: InvalidOperand, Span: at, subject: subject{name: op.Text()}, types: [2]types.Type{l, r}})
		}
		return
	case token.Plus:
		if a.allOf(l, isArray) && a.allOf(r, isArray) {
			return
		}
	case token.Minus, token.Asterisk, token.Slash, token.Percent, token.Pow,
		token.Ampersand, token.BitwiseOr, token.BitwiseXor, token.ShiftLeft, token.ShiftRight:
	default:
		return
	}
	if a.anyOf(l, a.arithmeticOperand) && a.anyOf(r, a.arithmeticOperand) {
		return
	}
	a.report(Issue{Code: InvalidOperand, Span: at, subject: subject{name: op.Text()}, types: [2]types.Type{l, r}})
}

func (a *Analyzer) arithmeticOperand(atom types.Type) bool {
	switch atom.Kind() {
	case types.KindArray, types.KindList, types.KindShape, types.KindObject, types.KindEnumCase:
		return false
	case types.KindNamed:
		_, ok := a.cb.Class(atom.Class())
		return !ok
	case types.KindCallable:
		return atom.Form() != types.Closure
	case types.KindStringLit:
		return numericText(atom.Literal())
	}
	return true
}

func numericText(s string) bool {
	s = strings.TrimSpace(s)
	if s == token.TextNone || !strings.ContainsRune(numericStart, rune(s[0])) {
		return false
	}
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func (a *Analyzer) yielded(y ast.Yield, key, value types.Type) {
	if a.fn.returns.IsNil() || !a.enabled.has(InvalidYield) {
		return
	}
	if a.fn.yields[0].IsNil() {
		a.fn.yields[0], a.fn.yields[1] = a.keyValue(a.expand(a.fn.returns))
	}
	if !y.Value().IsNil() {
		a.yieldPart(y, a.fn.yields[1], value)
	}
	if !y.Key().IsNil() {
		a.yieldPart(y, a.fn.yields[0], key)
	}
}

func (a *Analyzer) yieldPart(y ast.Yield, declared, given types.Type) {
	if isUnknown(declared) || declared.Kind() == types.KindNever {
		return
	}
	if a.accepts(declared, given) == acceptsAll {
		return
	}
	a.report(Issue{Code: InvalidYield, Span: y.Span(), subject: a.fn.subject, types: [2]types.Type{given, declared}})
}

func (a *Analyzer) echoed(e ast.Expr, s *scope) {
	a.convertsToString(a.expr(e, s), token.Echo.Text(), e.Span())
}

func (a *Analyzer) unsetOffset(e ast.Expr, s *scope) {
	outer := a.silence(offsetCodes)
	a.expr(e, s)
	a.silent = outer
}
