package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

var notObjects = map[types.Kind]bool{
	types.KindBool: true, types.KindTrue: true, types.KindFalse: true, types.KindInt: true, types.KindIntLit: true,
	types.KindFloat: true, types.KindFloatLit: true, types.KindString: true, types.KindStringLit: true,
	types.KindClassString: true, types.KindClassStringLit: true, types.KindScalar: true, types.KindNumeric: true,
	types.KindArrayKey: true, types.KindResource: true, types.KindArray: true, types.KindList: true, types.KindShape: true,
	types.KindVoid: true,
}

type argument struct {
	name     string
	typ      types.Type
	unpack   bool
	span     ast.Span
	variable string
}

type written struct {
	variable string
	typ      types.Type
}

type parameter struct {
	name  string
	typ   types.Type
	out   types.Type
	def   types.Type
	flags symbols.Flags
}

type callee struct {
	name     string
	params   []parameter
	returns  types.Type
	receiver types.Type
	class    types.Mapping
	extra    bool
}

type bound struct {
	template types.Type
	value    types.Type
}

func (a *Analyzer) arguments(list ast.ArgList, s *scope, params []parameter) []argument {
	out := make([]argument, 0, list.Args().Len())
	for i, arg := range list.Args().All() {
		at := argument{unpack: arg.Unpack(), span: arg.Span()}
		if !arg.Name().IsNil() {
			at.name = arg.Name().Span().Text(a.src.Text)
		}
		if v, ok := ast.As[ast.Variable](arg.Value()); ok && byRef(params, i, at.name) {
			at.variable = variableName(v, a.src.Text)
			if _, defined := s.get(at.variable); !defined {
				s.set(at.variable, a.arena.Mixed(types.MixedAny))
			}
		}
		at.typ = a.expr(arg.Value(), s)
		out = append(out, at)
	}
	return out
}

func byRef(params []parameter, i int, name string) bool {
	p, ok := callee{params: params}.paramFor(i, name)
	return ok && p.flags&symbols.ByRef != 0
}

func (a *Analyzer) args(list ast.ArgList, s *scope) {
	if !list.IsNil() {
		a.arguments(list, s, nil)
	}
}

func (a *Analyzer) invoke(c callee, args []argument, at ast.Span) (types.Type, []bound) {
	matched := a.pair(c, args, at)
	var binds []bound
	for _, m := range matched {
		a.infer(m.param.typ, m.arg.typ, &binds)
	}
	for _, m := range matched {
		want := a.bindParam(m.param.typ, binds, c)
		switch a.accepts(want, m.arg.typ) {
		case acceptsNone:
			a.report(InvalidArgument, m.arg.span, msgInvalidArgument, m.param.name, c.name, want, m.arg.typ)
		case acceptsSome:
			a.report(PossiblyInvalidArgument, m.arg.span, msgInvalidArgument, m.param.name, c.name, want, m.arg.typ)
		}
	}
	for _, m := range matched {
		if m.param.flags&symbols.ByRef == 0 || m.arg.variable == token.TextNone {
			continue
		}
		out := m.param.out
		if out.IsNil() {
			out = m.param.typ
		}
		a.outs = append(a.outs, written{m.arg.variable, a.bind(out, binds, c)})
	}
	if c.returns.IsNil() {
		return types.Type{}, binds
	}
	return a.cb.Expand(a.arena, a.conditionals(a.bind(c.returns, binds, c), c, matched)), binds
}

func (a *Analyzer) conditionals(t types.Type, c callee, matched []pairing) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindConditional {
			return types.Type{}, false
		}
		subject := atom.Subject()
		if subject.Kind() == types.KindParamRef {
			subject = a.argumentOf(subject.Name(), c, matched)
		}
		then, otherwise := a.conditionals(atom.Then(), c, matched), a.conditionals(atom.Else(), c, matched)
		if atom.Negated() {
			then, otherwise = otherwise, then
		}
		switch {
		case isUnknown(subject) || subject.Kind() == types.KindTemplate:
			return a.arena.Union(then, otherwise), true
		case a.check.Contains(atom.Target(), subject):
			return then, true
		case !a.anyOf(subject, func(x types.Type) bool { return a.check.Contains(atom.Target(), x) }):
			return otherwise, true
		}
		return a.arena.Union(then, otherwise), true
	})
}

type pairing struct {
	param parameter
	arg   argument
}

func (a *Analyzer) pair(c callee, args []argument, at ast.Span) []pairing {
	var out []pairing
	required, variadic, unpacked := 0, false, false
	for _, p := range c.params {
		if p.flags&symbols.Optional == 0 {
			required++
		}
		variadic = variadic || p.flags&symbols.Variadic != 0
	}
	given := 0
	for i, arg := range args {
		if arg.unpack {
			unpacked = true
			continue
		}
		given++
		p, ok := c.paramFor(i, arg.name)
		if ok {
			out = append(out, pairing{p, arg})
		}
	}
	switch {
	case unpacked:
	case given < required:
		a.report(TooFewArguments, at, msgTooFewArguments, c.name, required, given)
	case !variadic && !c.extra && given > len(c.params):
		a.report(TooManyArguments, at, msgTooManyArguments, c.name, len(c.params), given)
	}
	return out
}

func (c callee) paramFor(i int, name string) (parameter, bool) {
	if name != token.TextNone {
		for _, p := range c.params {
			if p.name == name {
				return p, true
			}
		}
		return parameter{}, false
	}
	if i < len(c.params) {
		return c.params[i], true
	}
	if n := len(c.params); n > 0 && c.params[n-1].flags&symbols.Variadic != 0 {
		return c.params[n-1], true
	}
	return parameter{}, false
}

func sameTemplate(x, y types.Type) bool { return x.Name() == y.Name() && x.Owner() == y.Owner() }

func (a *Analyzer) bindTo(binds *[]bound, template, value types.Type) {
	if isUnknown(value) {
		return
	}
	value = a.generalize(value)
	for i, b := range *binds {
		if sameTemplate(b.template, template) {
			(*binds)[i].value = a.arena.Union(b.value, value)
			return
		}
	}
	*binds = append(*binds, bound{template, value})
}

func (a *Analyzer) generalize(t types.Type) types.Type {
	ar := a.arena
	return ar.Map(t, func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindIntLit:
			return ar.Int(), true
		case types.KindFloatLit:
			return ar.Float(), true
		case types.KindStringLit:
			return ar.String(0), true
		case types.KindTrue, types.KindFalse:
			return ar.Bool(), true
		case types.KindShape:
			key, value := a.keyValue(atom)
			size := types.MaybeEmpty
			if atom.NonEmpty() {
				size = types.NonEmptySize
			}
			if atom.IsList() {
				return ar.List(a.generalize(value), size), true
			}
			return ar.Array(a.generalize(key), a.generalize(value), size), true
		}
		return types.Type{}, false
	})
}

func (a *Analyzer) infer(param, arg types.Type, binds *[]bound) {
	if param.IsNil() || isUnknown(arg) {
		return
	}
	switch param.Kind() {
	case types.KindTemplate:
		a.bindTo(binds, param, arg)
	case types.KindUnion:
		a.inferUnion(param, arg, binds)
	case types.KindNamed:
		for i := range arg.NumAtoms() {
			atom := arg.Atom(i)
			if atom.Kind() != types.KindNamed {
				continue
			}
			lifted, ok := a.cb.Lift(a.arena, atom, param.Class())
			if !ok {
				continue
			}
			for j := range min(param.Len(), lifted.Len()) {
				a.infer(param.At(j), lifted.At(j), binds)
			}
		}
	case types.KindArray, types.KindIterable:
		key, value := a.keyValue(arg)
		a.infer(param.Key(), key, binds)
		a.infer(param.Value(), value, binds)
	case types.KindList:
		_, value := a.keyValue(arg)
		a.infer(param.Value(), value, binds)
	case types.KindClassString:
		for i := range arg.NumAtoms() {
			switch atom := arg.Atom(i); atom.Kind() {
			case types.KindClassStringLit:
				a.infer(param.Of(), a.arena.Named(atom.Class(), types.Exact), binds)
			case types.KindClassString:
				a.infer(param.Of(), atom.Of(), binds)
			}
		}
	case types.KindCallable:
		a.inferCallable(param, arg, binds)
	}
}

func (a *Analyzer) argumentOf(name string, c callee, matched []pairing) types.Type {
	for _, m := range matched {
		if m.param.name == name {
			return m.arg.typ
		}
	}
	for _, p := range c.params {
		if p.name == name {
			return p.def
		}
	}
	return types.Type{}
}

func (a *Analyzer) inferUnion(param, arg types.Type, binds *[]bound) {
	var template types.Type
	templates := 0
	for i := range param.NumAtoms() {
		if atom := param.Atom(i); atom.Kind() == types.KindTemplate {
			template, templates = atom, templates+1
		}
	}
	if templates != 1 {
		for i := range param.NumAtoms() {
			a.infer(param.Atom(i), arg, binds)
		}
		return
	}
	rest := a.without(param, types.KindTemplate)
	a.bindTo(binds, template, a.filter(arg, func(atom types.Type) bool { return !a.check.Contains(rest, atom) }))
}

func (a *Analyzer) inferCallable(param, arg types.Type, binds *[]bound) {
	for i := range arg.NumAtoms() {
		atom := arg.Atom(i)
		if atom.Kind() != types.KindCallable || !atom.HasSignature() || !param.HasSignature() {
			continue
		}
		for j := range min(param.Len(), atom.Len()) {
			a.infer(param.At(j).ParamType(), atom.At(j).ParamType(), binds)
		}
		a.infer(param.Return(), atom.Return(), binds)
	}
}

func (a *Analyzer) bindParam(t types.Type, binds []bound, c callee) types.Type {
	return a.bindWith(t, binds, c, func(types.Type) types.Type { return a.arena.Mixed(types.MixedAny) })
}

func (a *Analyzer) bind(t types.Type, binds []bound, c callee) types.Type {
	return a.bindWith(t, binds, c, func(template types.Type) types.Type { return a.orMixed(template.Bound()) })
}

func (a *Analyzer) bindWith(t types.Type, binds []bound, c callee, unresolved func(types.Type) types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindTemplate:
			for _, b := range binds {
				if sameTemplate(b.template, atom) {
					return b.value, true
				}
			}
			if c.class != nil {
				if v, ok := c.class(atom); ok {
					return v, true
				}
			}
			return unresolved(atom), true
		case types.KindNamed:
			if atom.Late() != types.Exact && !c.receiver.IsNil() {
				return c.receiver, true
			}
		}
		return types.Type{}, false
	})
}

func (a *Analyzer) lookupParams(look codex.Lookup) []parameter {
	var out []parameter
	i := 0
	for p := range look.Params() {
		out = append(out, parameter{name: p.Name(), typ: look.ParamType(a.arena, i), out: p.Out(), def: p.Default(), flags: p.Flags()})
		i++
	}
	return out
}

func (a *Analyzer) call(c ast.Call, s *scope) types.Type {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		callable := a.expr(c.Callee(), s)
		return a.callValue(callable, a.arguments(c.Args(), s, nil), c.Span())
	}
	fn, name, ok := a.function(fetch.Name())
	if !ok {
		a.args(c.Args(), s)
		a.report(NonExistentFunction, fetch.Span(), msgNonExistentFunction, name)
		return types.Type{}
	}
	var params []parameter
	for p := range fn.Params() {
		params = append(params, parameter{name: p.Name(), typ: p.Type(), out: p.Out(), def: p.Default(), flags: p.Flags()})
	}
	args := a.arguments(c.Args(), s, params)
	if c.Args().RestPlaceholder() {
		return a.firstClass()
	}
	t, _ := a.invoke(callee{name: fn.Name(), params: params, returns: fn.Type(), extra: fn.Body()&codex.ReadsArguments != 0}, args, c.Span())
	return t
}

func (a *Analyzer) function(name ast.Name) (codex.Member, string, bool) {
	text := name.Span().Text(a.src.Text)
	r, ok := a.src.Names.Lookup(name.ID())
	if !ok {
		fn, found := a.cb.Function(text)
		return fn, text, found
	}
	if fn, found := a.cb.Function(r.Name); found {
		return fn, r.Name, true
	}
	if r.Fallback {
		fn, found := a.cb.Function(r.Global())
		return fn, r.Global(), found
	}
	return codex.Member{}, r.Name, false
}

func (a *Analyzer) callValue(callable types.Type, args []argument, at ast.Span) types.Type {
	if callable.Kind() != types.KindCallable || !callable.HasSignature() {
		return types.Type{}
	}
	params := make([]parameter, 0, callable.Len())
	for i := range callable.Len() {
		p := callable.At(i)
		var flags symbols.Flags
		if p.Optional() {
			flags |= symbols.Optional
		}
		if p.Variadic() {
			flags |= symbols.Variadic | symbols.Optional
		}
		params = append(params, parameter{name: p.Name(), typ: p.ParamType(), flags: flags})
	}
	t, _ := a.invoke(callee{name: callable.String(), params: params, returns: callable.Return()}, args, at)
	return t
}

func (a *Analyzer) class(ref ast.Expr, s *scope) (codex.ClassRef, codex.Class, bool) {
	r, ok := codex.ClassOf(ref, a.src)
	if !ok {
		if !classKeyword(ref, a.src.Text) {
			a.expr(ref, s)
		}
		return codex.ClassRef{}, codex.Class{}, false
	}
	k, found := a.cb.Class(r.Name)
	if !found {
		a.report(NonExistentClass, ref.Span(), msgNonExistentClass, r.Name)
	}
	return r, k, found
}

func classKeyword(e ast.Expr, src string) bool {
	fetch, ok := ast.As[ast.ConstFetch](e)
	if !ok {
		return false
	}
	switch strings.ToLower(fetch.Name().Span().Text(src)) {
	case token.TextSelf, token.TextStatic, token.TextParent:
		return true
	}
	return false
}

func (a *Analyzer) classExpr(ref ast.Expr, s *scope) { a.class(ref, s) }

func (a *Analyzer) className(name ast.Name) (string, bool) {
	r, ok := codex.ClassNamed(name, a.src)
	if !ok {
		return token.TextNone, false
	}
	if _, found := a.cb.Class(r.Name); !found {
		a.report(NonExistentClass, name.Span(), msgNonExistentClass, r.Name)
	}
	return r.Name, true
}

func (a *Analyzer) newExpr(n ast.New, s *scope) types.Type {
	if !n.Anonymous().IsNil() {
		a.args(n.Args(), s)
		return a.arena.Object()
	}
	ref, k, ok := a.class(n.Class(), s)
	if !ok {
		a.args(n.Args(), s)
		return types.Type{}
	}
	args := a.arguments(n.Args(), s, a.methodParams(a.arena.Named(k.Name(), types.Exact), token.TextConstructor))
	object := a.arena.Named(k.Name(), ref.Late)
	ctor, ok := k.Method(token.TextConstructor)
	if !ok {
		return object
	}
	_, binds := a.invoke(callee{name: k.Name() + memberSeparator + ctor.Name(), params: a.lookupParams(ctor), receiver: object}, args, n.Span())
	var inferred []types.Type
	for t := range k.Decl().Templates() {
		value := a.arena.Mixed(types.MixedAny)
		for _, b := range binds {
			if b.template.Name() == t.Name() && strings.EqualFold(b.template.Owner(), k.Name()) {
				value = b.value
			}
		}
		inferred = append(inferred, value)
	}
	if len(binds) == 0 {
		return object
	}
	return a.arena.Named(k.Name(), ref.Late, inferred...)
}

func memberName(e ast.Expr, src string) (string, bool) {
	if e.Kind() != ast.KindIdentifierExpr {
		return token.TextNone, false
	}
	return e.Span().Text(src), true
}

func (a *Analyzer) receivers(object types.Type) []types.Type {
	var out []types.Type
	for i := range object.NumAtoms() {
		atom := object.Atom(i)
		switch atom.Kind() {
		case types.KindTemplate:
			if bound := atom.Bound(); !bound.IsNil() {
				out = append(out, a.receivers(bound)...)
				continue
			}

		case types.KindConditional:
			out = append(out, a.receivers(atom.Then())...)
			out = append(out, a.receivers(atom.Else())...)
			continue
		}
		out = append(out, atom)
	}
	return out
}

func (a *Analyzer) methodCall(m ast.MethodCall, s *scope) types.Type {
	object := a.expr(m.Object(), s)
	name, ok := memberName(m.Name(), a.src.Text)
	if !ok {
		a.expr(m.Name(), s)
		a.args(m.Args(), s)
		return types.Type{}
	}
	args := a.arguments(m.Args(), s, a.methodParams(object, name))
	if m.Args().RestPlaceholder() {
		return a.firstClass()
	}
	return a.onObjects(object, m.Nullsafe(), m.Span(), access{
		name: name, null: NullMethodCall, possiblyNull: PossiblyNullMethodCall, invalid: InvalidMethodCall,
		nullMsg: msgNullMethodCall, possiblyNullMsg: msgPossiblyNullMethodCall, invalidMsg: msgInvalidMethodCall,
		member: func(k codex.Class, receiver types.Type) (types.Type, bool) {
			return a.callMethod(k, receiver, name, args, m.Span())
		},
		has: func(k codex.Class) bool {
			_, ok := k.Method(name)
			return ok
		},
	})
}

type access struct {
	name                                 string
	null, possiblyNull, invalid          Code
	nullMsg, possiblyNullMsg, invalidMsg string
	member                               func(codex.Class, types.Type) (types.Type, bool)
	has                                  func(codex.Class) bool
}

func (a *Analyzer) onObjects(object types.Type, nullsafe bool, at ast.Span, x access) types.Type {
	if isUnknown(object) {
		return types.Type{}
	}
	var results []types.Type
	var invalid types.Type
	nulls, others := 0, 0
	for _, atom := range a.receivers(object) {
		switch atom.Kind() {
		case types.KindNull:
			nulls++
			continue
		case types.KindNamed, types.KindEnumCase, types.KindIntersection:
		case types.KindCallable:
			if atom.Form() != types.Closure {
				invalid = atom
			}
			others++
			continue
		case types.KindObject, types.KindMixed, types.KindObjectShape:
			return types.Type{}
		default:
			if !notObjects[atom.Kind()] {
				return types.Type{}
			}
			invalid = atom
			continue
		}
		others++
		t, ok := a.onObject(atom, x)
		if !ok {
			return types.Type{}
		}
		results = append(results, t)
	}
	if !invalid.IsNil() && others == 0 {
		a.report(x.invalid, at, x.invalidMsg, x.name, object)
		return types.Type{}
	}
	switch {
	case nulls > 0 && nullsafe:
		results = append(results, a.arena.Null())
	case nulls > 0 && others == 0:
		a.report(x.null, at, x.nullMsg, x.name)
	case nulls > 0:
		a.report(x.possiblyNull, at, x.possiblyNullMsg, x.name, object)
	}
	return a.arena.Union(results...)
}

func (a *Analyzer) onObject(atom types.Type, x access) (types.Type, bool) {
	if atom.Kind() == types.KindIntersection {
		for i := range atom.Len() {
			part := atom.At(i)
			if part.Kind() != types.KindNamed || !a.hasMember(part.Class(), x) {
				continue
			}
			return a.onObject(part, x)
		}
		return types.Type{}, false
	}
	k, ok := a.cb.Class(atom.Class())
	if !ok {
		return types.Type{}, false
	}
	receiver := atom
	if atom.Kind() == types.KindEnumCase {
		receiver = a.arena.Named(atom.Class(), types.Exact)
	}
	return x.member(k, receiver)
}

func (a *Analyzer) hasMember(class string, x access) bool {
	k, ok := a.cb.Class(class)
	return ok && x.has(k)
}

func (a *Analyzer) callMethod(k codex.Class, receiver types.Type, name string, args []argument, at ast.Span) (types.Type, bool) {
	look, ok := k.Method(name)
	if !ok {
		if _, magic := k.Method(token.TextCall); !magic && !open(k) {
			a.report(NonExistentMethod, at, msgNonExistentMethod, k.Name(), name)
		}
		return types.Type{}, false
	}
	t, _ := a.invoke(a.methodCallee(k, look, receiver), args, at)
	return t, true
}

func (a *Analyzer) methodParams(object types.Type, name string) []parameter {
	for _, atom := range a.receivers(object) {
		if atom.Kind() != types.KindNamed {
			continue
		}
		if k, ok := a.cb.Class(atom.Class()); ok {
			if look, ok := k.Method(name); ok {
				return a.lookupParams(look)
			}
		}
	}
	return nil
}

func open(k codex.Class) bool { return k.Decl().Kind() == symbols.Trait }

func (a *Analyzer) methodCallee(k codex.Class, look codex.Lookup, receiver types.Type) callee {
	return callee{
		name: k.Name() + memberSeparator + look.Name(), params: a.lookupParams(look), returns: look.Type(a.arena),
		receiver: receiver, class: k.Binding(a.arena, receiver), extra: look.Member().Body()&codex.ReadsArguments != 0,
	}
}

func (a *Analyzer) staticCall(c ast.StaticCall, s *scope) types.Type {
	ref, k, ok := a.class(c.Class(), s)
	name, named := memberName(c.Name(), a.src.Text)
	if !ok || !named {
		a.args(c.Args(), s)
		return types.Type{}
	}
	args := a.arguments(c.Args(), s, a.methodParams(a.arena.Named(k.Name(), types.Exact), name))
	receiver := a.arena.Named(k.Name(), ref.Late)
	if this, ok := s.get(thisVariable); ok && ref.Late == types.Exact && k.Extends(a.src.In.Self) {
		receiver = this.typ
	}
	look, found := k.Method(name)
	if !found {
		if _, magic := k.Method(token.TextCallStatic); !magic && !open(k) {
			a.report(NonExistentMethod, c.Span(), msgNonExistentMethod, k.Name(), name)
		}
		return types.Type{}
	}
	if c.Args().RestPlaceholder() {
		return a.firstClass()
	}
	t, _ := a.invoke(a.methodCallee(k, look, receiver), args, c.Span())
	return t
}

func (a *Analyzer) firstClass() types.Type {
	return a.arena.Callable(types.CallableSpec{Form: types.Closure})
}

func (a *Analyzer) propertyFetch(p ast.PropertyFetch, s *scope) types.Type {
	object := a.expr(p.Object(), s)
	if key, ok := a.pathKey(p.Expr()); ok {
		if known, ok := s.get(key); ok {
			return known.typ
		}
	}
	name, ok := memberName(p.Name(), a.src.Text)
	if !ok {
		a.expr(p.Name(), s)
		return types.Type{}
	}
	return a.onObjects(object, p.Nullsafe(), p.Span(), access{
		name: name, null: NullPropertyAccess, possiblyNull: PossiblyNullPropertyAccess, invalid: InvalidPropertyAccess,
		nullMsg: msgNullPropertyAccess, possiblyNullMsg: msgPossiblyNullPropertyRead, invalidMsg: msgInvalidPropertyAccess,
		member: func(k codex.Class, receiver types.Type) (types.Type, bool) {
			return a.property(k, receiver, name, p.Span())
		},
		has: func(k codex.Class) bool {
			_, ok := k.Property(name)
			return ok
		},
	})
}

func (a *Analyzer) property(k codex.Class, receiver types.Type, name string, at ast.Span) (types.Type, bool) {
	look, ok := k.Property(name)
	if !ok {
		if t, ok := a.enumProperty(k, name); ok {
			return t, true
		}
		if _, magic := k.Method(token.TextGet); !magic && k.Decl().Kind() != symbols.Interface && !open(k) && !strings.EqualFold(k.Name(), classStdClass) {
			a.report(NonExistentProperty, at, msgNonExistentProperty, k.Name(), name)
		}
		return types.Type{}, false
	}
	return a.bind(look.Type(a.arena), nil, callee{receiver: receiver, class: k.Binding(a.arena, receiver)}), true
}

func (a *Analyzer) enumProperty(k codex.Class, name string) (types.Type, bool) {
	if !k.Extends(codex.ClassUnitEnum) {
		return types.Type{}, false
	}
	switch {
	case name == enumName:
		return a.arena.String(types.NonEmpty), true
	case name == enumValue && k.Extends(codex.ClassBackedEnum):
		return a.cb.Expand(a.arena, a.arena.Operator(types.ValueOf, a.arena.Named(k.Name(), types.Exact))), true
	}
	return types.Type{}, false
}

func (a *Analyzer) staticPropertyFetch(p ast.StaticPropertyFetch, s *scope) types.Type {
	_, k, ok := a.class(p.Class(), s)
	v, isVariable := ast.As[ast.Variable](p.Name())
	if !ok || !isVariable {
		return types.Type{}
	}
	t, _ := a.property(k, a.arena.Named(k.Name(), types.Exact), variableName(v, a.src.Text), p.Span())
	return t
}

func (a *Analyzer) classConstFetch(c ast.ClassConstFetch, s *scope) types.Type {
	ref, k, ok := a.class(c.Class(), s)
	name, named := memberName(c.Name(), a.src.Text)
	if !ok || !named {
		return types.Type{}
	}
	if strings.EqualFold(name, token.TextClass) {
		if ref.Late != types.Exact {
			return a.arena.ClassString(types.AnyClass, a.arena.Named(k.Name(), ref.Late))
		}
		return a.arena.ClassStringLit(k.Name())
	}
	if _, isCase := k.Case(name); isCase {
		return a.arena.EnumCase(k.Name(), name)
	}
	look, found := k.Constant(name)
	if !found {
		a.report(NonExistentClassConstant, c.Span(), msgNonExistentClassConstant, k.Name(), name)
		return types.Type{}
	}
	return a.cb.Expand(a.arena, look.Type(a.arena))
}

func (a *Analyzer) constFetch(c ast.ConstFetch) types.Type {
	text := c.Name().Span().Text(a.src.Text)
	switch strings.ToLower(text) {
	case token.TextTrue:
		return a.arena.True()
	case token.TextFalse:
		return a.arena.False()
	case token.TextNull:
		return a.arena.Null()
	}
	name := text
	if r, ok := a.src.Names.Lookup(c.Name().ID()); ok {
		name = r.Name
		if _, found := a.cb.Constant(name); !found && r.Fallback {
			name = r.Global()
		}
	}
	k, found := a.cb.Constant(name)
	if !found {
		a.report(NonExistentConstant, c.Span(), msgNonExistentConstant, name)
		return types.Type{}
	}
	return a.cb.Expand(a.arena, k.Type())
}
