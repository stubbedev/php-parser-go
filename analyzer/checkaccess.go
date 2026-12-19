package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type vantage uint8

const (
	vantageUnknown vantage = iota
	vantageOutside
	vantageClass
)

func (a *Analyzer) vantage() vantage {
	switch {
	case a.fn.inClass && a.fn.class.Decl().Kind() == symbols.Trait:
		return vantageUnknown
	case a.fn.inClass:
		return vantageClass
	case a.fn.subject.name == token.TextFunction:
		return vantageUnknown
	}
	return vantageOutside
}

type visibilityQuery struct {
	receiver codex.Class
	owner    codex.ClassLike
	kind     symbols.MemberKind
	name     string
}

func (a *Analyzer) visible(q visibilityQuery, v symbols.Visibility) bool {
	if v == symbols.Public {
		return true
	}
	switch a.vantage() {
	case vantageUnknown:
		return true
	case vantageOutside:
		return false
	}
	scope := a.fn.class
	if q.owner.Kind() == symbols.Trait {
		return scope.Extends(q.owner.Name()) || q.receiver.Extends(scope.Name())
	}
	if v == symbols.Private {
		return strings.EqualFold(scope.Name(), q.owner.Name())
	}
	if scope.Extends(q.owner.Name()) || a.cb.Extends(q.owner.Name(), scope.Name()) {
		return true
	}
	for anc := range q.receiver.Ancestors() {
		if scope.Extends(anc.Name()) && declaresMember(anc, q.kind, q.name) {
			return true
		}
	}
	return false
}

func declaresMember(c codex.ClassLike, kind symbols.MemberKind, name string) bool {
	for m := range c.Members() {
		if m.Kind() == kind && memberNamed(kind, m.Name(), name) {
			return true
		}
	}
	return false
}

func memberNamed(kind symbols.MemberKind, x, y string) bool {
	if kind == symbols.Method {
		return strings.EqualFold(x, y)
	}
	return x == y
}

func (a *Analyzer) hidden(q visibilityQuery, v symbols.Visibility, magic string) bool {
	if a.visible(q, v) {
		return false
	}
	_, ok := q.receiver.Method(magic)
	return !ok
}

func (a *Analyzer) methodAccess(k codex.Class, look codex.Lookup, at ast.Span) {
	q := visibilityQuery{receiver: k, owner: look.Declaring(), kind: symbols.Method, name: look.Name()}
	if a.enabled.has(InaccessibleMethod) && a.hidden(q, look.Visibility(), token.TextCall) {
		a.report(member(InaccessibleMethod, at, k.Name(), look.Name()))
	}
}

func (a *Analyzer) propertyAccess(k codex.Class, look codex.Lookup, kind accessKind, at ast.Span) {
	v, magic := look.Visibility(), token.TextGet
	if kind == propertyWrite {
		v, magic = look.Member().SetVisibility(), token.TextSet
	}
	q := visibilityQuery{receiver: k, owner: look.Declaring(), kind: symbols.Property, name: look.Name()}
	if a.enabled.has(InaccessibleProperty) && a.hidden(q, v, magic) {
		a.report(member(InaccessibleProperty, at, k.Name(), look.Name()))
	}
}

func (a *Analyzer) constantAccess(k codex.Class, look codex.Lookup, at ast.Span) {
	q := visibilityQuery{receiver: k, owner: look.Declaring(), kind: symbols.Constant, name: look.Name()}
	if a.enabled.has(InaccessibleClassConstant) && !a.visible(q, look.Visibility()) {
		a.report(member(InaccessibleClassConstant, at, k.Name(), look.Name()))
	}
}

func (a *Analyzer) staticAccess(k codex.Class, look codex.Lookup, at ast.Span, s *scope) {
	if look.Member().Flags()&symbols.Static != 0 || !a.enabled.has(StaticCallToInstanceMethod) {
		return
	}
	switch a.vantage() {
	case vantageUnknown:
		return
	case vantageClass:
		if _, this := s.get(thisVariable); this && a.fn.class.Extends(k.Name()) {
			return
		}
	}
	a.report(member(StaticCallToInstanceMethod, at, k.Name(), look.Name()))
}

func (a *Analyzer) readonlyWrite(k codex.Class, look codex.Lookup, object ast.Expr, at ast.Span) {
	m := look.Member()
	if m.Flags()&symbols.Readonly == 0 && look.Declaring().Flags()&symbols.Readonly == 0 || !a.enabled.has(ReadonlyPropertyWrite) {
		return
	}
	switch a.vantage() {
	case vantageUnknown:
		return
	case vantageClass:
		if !a.fn.class.Extends(look.Declaring().Name()) {
			break
		}
		if a.initializing(object) {
			return
		}
	}
	a.report(member(ReadonlyPropertyWrite, at, k.Name(), look.Name()))
}

func (a *Analyzer) initializing(object ast.Expr) bool {
	v, ok := ast.As[ast.Variable](object)
	if !ok || variableName(v, a.src.Text) != thisVariable {
		return true
	}
	name := a.fn.subject.name
	return strings.EqualFold(name, token.TextConstructor) || strings.EqualFold(name, token.TextCloneMethod) || name == token.TextFunction
}

func (a *Analyzer) namedArguments(c callee, args []argument) {
	if !a.enabled.has(InvalidNamedArgument) {
		return
	}
	for _, p := range c.params {
		if p.flags&symbols.Variadic != 0 || p.name == token.TextNone {
			return
		}
	}
	for _, arg := range args {
		if arg.name == token.TextNone || arg.unpack {
			continue
		}
		if _, ok := c.paramFor(0, arg.name); !ok {
			a.report(member(InvalidNamedArgument, arg.span, c.subject.String(), arg.name))
		}
	}
}

func (a *Analyzer) instantiable(k codex.Class, late types.Late, at ast.Span) {
	if late == types.Static {
		return
	}
	decl := k.Decl()
	switch {
	case decl.Kind() == symbols.Interface:
		a.report(named(InterfaceInstantiation, at, k.Name()))
	case decl.Kind() == symbols.Enum:
		a.report(named(EnumInstantiation, at, k.Name()))
	case decl.Kind() == symbols.Class && decl.Flags()&symbols.Abstract != 0:
		a.report(named(AbstractInstantiation, at, k.Name()))
	}
}
