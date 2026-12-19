package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

func notObject(k types.Kind) bool {
	switch k {
	case types.KindBool, types.KindTrue, types.KindFalse, types.KindInt, types.KindIntLit, types.KindFloat, types.KindFloatLit,
		types.KindString, types.KindStringLit, types.KindClassString, types.KindClassStringLit, types.KindScalar, types.KindNumeric,
		types.KindArrayKey, types.KindResource, types.KindArray, types.KindList, types.KindShape, types.KindVoid:
		return true
	}
	return false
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
	subject  subject
	params   []parameter
	returns  types.Type
	receiver types.Type
	class    codex.Class
	extra    bool
}

type bound struct {
	template types.Type
	value    types.Type
	raw      types.Type
}

type declared struct {
	member   codex.Member
	look     codex.Lookup
	class    codex.Class
	receiver types.Type
	name     string
	at       ast.Span
	kind     CallKind
	ok       bool
}

func (a *Analyzer) declaredMethod(kind CallKind, k codex.Class, receiver types.Type, name string, at ast.Span) declared {
	d := declared{class: k, receiver: receiver, name: name, at: at, kind: kind}
	if look, ok := k.Method(name); ok {
		d.member, d.look, d.ok = look.Member(), look, true
	}
	return d
}

func (d declared) callee() Callee {
	if d.kind == FunctionCall {
		return Callee{Name: d.name}
	}
	return Callee{Class: d.class.Name(), Name: d.name}
}

func (a *Analyzer) declaredParams(d declared) []parameter {
	if d.kind == FunctionCall {
		return a.memberParams(d.member)
	}
	return a.lookupParams(d.class, d.look)
}

func (d declared) byRef(i int, name string) bool {
	if !d.ok {
		return true
	}
	n := d.member.NumParams()
	if name != token.TextNone {
		for j := range n {
			if p := d.member.Param(j); p.Name() == name {
				return p.Flags()&symbols.ByRef != 0
			}
		}
		return false
	}
	switch {
	case i < n:
		return d.member.Param(i).Flags()&symbols.ByRef != 0
	case n > 0:
		flags := d.member.Param(n - 1).Flags()
		return flags&symbols.Variadic != 0 && flags&symbols.ByRef != 0
	}
	return false
}

func (a *Analyzer) arguments(list ast.ArgList, s *scope, d declared) []argument {
	mark := len(a.argBuf)
	for i, arg := range list.Args().All() {
		at := argument{unpack: arg.Unpack(), span: arg.Span()}
		if !arg.Name().IsNil() {
			at.name = arg.Name().Span().Text(a.src.Text)
		}
		if k := arg.Value().Kind(); k == ast.KindClosure || k == ast.KindArrowFunction {
			a.closureThis = a.boundThis(d, i, at.name, a.argBuf[mark:])
		}
		v, isVariable := ast.As[ast.Variable](arg.Value())
		switch {
		case isVariable && d.byRef(i, at.name):
			at.variable = variableName(v, a.src.Text)
			at.typ = a.reference(v, at.variable, s)
		case d.byRef(i, at.name):
			outer := a.silence(offsetCodes)
			at.typ = a.expr(arg.Value(), s)
			a.silent = outer
		default:
			at.typ = a.expr(arg.Value(), s)
		}
		a.argBuf = append(a.argBuf, at)
	}
	return a.argBuf[mark:len(a.argBuf):len(a.argBuf)]
}

func (a *Analyzer) boundThis(d declared, i int, name string, prior []argument) types.Type {
	if t, ok := a.extendedThis(d, i, prior); ok {
		return t
	}
	if !d.ok {
		return types.Type{}
	}
	c := callee{params: a.declaredParams(d), receiver: d.receiver}
	j, ok := c.paramIndex(i, name)
	if !ok {
		return types.Type{}
	}
	this := a.closureThisOf(d, j)
	if this.IsNil() {
		return types.Type{}
	}
	if d.kind != FunctionCall && !d.receiver.IsNil() {
		c.class = d.class
	}
	var binds []bound
	for j, arg := range prior {
		if q, ok := c.paramFor(j, arg.name); ok && !arg.unpack {
			a.infer(q.typ, arg.typ, &binds)
		}
	}
	return a.expand(a.bind(this, binds, c))
}

func (a *Analyzer) closureThisOf(d declared, i int) types.Type {
	if d.kind == FunctionCall {
		return a.arena.Import(d.member.Param(i).ClosureThis())
	}
	return d.look.ParamClosureThis(a.arena, i)
}

func (a *Analyzer) extendedThis(d declared, i int, prior []argument) (types.Type, bool) {
	h := &a.hooks
	if !h.closures.hooked(d.kind) || d.kind != FunctionCall && d.class == (codex.Class{}) {
		return types.Type{}, false
	}
	hooked := len(h.bound)
	defer func() { h.bound = h.bound[:hooked] }()
	h.bound = h.closures.appendCalled(h.bound, d.kind, d.class, h.lowered(d.name))
	if len(h.bound) == hooked {
		return types.Type{}, false
	}
	c := a.hookCall(Call{Kind: d.kind, Callee: d.callee(), Receiver: d.receiver}, prior, d.at)
	defer a.dropCall(c)
	for _, e := range h.bound[hooked:] {
		if t, ok := e.ClosureThis(c, i); ok {
			return t, true
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) reference(v ast.Variable, name string, s *scope) types.Type {
	i := s.find(name)
	if i >= 0 && !s.vars[i].maybe {
		return a.expr(v.Expr(), s)
	}
	if i < 0 {
		s.set(name, a.arena.Mixed(types.MixedAny))
		i = s.find(name)
	}
	s.vars[i].maybe = false
	t := s.vars[i].typ
	if a.rec != nil {
		a.rec.expr(v.Expr(), t)
	}
	return t
}

func (a *Analyzer) dropArguments(args []argument) {
	a.argBuf = a.argBuf[:len(a.argBuf)-len(args)]
}

func (a *Analyzer) args(list ast.ArgList, s *scope) {
	if !list.IsNil() {
		a.dropArguments(a.arguments(list, s, declared{}))
	}
}

func (a *Analyzer) invoke(c callee, args []argument, at ast.Span) (types.Type, []bound) {
	mark := len(a.pairs)
	defer func() { a.pairs = a.pairs[:mark] }()
	a.namedArguments(c, args)
	matched := a.pair(c, args, at)
	var binds []bound
	for _, m := range matched {
		a.infer(m.param.typ, m.arg.typ, &binds)
	}
	if a.reports(argumentCodes) {
		for _, m := range matched {
			if m.param.flags&symbols.ByRef != 0 && !m.param.out.IsNil() {
				continue
			}
			want := m.param.typ
			if a.anyOf(want, isConditional) {
				want = a.conditionals(want, c, matched, binds)
			}
			want = a.bind(want, binds, c)
			issue := Issue{Span: m.arg.span, subject: c.subject, name: m.param.name, types: [2]types.Type{want, m.arg.typ}}
			switch a.accepts(a.templateBounds(want), m.arg.typ) {
			case acceptsNone:
				issue.Code = InvalidArgument
			case acceptsSome:
				issue.Code = PossiblyInvalidArgument
			default:
				continue
			}
			a.report(issue)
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
	return a.expand(a.bind(a.conditionals(c.returns, c, matched, binds), binds, c)), binds
}

func rawBound(binds []bound, template types.Type) types.Type {
	for _, b := range binds {
		if sameTemplate(b.template, template) {
			return b.raw
		}
	}
	return types.Type{}
}

func (a *Analyzer) conditionals(t types.Type, c callee, matched []pairing, binds []bound) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindConditional {
			return types.Type{}, false
		}
		subject := atom.Subject()
		switch subject.Kind() {
		case types.KindParamRef:
			subject = a.argumentOf(subject.Name(), c, matched)
		case types.KindTemplate:
			if raw := rawBound(binds, subject); !raw.IsNil() {
				subject = raw
			} else if v, ok := a.classArg(c, subject); ok {
				subject = v
			}
		}
		then, otherwise := a.conditionals(atom.Then(), c, matched, binds), a.conditionals(atom.Else(), c, matched, binds)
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
	mark := len(a.pairs)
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
		if p, ok := c.paramFor(i, arg.name); ok {
			a.pairs = append(a.pairs, pairing{p, arg})
		}
	}
	switch {
	case unpacked:
	case given < required:
		a.report(Issue{Code: TooFewArguments, Span: at, subject: c.subject, counts: [2]int{required, given}})
	case !variadic && !c.extra && given > len(c.params):
		a.report(Issue{Code: TooManyArguments, Span: at, subject: c.subject, counts: [2]int{len(c.params), given}})
	}
	return a.pairs[mark:]
}

func (c callee) paramFor(i int, name string) (parameter, bool) {
	j, ok := c.paramIndex(i, name)
	if !ok {
		return parameter{}, false
	}
	return c.params[j], true
}

func (c callee) paramIndex(i int, name string) (int, bool) {
	if name != token.TextNone {
		for j, p := range c.params {
			if p.name == name {
				return j, true
			}
		}
		return 0, false
	}
	if i < len(c.params) {
		return i, true
	}
	if n := len(c.params); n > 0 && c.params[n-1].flags&symbols.Variadic != 0 {
		return n - 1, true
	}
	return 0, false
}

func sameTemplate(x, y types.Type) bool { return x.Name() == y.Name() && x.Owner() == y.Owner() }

func (a *Analyzer) bindTo(binds *[]bound, template, value types.Type) {
	if isUnknown(value) || value.Kind() == types.KindNever {
		return
	}
	raw := value
	value = a.generalize(value)
	for i, b := range *binds {
		if sameTemplate(b.template, template) {
			(*binds)[i].value, (*binds)[i].raw = a.arena.Union(b.value, value), a.arena.Union(b.raw, raw)
			return
		}
	}
	*binds = append(*binds, bound{template, value, raw})
}

func (a *Analyzer) generalize(t types.Type) types.Type {
	return a.arena.Map(a.arena.Generalize(t), func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindInt {
			return types.Type{}, false
		}
		return a.arena.Int(), true
	})
}

func (a *Analyzer) infer(param, arg types.Type, binds *[]bound) {
	if param.IsNil() || isUnknown(arg) || !types.HasTemplate(param) {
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
			case types.KindStringLit:
				if k, ok := a.cb.Class(atom.Literal()); ok {
					a.infer(param.Of(), a.arena.Named(k.Name(), types.Exact), binds)
				}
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
			return a.expand(p.def)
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
	for i := range arg.NumAtoms() {
		atom := arg.Atom(i)
		if shaped, ok := sameShape(param, atom); ok {
			a.infer(shaped, atom, binds)
			continue
		}
		rest := a.without(param, types.KindTemplate)
		a.bindTo(binds, template, a.check.Subtract(a.arena, atom, rest, &a.cases))
	}
}

func sameShape(param, atom types.Type) (types.Type, bool) {
	for i := range param.NumAtoms() {
		p := param.Atom(i)
		if p.Kind() == types.KindTemplate || !types.HasTemplate(p) || p.Kind() != atom.Kind() {
			continue
		}
		if p.Kind() != types.KindNamed || strings.EqualFold(p.Class(), atom.Class()) {
			return p, true
		}
	}
	return types.Type{}, false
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

func (a *Analyzer) bind(t types.Type, binds []bound, c callee) types.Type {
	if t.IsNil() || !types.HasTemplate(t) && c.receiver.IsNil() {
		return a.arena.Import(t)
	}
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindTemplate:
			for _, b := range binds {
				if sameTemplate(b.template, atom) {
					return b.value, true
				}
			}
			if v, ok := a.classArg(c, atom); ok {
				return v, true
			}
			if bound := atom.Bound(); !bound.IsNil() {
				return bound, true
			}
			return a.arena.Mixed(types.MixedAny), true
		case types.KindNamed:
			if atom.Late() != types.Exact && !c.receiver.IsNil() {
				return a.lateBound(atom, binds, c), true
			}
		}
		return types.Type{}, false
	})
}

func (a *Analyzer) classArg(c callee, atom types.Type) (types.Type, bool) {
	if c.class == (codex.Class{}) {
		return types.Type{}, false
	}
	return c.class.Bind(a.arena, ownPart(c.receiver, c.class), atom)
}

func ownPart(receiver types.Type, k codex.Class) types.Type {
	if receiver.Kind() != types.KindIntersection {
		return receiver
	}
	for i := range receiver.Len() {
		if part := receiver.At(i); part.Kind() == types.KindNamed && strings.EqualFold(part.Class(), k.Name()) {
			return part
		}
	}
	return receiver
}

func (a *Analyzer) lateBound(atom types.Type, binds []bound, c callee) types.Type {
	late := c.receiver.Late()
	if atom.Len() == 0 || c.receiver.Kind() != types.KindNamed || late != types.Exact && c.receiver.Len() == 0 {
		return c.receiver
	}
	if k, ok := a.cb.Class(c.receiver.Class()); !ok || k.Decl().NumTemplates() != atom.Len() {
		return c.receiver
	}
	if late != types.Exact {
		late = atom.Late()
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for i := range atom.Len() {
		a.typeBuf = append(a.typeBuf, a.bind(atom.At(i), binds, c))
	}
	return a.arena.Named(c.receiver.Class(), late, a.typeBuf[mark:]...)
}

type signatureKey struct {
	class, name string
}

func (a *Analyzer) lookupParams(k codex.Class, look codex.Lookup) []parameter {
	return a.cachedParams(signatureKey{k.Name(), look.Name()}, look.Member(), func(i int) types.Type { return look.ParamType(a.arena, i) })
}

func (a *Analyzer) memberParams(m codex.Member) []parameter {
	return a.cachedParams(signatureKey{name: m.Name()}, m, func(i int) types.Type { return a.arena.Import(m.Param(i).Type()) })
}

func (a *Analyzer) cachedParams(key signatureKey, m codex.Member, typeOf func(int) types.Type) []parameter {
	if params, ok := a.signatures[key]; ok {
		return params
	}
	mark := len(a.signed)
	for i := range m.NumParams() {
		p := m.Param(i)
		a.signed = append(a.signed, parameter{
			name: p.Name(), typ: a.decided(a.arena.Import(p.Native()), typeOf(i), p.Default()), out: p.Out(), def: p.Default(),
			flags: p.Flags(),
		})
	}
	params := slices.Clip(a.signed[mark:])
	a.signatures[key] = params
	return params
}

func (a *Analyzer) call(c ast.Call, s *scope) types.Type {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		callable := a.expr(c.Callee(), s)
		args := a.arguments(c.Args(), s, a.valueDeclared(callable, c.Span()))
		t := a.callValue(callable, args, c.Span(), subject{value: callable})
		a.dropArguments(args)
		return t
	}
	fn, name, ok := a.function(fetch.Name())
	if !ok {
		a.args(c.Args(), s)
		if !guarded(s, functionGuard, name) {
			a.report(named(NonExistentFunction, fetch.Span(), name))
		}
		return types.Type{}
	}
	d := declared{member: fn, name: fn.Name(), at: c.Span(), kind: FunctionCall, ok: true}
	a.used(usage{doc: fn.Doc(), owner: fn.Name(), what: subject{name: fn.Name()}}, c.Span())
	a.impure(fn, c.Span())
	a.noteCall(c.Expr(), d)
	outer := a.silence(a.silencedArguments(fn.Name()))
	args := a.arguments(c.Args(), s, d)
	a.silent = outer
	defer a.dropArguments(args)
	if c.Args().RestPlaceholder() {
		return a.firstClass()
	}
	params := a.memberParams(fn)
	t, _ := a.invoke(callee{subject: subject{name: fn.Name()}, params: params, returns: fn.Type(), extra: fn.Body()&codex.ReadsArguments != 0}, args, c.Span())
	if a.hooks.returns.functions == nil {
		return t
	}
	exts := a.hooks.returns.functions[string(a.hooks.lowered(fn.Name()))]
	if len(exts) == 0 {
		return t
	}
	return a.dynamicReturn(exts, Call{Kind: FunctionCall, Callee: Callee{Name: fn.Name()}, Returns: t}, args, c.Span())
}

func (a *Analyzer) valueDeclared(callable types.Type, at ast.Span) declared {
	for i := range callable.NumAtoms() {
		atom := callable.Atom(i)
		if atom.Kind() != types.KindStringLit || strings.Contains(atom.Literal(), memberSeparator) {
			continue
		}
		if fn, ok := a.cb.Function(atom.Literal()); ok {
			return declared{member: fn, name: fn.Name(), at: at, kind: FunctionCall, ok: true}
		}
	}
	return declared{}
}

func (a *Analyzer) dynamicReturn(exts []ReturnTypeExtension, c Call, args []argument, at ast.Span) types.Type {
	c = a.hookCall(c, args, at)
	defer a.dropCall(c)
	for _, e := range exts {
		if t, ok := e.ReturnType(c); ok {
			return t
		}
	}
	return c.Returns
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

func (a *Analyzer) callValue(callable types.Type, args []argument, at ast.Span, who subject) types.Type {
	if callable.Kind() != types.KindCallable || !callable.HasSignature() {
		return types.Type{}
	}
	mark := len(a.params)
	defer func() { a.params = a.params[:mark] }()
	for i := range callable.Len() {
		p := callable.At(i)
		var flags symbols.Flags
		if p.Optional() {
			flags |= symbols.Optional
		}
		if p.Variadic() {
			flags |= symbols.Variadic | symbols.Optional
		}
		a.params = append(a.params, parameter{name: p.Name(), typ: p.ParamType(), def: p.ParamDefault(), flags: flags})
	}
	t, _ := a.invoke(callee{subject: who, params: a.params[mark:], returns: callable.Return()}, args, at)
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
	if !found && !guarded(s, classGuard, r.Name) {
		a.report(named(NonExistentClass, ref.Span(), r.Name))
	}
	return r, k, found
}

func classKeyword(e ast.Expr, src string) bool {
	fetch, ok := ast.As[ast.ConstFetch](e)
	if !ok {
		return false
	}
	text := fetch.Name().Span().Text(src)
	return strings.EqualFold(text, token.TextSelf) || strings.EqualFold(text, token.TextStatic) || strings.EqualFold(text, token.TextParent)
}

func (a *Analyzer) className(name ast.Name) (string, bool) {
	r, ok := codex.ClassNamed(name, a.src)
	if !ok {
		return token.TextNone, false
	}
	if _, found := a.cb.Class(r.Name); !found {
		a.report(named(NonExistentClass, name.Span(), r.Name))
	}
	return r.Name, true
}

func (a *Analyzer) newExpr(n ast.New, s *scope) types.Type {
	if !n.Anonymous().IsNil() {
		a.args(n.Args(), s)
		return types.Type{}
	}
	ref, k, ok := a.class(n.Class(), s)
	if !ok {
		a.args(n.Args(), s)
		return types.Type{}
	}
	a.instantiable(k, ref.Late, n.Span())
	a.used(usage{doc: k.Decl().Doc(), owner: k.Name(), what: subject{name: k.Name()}}, n.Span())
	ctor, hasCtor := k.Method(token.TextConstructor)
	object := a.arena.Named(k.Name(), ref.Late)
	args := a.arguments(n.Args(), s, a.declaredMethod(MethodCall, k, object, token.TextConstructor, n.Span()))
	defer a.dropArguments(args)
	var binds []bound
	if hasCtor {
		a.methodAccess(k, ctor, n.Span())
		a.memberUsed(k, ctor, n.Span())
		params := a.lookupParams(k, ctor)
		_, binds = a.invoke(callee{subject: subject{class: k.Name(), name: ctor.Name()}, params: params, receiver: object}, args, n.Span())
	}
	if k.Decl().NumTemplates() == 0 || len(binds) == 0 && classKeyword(n.Class(), a.src.Text) {
		return object
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for t := range k.Decl().Templates() {
		value := a.arena.Mixed(types.MixedAny)
		for _, b := range binds {
			if b.template.Name() == t.Name() && strings.EqualFold(b.template.Owner(), k.Name()) {
				value = b.value
			}
		}
		a.typeBuf = append(a.typeBuf, value)
	}
	return a.arena.Named(k.Name(), ref.Late, a.typeBuf[mark:]...)
}

func memberName(e ast.Expr, src string) (string, bool) {
	if e.Kind() != ast.KindIdentifierExpr {
		return token.TextNone, false
	}
	return e.Span().Text(src), true
}

func (a *Analyzer) receivers(object types.Type, out []types.Type) []types.Type {
	for i := range object.NumAtoms() {
		atom := object.Atom(i)
		switch atom.Kind() {
		case types.KindTemplate:
			if bound := atom.Bound(); !bound.IsNil() {
				out = a.receivers(bound, out)
				continue
			}
		case types.KindConditional:
			out = a.receivers(atom.Then(), out)
			out = a.receivers(atom.Else(), out)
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
	d := a.methodDeclared(object, name, m.Span())
	a.noteCall(m.Expr(), d)
	args := a.arguments(m.Args(), s, d)
	defer a.dropArguments(args)
	if m.Args().RestPlaceholder() {
		return a.firstClass()
	}
	if a.methodGuarded(m.Object(), name, s) {
		outer := a.silence(codes(NonExistentMethod))
		defer func() { a.silent = outer }()
	}
	a.receiverOut = types.Type{}
	t := a.onObjects(object, m.Nullsafe(), m.Span(), access{kind: methodAccess, name: name, args: args, at: m.Span()}, s)
	if out := a.receiverOut; !out.IsNil() && object.NumAtoms() == 1 {
		a.reassign(m.Object(), out, s)
	}
	a.receiverOut = types.Type{}
	return t
}

func (a *Analyzer) reassign(target ast.Expr, t types.Type, s *scope) {
	if key, ok := a.pathOf(target); ok {
		s.setPath(key, t)
		return
	}
	if v, ok := ast.As[ast.Variable](target); ok {
		if name := variableName(v, a.src.Text); name != thisVariable {
			s.set(name, t)
		}
	}
}

type accessKind uint8

const (
	methodAccess accessKind = iota
	propertyAccess
	propertyWrite
)

type accessCodes struct {
	null, possiblyNull, invalid, missing Code
}

var accessCodesOf = [...]accessCodes{
	methodAccess:   {NullMethodCall, PossiblyNullMethodCall, InvalidMethodCall, NonExistentMethod},
	propertyAccess: {NullPropertyAccess, PossiblyNullPropertyAccess, InvalidPropertyAccess, NonExistentProperty},
	propertyWrite:  {NullPropertyAccess, PossiblyNullPropertyAccess, InvalidPropertyAccess, NonExistentProperty},
}

type access struct {
	kind   accessKind
	name   string
	args   []argument
	at     ast.Span
	value  types.Type
	object ast.Expr
}

func (x access) has(k codex.Class) bool {
	var ok bool
	switch x.kind {
	case methodAccess:
		_, ok = k.Method(x.name)
	case propertyAccess, propertyWrite:
		_, ok = k.Property(x.name)
	}
	return ok
}

func (a *Analyzer) member(x access, k codex.Class, receiver types.Type) (types.Type, bool) {
	switch x.kind {
	case methodAccess:
		return a.callMethod(k, receiver, x.name, x.args, x.at)
	case propertyAccess:
		return a.property(k, receiver, x.name, x.at)
	case propertyWrite:
		return a.writeProperty(k, receiver, x)
	}
	return types.Type{}, false
}

func (a *Analyzer) onObjects(object types.Type, nullsafe bool, at ast.Span, x access, s *scope) types.Type {
	if isUnknown(object) {
		return types.Type{}
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(object, a.typeBuf)
	end := len(a.typeBuf)
	var invalid types.Type
	nulls, others := 0, 0
	for i := mark; i < end; i++ {
		atom := a.typeBuf[i]
		if a.subsumedAt(a.typeBuf[mark:end], atom) {
			continue
		}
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
		case types.KindObject:
			if x.kind != methodAccess || a.onlyObject(object) {
				a.report(member(accessCodesOf[x.kind].missing, x.at, token.TextObject, x.name))
			}
			return types.Type{}
		case types.KindMixed, types.KindObjectShape:
			return types.Type{}
		default:
			if !notObject(atom.Kind()) {
				return types.Type{}
			}
			invalid = atom
			continue
		}
		others++
		t, ok := a.onObject(atom, x, s)
		if !ok {
			return types.Type{}
		}
		a.typeBuf = append(a.typeBuf, t)
	}
	c := accessCodesOf[x.kind]
	if !invalid.IsNil() && others == 0 {
		a.report(typed(c.invalid, at, x.name, object))
		return types.Type{}
	}
	switch {
	case nulls > 0 && nullsafe:
		a.typeBuf = append(a.typeBuf, a.arena.Null())
	case nulls > 0 && others == 0:
		a.report(named(c.null, at, x.name))
	case nulls > 0:
		a.report(typed(c.possiblyNull, at, x.name, object))
	}
	return a.arena.Union(a.typeBuf[end:]...)
}

func (a *Analyzer) subsumedAt(atoms []types.Type, atom types.Type) bool {
	if len(atoms) < 2 {
		return false
	}
	for _, other := range atoms {
		if a.subclassOf(atom, other) {
			return true
		}
	}
	return false
}

func (a *Analyzer) onlyObject(t types.Type) bool {
	return a.allOf(t, func(atom types.Type) bool { return atom.Kind() == types.KindObject || atom.Kind() == types.KindNull })
}

func (a *Analyzer) onObject(atom types.Type, x access, s *scope) (types.Type, bool) {
	if atom.Kind() == types.KindIntersection {
		for i := range atom.Len() {
			part := atom.At(i)
			if part.Kind() != types.KindNamed {
				continue
			}
			if k, ok := a.cb.Class(part.Class()); ok && x.has(k) {
				return a.member(x, k, atom)
			}
		}
		return types.Type{}, false
	}
	k, ok := a.cb.Class(atom.Class())
	if !ok {
		if !guarded(s, classGuard, atom.Class()) {
			a.report(named(NonExistentClass, x.at, atom.Class()))
		}
		return types.Type{}, false
	}
	receiver := atom
	if atom.Kind() == types.KindEnumCase {
		receiver = a.arena.Named(atom.Class(), types.Exact)
	}
	return a.member(x, k, receiver)
}

func (a *Analyzer) callMethod(k codex.Class, receiver types.Type, name string, args []argument, at ast.Span) (types.Type, bool) {
	look, ok := k.Method(name)
	if !ok {
		return a.missingMethod(MethodCall, MemberAccess{Class: k, Receiver: receiver, Name: name}, args, at)
	}
	return a.callLookup(MethodCall, k, look, receiver, args, at), true
}

var magicCalls = [...]string{MethodCall: token.TextCall, StaticCall: token.TextCallStatic}

func (a *Analyzer) missingMethod(kind CallKind, x MemberAccess, args []argument, at ast.Span) (types.Type, bool) {
	call := Call{Kind: kind, Callee: Callee{Class: x.Class.Name(), Name: x.Name}, Receiver: x.Receiver}
	for _, e := range a.hooks.methods {
		if callable, ok := e.Method(a.arena, x); ok {
			call.Returns = a.callValue(callable, args, at, subject{class: x.Class.Name(), name: x.Name})
			return a.returnHooks(call, x.Class, args, at), true
		}
	}
	if t, ok := a.viaMixin(access{kind: methodAccess, name: x.Name, args: args, at: at}, x.Class, x.Receiver); ok {
		return t, true
	}
	look, found := x.Class.Method(magicCalls[kind])
	if !found {
		if !open(x.Class) {
			a.report(member(NonExistentMethod, at, x.Class.Name(), x.Name))
		}
		return types.Type{}, false
	}
	call.Returns = a.expand(a.bind(look.Type(a.arena), nil, callee{receiver: x.Receiver, class: x.Class}))
	t := a.returnHooks(call, x.Class, args, at)
	return t, !t.IsNil()
}

func (a *Analyzer) callLookup(kind CallKind, k codex.Class, look codex.Lookup, receiver types.Type, args []argument, at ast.Span) types.Type {
	a.methodAccess(k, look, at)
	a.memberUsed(k, look, at)
	a.impure(look.Member(), at)
	params := a.lookupParams(k, look)
	c := callee{
		subject: subject{class: k.Name(), name: look.Name()}, params: params, returns: look.Type(a.arena),
		receiver: receiver, class: k, extra: look.Member().Body()&codex.ReadsArguments != 0,
	}
	t, binds := a.invoke(c, args, at)
	call := Call{Kind: kind, Callee: Callee{Class: k.Name(), Name: look.Name()}, Receiver: receiver, Returns: t}
	if out := look.SelfOut(a.arena); !out.IsNil() {
		a.receiverOut = a.expand(a.bind(out, binds, c))
	}
	a.selfOutHooks(call, k, args, at)
	return a.returnHooks(call, k, args, at)
}

func (a *Analyzer) returnHooks(c Call, k codex.Class, args []argument, at ast.Span) types.Type {
	h := &a.hooks
	if h.returns.methods == nil {
		return c.Returns
	}
	mark := len(h.matched)
	defer func() { h.matched = h.matched[:mark] }()
	h.matched = h.returns.appendMatching(h.matched, k, h.lowered(c.Callee.Name))
	if len(h.matched) == mark {
		return c.Returns
	}
	return a.dynamicReturn(h.matched[mark:], c, args, at)
}

func (a *Analyzer) selfOutHooks(c Call, k codex.Class, args []argument, at ast.Span) {
	h := &a.hooks
	if h.selfOuts.methods == nil {
		return
	}
	mark := len(h.outs)
	defer func() { h.outs = h.outs[:mark] }()
	h.outs = h.selfOuts.appendMatching(h.outs, k, h.lowered(c.Callee.Name))
	if len(h.outs) == mark {
		return
	}
	c = a.hookCall(c, args, at)
	defer a.dropCall(c)
	for _, e := range h.outs[mark:] {
		if t, ok := e.SelfOut(c); ok {
			a.receiverOut = t
			return
		}
	}
}

func (a *Analyzer) methodDeclared(object types.Type, name string, at ast.Span) declared {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(object, a.typeBuf)
	first := declared{name: name, at: at, kind: MethodCall}
	for _, atom := range a.typeBuf[mark:] {
		if atom.Kind() != types.KindNamed {
			continue
		}
		k, ok := a.cb.Class(atom.Class())
		if !ok {
			continue
		}
		d := a.declaredMethod(MethodCall, k, atom, name, at)
		if d.ok {
			return d
		}
		if first.class == (codex.Class{}) {
			first = d
		}
	}
	return first
}

func open(k codex.Class) bool { return k.Decl().Kind() == symbols.Trait }

func (a *Analyzer) staticCall(c ast.StaticCall, s *scope) types.Type {
	ref, k, ok := a.class(c.Class(), s)
	name, named := memberName(c.Name(), a.src.Text)
	if !ok || !named {
		a.args(c.Args(), s)
		return types.Type{}
	}
	receiver := a.arena.Named(k.Name(), ref.Late)
	if ref.Late == types.Exact && a.src.In.Self != token.TextNone && classKeyword(c.Class(), a.src.Text) && k.Extends(a.src.In.Self) {
		receiver = a.arena.Named(a.src.In.Self, types.Static)
	}
	if this, ok := s.get(thisVariable); ok && ref.Late == types.Exact && k.Extends(a.src.In.Self) {
		receiver = this.typ
	}
	d := a.declaredMethod(StaticCall, k, receiver, name, c.Span())
	look, found := d.look, d.ok
	a.noteCall(c.Expr(), d)
	args := a.arguments(c.Args(), s, d)
	defer a.dropArguments(args)
	if !found {
		t, _ := a.missingMethod(StaticCall, MemberAccess{Class: k, Receiver: receiver, Name: name}, args, c.Span())
		return t
	}
	a.staticAccess(k, look, c.Span(), s)
	if c.Args().RestPlaceholder() {
		return a.firstClass()
	}
	return a.callLookup(StaticCall, k, look, receiver, args, c.Span())
}

func (a *Analyzer) firstClass() types.Type {
	return a.arena.Callable(types.CallableSpec{Form: types.Closure})
}

func (a *Analyzer) propertyFetch(p ast.PropertyFetch, s *scope) types.Type {
	object := a.expr(p.Object(), s)
	if key, ok := a.pathOf(p.Expr()); ok {
		if i := s.find(key); i >= 0 {
			return s.vars[i].typ
		}
	}
	name, ok := memberName(p.Name(), a.src.Text)
	if !ok {
		a.expr(p.Name(), s)
		return types.Type{}
	}
	return a.onObjects(object, p.Nullsafe(), p.Span(), access{kind: propertyAccess, name: name, at: p.Span()}, s)
}

func (a *Analyzer) property(k codex.Class, receiver types.Type, name string, at ast.Span) (types.Type, bool) {
	look, ok := k.Property(name)
	if ok {
		a.propertyAccess(k, look, propertyAccess, at)
		a.memberUsed(k, look, at)
		return a.refinedProperty(MemberAccess{Class: k, Receiver: receiver, Name: name}, a.propertyType(k, look, receiver)), true
	}
	if t, ok := a.enumProperty(k, name); ok {
		return t, true
	}
	for _, e := range a.hooks.properties {
		if t, ok := e.Property(a.arena, MemberAccess{Class: k, Receiver: receiver, Name: name}); ok {
			return t, true
		}
	}
	if t, ok := a.viaMixin(access{kind: propertyAccess, name: name, at: at}, k, receiver); ok {
		return t, true
	}
	if _, magic := k.Method(token.TextGet); !magic && !open(k) && !strings.EqualFold(k.Name(), classStdClass) {
		a.report(member(NonExistentProperty, at, k.Name(), name))
	}
	return types.Type{}, false
}

func (a *Analyzer) refinedProperty(x MemberAccess, declared types.Type) types.Type {
	for _, e := range a.hooks.propertyTypes {
		if t, ok := e.PropertyType(a.arena, x, declared); ok {
			return t
		}
	}
	return declared
}

func (a *Analyzer) propertyType(k codex.Class, look codex.Lookup, receiver types.Type) types.Type {
	t := look.Type(a.arena)
	return a.bind(t, nil, callee{receiver: receiver, class: k})
}

func (a *Analyzer) viaMixin(x access, k codex.Class, receiver types.Type) (types.Type, bool) {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.mixins(k, receiver, a.typeBuf)
	for _, mixin := range a.typeBuf[mark:] {
		for i := range mixin.NumAtoms() {
			atom := mixin.Atom(i)
			if atom.Kind() != types.KindNamed {
				continue
			}
			if m, ok := a.cb.Class(atom.Class()); ok && x.has(m) {
				return a.member(x, m, atom)
			}
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) mixins(k codex.Class, receiver types.Type, out []types.Type) []types.Type {
	own := ownPart(receiver, k)
	for t := range k.Decl().Mixins() {
		out = append(out, a.expand(a.bind(t, nil, callee{receiver: own, class: k})))
	}
	if own.Kind() != types.KindNamed {
		return out
	}
	for ancestor := range k.Ancestors() {
		for t := range ancestor.Mixins() {
			p, ok := a.cb.Class(ancestor.Name())
			lifted, lifts := a.cb.Lift(a.arena, own, ancestor.Name())
			if !ok || !lifts {
				continue
			}
			bound := a.arena.Map(t, func(atom types.Type) (types.Type, bool) { return p.Bind(a.arena, lifted, atom) })
			out = append(out, a.expand(a.bind(bound, nil, callee{receiver: own})))
		}
	}
	return out
}

func (a *Analyzer) writeProperty(k codex.Class, receiver types.Type, x access) (types.Type, bool) {
	look, ok := k.Property(x.name)
	if !ok {
		if _, magic := k.Method(token.TextSet); magic {
			return types.Type{}, false
		}
		return a.property(k, receiver, x.name, x.at)
	}
	a.propertyAccess(k, look, propertyWrite, x.at)
	a.readonlyWrite(k, look, x.object, x.at)
	declared := a.propertyType(k, look, receiver)
	a.assignable(k, declared, x)
	return declared, true
}

func (a *Analyzer) assignProperty(p ast.PropertyFetch, value types.Type, s *scope) {
	object := a.expr(p.Object(), s)
	var t types.Type
	if name, ok := memberName(p.Name(), a.src.Text); ok {
		t = a.onObjects(object, p.Nullsafe(), p.Span(), access{kind: propertyWrite, name: name, at: p.Span(), value: value, object: p.Object()}, s)
	} else {
		a.expr(p.Name(), s)
	}
	if a.rec != nil {
		a.rec.expr(p.Expr(), t)
	}
	if key, ok := a.pathOf(p.Expr()); ok {
		s.setPath(key, value)
	}
}

func (a *Analyzer) assignStaticProperty(p ast.StaticPropertyFetch, value types.Type, s *scope) {
	_, k, ok := a.class(p.Class(), s)
	v, isVariable := ast.As[ast.Variable](p.Name())
	if !ok || !isVariable {
		return
	}
	x := access{kind: propertyWrite, name: variableName(v, a.src.Text), at: p.Span(), value: value, object: p.Class()}
	t, _ := a.writeProperty(k, a.arena.Named(k.Name(), types.Exact), x)
	if a.rec != nil {
		a.rec.expr(p.Expr(), t)
	}
}

func (a *Analyzer) enumProperty(k codex.Class, name string) (types.Type, bool) {
	if !k.Extends(codex.ClassUnitEnum) {
		return types.Type{}, false
	}
	switch {
	case name == enumName:
		return a.arena.String(types.NonEmpty), true
	case name == enumValue && k.Extends(codex.ClassBackedEnum):
		return a.expand(a.arena.Operator(types.ValueOf, a.arena.Named(k.Name(), types.Exact))), true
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
		a.report(member(NonExistentClassConstant, c.Span(), k.Name(), name))
		return types.Type{}
	}
	a.constantAccess(k, look, c.Span())
	a.memberUsed(k, look, c.Span())
	return a.expand(look.Type(a.arena))
}

func (a *Analyzer) constFetch(c ast.ConstFetch, s *scope) types.Type {
	text := c.Name().Span().Text(a.src.Text)
	if t, ok := codex.KeywordConstant(a.arena, text); ok {
		return t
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
		if !guarded(s, constantGuard, name) {
			a.report(named(NonExistentConstant, c.Span(), name))
		}
		return types.Type{}
	}
	return a.expand(k.Type())
}
