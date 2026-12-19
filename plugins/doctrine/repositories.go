package doctrine

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	methodGetRepository = "getRepository"
	methodFind          = "find"
	methodFindAll       = "findAll"
	methodFindBy        = "findBy"
	methodFindOneBy     = "findOneBy"
	methodCountBy       = "countBy"
	paramValue          = "value"
	paramOrderBy        = "orderBy"
	paramLimit          = "limit"
	paramOffset         = "offset"
)

func (r *resolver) repositoryReturns() []returnExtension {
	return []returnExtension{
		{[]analyzer.Callee{{Class: classObjectManager, Name: methodGetRepository}, {Class: classManagerRegistry, Name: methodGetRepository}}, r.repository},
		{[]analyzer.Callee{{Class: classObjectRepository, Name: methodFind}, {Class: classObjectRepository, Name: methodFindOneBy}}, r.findOne},
		{[]analyzer.Callee{{Class: classObjectRepository, Name: methodFindAll}, {Class: classObjectRepository, Name: methodFindBy}}, r.findMany},
	}
}

func (r *resolver) repository(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	class, ok := classArg(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	m, ok := r.entity(class)
	if !ok {
		return types.Type{}, false
	}
	name := m.repository
	if name == token.TextNone {
		name = repositoryBases[m.manager]
	}
	k, ok := r.cb.Class(name)
	if !ok {
		return types.Type{}, false
	}
	if generic(k) {
		return c.Arena.Named(k.Name(), types.Exact, c.Arena.Named(m.class, types.Exact)), true
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}

func classArg(t types.Type) (string, bool) {
	switch t.Kind() {
	case types.KindClassStringLit:
		return t.Class(), true
	case types.KindStringLit:
		return t.Literal(), true
	}
	return token.TextNone, false
}

func generic(k codex.Class) bool {
	for range k.Decl().Templates() {
		return true
	}
	return false
}

func (r *resolver) findOne(c analyzer.Call) (types.Type, bool) {
	m, ok := r.inferredOwner(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(c.Arena.Named(m.class, types.Exact), c.Arena.Null()), true
}

func (r *resolver) findMany(c analyzer.Call) (types.Type, bool) {
	m, ok := r.inferredOwner(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.List(c.Arena.Named(m.class, types.Exact), types.MaybeEmpty), true
}

func (r *resolver) inferredOwner(c analyzer.Call) (*model, bool) {
	o, ok := r.owner(c.Receiver)
	if !ok || !o.inferred || namesClass(c.Returns) {
		return nil, false
	}
	return o.model, true
}

func namesClass(t types.Type) bool {
	for i := range t.NumAtoms() {
		switch atom := t.Atom(i); atom.Kind() {
		case types.KindNamed:
			return true
		case types.KindList, types.KindArray:
			if namesClass(atom.Value()) {
				return true
			}
		}
	}
	return false
}

func (r *resolver) owner(receiver types.Type) (owner, bool) {
	if receiver.Kind() != types.KindNamed {
		return owner{}, false
	}
	if receiver.Len() > 0 {
		if m, ok := r.liftedEntity(receiver); ok {
			return owner{model: m}, true
		}
	}
	o, ok := r.owners[receiver.Class()]
	if !ok {
		o = r.declaredOwner(receiver.Class())
		r.owners[strings.Clone(receiver.Class())] = o
	}
	return o, o.model != nil
}

func (r *resolver) declaredOwner(class string) owner {
	k, ok := r.cb.Class(class)
	if !ok {
		return owner{}
	}
	if m, ok := r.liftedEntity(r.arena.Named(k.Name(), types.Exact)); ok {
		return owner{model: m}
	}
	for decl := range declarations(k) {
		if m, ok := r.lookup(r.byRepository, decl.Name()); ok {
			return owner{model: m, inferred: true}
		}
	}
	return owner{}
}

func (r *resolver) liftedEntity(receiver types.Type) (*model, bool) {
	lifted, ok := r.cb.Lift(r.arena, receiver, classObjectRepository)
	if !ok || lifted.Len() == 0 || lifted.At(0).Kind() != types.KindNamed {
		return nil, false
	}
	return r.entity(lifted.At(0).Class())
}

type magicMethod struct {
	prefix  string
	odm     bool
	params  int
	returns func(a *types.Arena, entity types.Type) types.Type
}

func oneOrNull(a *types.Arena, entity types.Type) types.Type { return a.Union(entity, a.Null()) }

func listOf(a *types.Arena, entity types.Type) types.Type { return a.List(entity, types.MaybeEmpty) }

func cardinality(a *types.Arena, _ types.Type) types.Type {
	return a.IntRange(types.Range{Min: 0, HasMin: true})
}

var magicMethods = [...]magicMethod{
	{methodFindOneBy, true, 2, oneOrNull},
	{methodFindBy, true, 4, listOf},
	{methodCountBy, false, 1, cardinality},
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	at := magicPrefix(x.Name)
	if at < 0 {
		return types.Type{}, false
	}
	receiver := x.Receiver
	if receiver.Kind() != types.KindNamed {
		receiver = dst.Named(x.Class.Name(), types.Exact)
	}
	o, ok := r.owner(receiver)
	if !ok || o.model.manager == odm && !magicMethods[at].odm || !x.Class.Extends(repositoryBases[o.model.manager]) {
		return types.Type{}, false
	}
	key := member{o.model.class, x.Name}
	t, ok := r.magic[key]
	if !ok {
		t = r.magicMethod(o.model, at, x.Name[len(magicMethods[at].prefix):])
		r.magic[member{key.class, strings.Clone(x.Name)}] = t
	}
	if t.IsNil() {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func magicPrefix(name string) int {
	for i, m := range magicMethods {
		if len(name) > len(m.prefix) && strings.HasPrefix(name, m.prefix) {
			return i
		}
	}
	return -1
}

func (r *resolver) magicMethod(m *model, at int, rest string) types.Type {
	if !m.hasField(rest) {
		return types.Type{}
	}
	a := r.arena
	optionalInt := a.Union(a.Int(), a.Null())
	params := [...]types.Type{
		a.Param(types.ParamSpec{Type: a.Mixed(types.MixedAny), Name: paramValue}),
		a.Param(types.ParamSpec{Type: a.Union(a.Array(a.String(0), a.String(0), types.MaybeEmpty), a.Null()), Name: paramOrderBy, Optional: true}),
		a.Param(types.ParamSpec{Type: optionalInt, Name: paramLimit, Optional: true}),
		a.Param(types.ParamSpec{Type: optionalInt, Name: paramOffset, Optional: true}),
	}
	magic := magicMethods[at]
	return a.Callable(types.CallableSpec{
		Form: types.Closure, Signature: true, Params: params[:magic.params], Return: magic.returns(a, a.Named(m.class, types.Exact)),
	})
}

func (m *model) hasField(rest string) bool {
	for _, c := range m.columns {
		if c.link == toMany && m.manager == orm {
			continue
		}
		if len(c.name) == len(rest) && c.name[1:] == rest[1:] && token.LowerASCII(rest[0]) == c.name[0] {
			return true
		}
	}
	return false
}
