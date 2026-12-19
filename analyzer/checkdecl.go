package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const classOverride = "Override"

var (
	declarationCodes = codes(ExtendFinalClass, OverrideFinalMethod, UnimplementedAbstractMethod, IncompatibleParameterType,
		IncompatibleReturnType, InvalidOverrideAttribute, InvalidEnumCaseValue, MismatchingDocblockParamType, MismatchingDocblockReturnType,
		MissingTemplateParameter, NonExistentClass)
	signatureCodes = codes(MismatchingDocblockParamType, MismatchingDocblockReturnType)
)

func headOf(decl codex.ClassLike) ast.Span {
	return ast.Span{Start: decl.Span().Start, End: decl.NameSpan().End}
}

func memberHead(m codex.Member) ast.Span {
	return ast.Span{Start: m.Span().Start, End: max(m.Span().Start, m.NameSpan().End)}
}

func (a *Analyzer) declarations(k codex.Class, decl symbols.ClassDecl) {
	if !a.reports(declarationCodes) || k.Decl().Kind() == symbols.Trait {
		return
	}
	head := headOf(k.Decl())
	a.finalParent(k, head)
	a.inheritedGenerics(k, head)
	a.unimplemented(k, head)
	a.enumCases(k)
	for m := range k.Decl().Members() {
		switch {
		case m.Origin() != codex.Declared:
			a.memberGenerics(k, m, head)
			a.knownClasses(m, head)
		case m.Kind() == symbols.Method:
			look, ok := k.Method(m.Name())
			if !ok {
				continue
			}
			a.overrides(k, look, memberHead(m))
			a.docblockSignature(m, memberHead(m))
			a.memberGenerics(k, m, memberHead(m))
			a.knownClasses(m, memberHead(m))
		case m.Kind() == symbols.Property:
			if m.Flags()&symbols.Promoted == 0 {
				a.memberGenerics(k, m, memberHead(m))
			}
			a.knownClasses(m, memberHead(m))
		}
	}
	for _, member := range decl.Members.All() {
		if method, ok := ast.As[ast.Method](member); ok && a.marked(method.Attrs(), classOverride) {
			a.overrideAttribute(k, method)
		}
	}
}

func (a *Analyzer) knownClasses(m codex.Member, at ast.Span) {
	if !a.enabled.has(NonExistentClass) {
		return
	}
	for p := range m.Params() {
		where := at
		if p.Flags()&symbols.Promoted != 0 {
			where = p.Span()
		}
		a.typeClasses(subject{class: m.Name(), name: p.Name()}, where, p.Native(), p.DocType())
	}
	a.typeClasses(subject{class: m.Name()}, at, m.Native(), m.DocType())
}

func (a *Analyzer) typeClasses(where subject, at ast.Span, native, doc types.Type) {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.unknownFrom = mark
	native.Walk(a.visitUnknown)
	doc.Walk(a.visitUnknown)
	for _, t := range a.typeBuf[mark:] {
		a.report(Issue{Code: NonExistentClass, Span: at, subject: where, name: t.Class()})
	}
}

func (a *Analyzer) collectUnknown(t types.Type) bool {
	if t.Kind() != types.KindNamed || seenClass(a.typeBuf[a.unknownFrom:], t.Class()) {
		return true
	}
	if _, ok := a.cb.Class(t.Class()); !ok && a.expand(t).Kind() == types.KindNamed {
		a.typeBuf = append(a.typeBuf, t)
	}
	return true
}

func (a *Analyzer) finalParent(k codex.Class, head ast.Span) {
	parent := k.Decl().Parent()
	if parent == token.TextNone {
		return
	}
	if p, ok := a.cb.Class(parent); ok && p.Decl().Flags()&symbols.Final != 0 {
		a.report(named(ExtendFinalClass, head, p.Name()))
	}
}

func (a *Analyzer) ancestorMethod(anc codex.ClassLike, name string) (codex.Class, codex.Lookup, bool) {
	if anc.Kind() == symbols.Trait {
		return codex.Class{}, codex.Lookup{}, false
	}
	ak, ok := a.cb.Class(anc.Name())
	if !ok {
		return codex.Class{}, codex.Lookup{}, false
	}
	look, ok := ak.Method(name)
	if !ok || look.Visibility() == symbols.Private || look.Member().Origin() != codex.Declared || !strings.EqualFold(look.Declaring().Name(), anc.Name()) {
		return codex.Class{}, codex.Lookup{}, false
	}
	return ak, look, true
}

func (a *Analyzer) overrides(k codex.Class, look codex.Lookup, head ast.Span) {
	ctor := strings.EqualFold(look.Name(), token.TextConstructor)
	for anc := range k.Ancestors() {
		ak, parent, ok := a.ancestorMethod(anc, look.Name())
		if !ok {
			continue
		}
		if parent.Member().Flags()&symbols.Final != 0 {
			a.report(member(OverrideFinalMethod, head, ak.Name(), look.Name()))
		}
		if ctor && anc.Kind() == symbols.Class && parent.Member().Flags()&symbols.Abstract == 0 {
			continue
		}
		a.compatible(k, look, ak, parent, head)
	}
}

func (a *Analyzer) inContext(k, ak codex.Class, t types.Type) types.Type {
	if t.IsNil() {
		return t
	}
	var bind types.Mapping
	if types.HasTemplate(t) {
		args, _ := k.ArgsOf(ak.Name())
		bind = ak.Binding(a.arena, a.arena.Named(ak.Name(), types.Exact, args...))
	}
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch {
		case atom.Kind() == types.KindNamed && atom.Late() != types.Exact && strings.EqualFold(atom.Class(), ak.Name()):
			return a.arena.Named(k.Name(), atom.Late()), true
		case bind != nil:
			return bind(atom)
		}
		return types.Type{}, false
	})
}

func (a *Analyzer) checkable(t types.Type) bool {
	return !isUnknown(t) && !types.HasTemplate(t) && !a.anyOf(t, a.unknownClass)
}

func (a *Analyzer) unknownClass(atom types.Type) bool {
	if atom.Kind() != types.KindNamed {
		return unresolved(atom)
	}
	_, ok := a.cb.Class(atom.Class())
	return !ok
}

func (a *Analyzer) disjoint(x, y types.Type) bool {
	if !a.checkable(x) || !a.checkable(y) {
		return false
	}
	x, y = a.expand(x), a.expand(y)
	return a.accepts(x, y) == acceptsNone && a.accepts(y, x) == acceptsNone
}

func (a *Analyzer) compatible(k codex.Class, look codex.Lookup, ak codex.Class, parent codex.Lookup, head ast.Span) {
	subject := subject{class: k.Name(), name: look.Name()}
	if a.enabled.has(IncompatibleReturnType) {
		child, inherited := look.Type(a.arena), a.inContext(k, ak, parent.Type(a.arena))
		if a.disjoint(child, inherited) {
			a.report(Issue{Code: IncompatibleReturnType, Span: head, subject: subject, types: [2]types.Type{child, inherited}})
		}
	}
	if !a.enabled.has(IncompatibleParameterType) {
		return
	}
	m, p := look.Member(), parent.Member()
	for i := range min(m.NumParams(), p.NumParams()) {
		child, inherited := look.ParamType(a.arena, i), a.inContext(k, ak, parent.ParamType(a.arena, i))
		if a.disjoint(child, inherited) {
			a.report(Issue{Code: IncompatibleParameterType, Span: head, subject: subject, name: m.Param(i).Name(), types: [2]types.Type{child, inherited}})
		}
	}
}

func (a *Analyzer) marked(groups ast.Nodes[ast.AttributeGroup], class string) bool {
	for _, g := range groups.All() {
		for _, attr := range g.Attrs().All() {
			if r, ok := codex.ClassNamed(attr.Name(), a.src); ok && strings.EqualFold(strings.TrimPrefix(r.Name, namespaceSeparator), class) {
				return true
			}
		}
	}
	return false
}

func (a *Analyzer) overrideAttribute(k codex.Class, m ast.Method) {
	if !a.enabled.has(InvalidOverrideAttribute) {
		return
	}
	name := m.Name().Span().Text(a.src.Text)
	for anc := range k.Ancestors() {
		if _, _, ok := a.ancestorMethod(anc, name); ok {
			return
		}
	}
	a.report(member(InvalidOverrideAttribute, m.Name().Span(), k.Name(), name))
}

func (a *Analyzer) unimplemented(k codex.Class, head ast.Span) {
	decl := k.Decl()
	if !a.enabled.has(UnimplementedAbstractMethod) || decl.Kind() == symbols.Interface || decl.Kind() == symbols.Class && decl.Flags()&symbols.Abstract != 0 {
		return
	}
	for look := range k.Members() {
		m := look.Member()
		if m.Kind() != symbols.Method || m.Origin() != codex.Declared || !abstract(look) {
			continue
		}
		owner := look.Declaring().Name()
		if decl.Kind() == symbols.Enum && (strings.EqualFold(owner, codex.ClassUnitEnum) || strings.EqualFold(owner, codex.ClassBackedEnum)) {
			continue
		}
		if !a.implemented(k, look.Name()) {
			a.report(member(UnimplementedAbstractMethod, head, k.Name(), look.Name()))
		}
	}
}

func abstract(look codex.Lookup) bool {
	return look.Member().Flags()&symbols.Abstract != 0 || look.Declaring().Kind() == symbols.Interface
}

func (a *Analyzer) implemented(k codex.Class, name string) bool {
	for anc := range k.Ancestors() {
		if anc.Kind() == symbols.Interface {
			continue
		}
		ak, ok := a.cb.Class(anc.Name())
		if !ok {
			continue
		}
		if look, ok := ak.Method(name); ok && !abstract(look) {
			return true
		}
	}
	return false
}

func (a *Analyzer) enumCases(k codex.Class) {
	backing := k.Decl().Backing()
	if k.Decl().Kind() != symbols.Enum || backing.IsNil() || !a.enabled.has(InvalidEnumCaseValue) {
		return
	}
	for m := range k.Decl().Members() {
		if m.Kind() != symbols.Case {
			continue
		}
		if value := m.Value(); !isUnknown(value) && !a.check.Contains(backing, value) {
			a.report(typed(InvalidEnumCaseValue, m.NameSpan(), m.Name(), value))
		}
	}
}

func (a *Analyzer) docblockSignature(m codex.Member, head ast.Span) {
	if !a.reports(signatureCodes) {
		return
	}
	subject := subject{name: m.Name()}
	for i := range m.NumParams() {
		p := m.Param(i)
		if a.mismatched(p.Native(), p.DocType()) {
			a.report(Issue{Code: MismatchingDocblockParamType, Span: head, subject: subject, name: p.Name(), types: [2]types.Type{p.DocType(), p.Native()}})
		}
	}
	if a.mismatched(m.Native(), m.DocType()) {
		a.report(Issue{Code: MismatchingDocblockReturnType, Span: head, subject: subject, types: [2]types.Type{m.DocType(), m.Native()}})
	}
}

func (a *Analyzer) mismatched(native, doc types.Type) bool {
	if isUnknown(native) || isUnknown(doc) || a.anyOf(doc, a.unknownClass) {
		return false
	}
	doc = a.arena.Map(a.arena.Import(doc), func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindTemplate {
			return types.Type{}, false
		}
		return a.orMixed(atom.Bound()), true
	})
	return a.accepts(a.arena.Import(native), doc) == acceptsNone
}
