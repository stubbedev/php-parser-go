package doctrine

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type column struct {
	name string
	typ  types.Type
	link link
}

type model struct {
	class      string
	repository string
	manager    manager
	superclass bool
	columns    []column
}

type member struct {
	class, name string
}

type owner struct {
	model    *model
	inferred bool
}

type resolver struct {
	cb           *codex.Codebase
	mapping      *Mapping
	arena        *types.Arena
	index        map[string]int
	byRepository map[string]int
	models       []*model
	owners       map[string]owner
	magic        map[member]types.Type
	scalar       types.Type
	items        []types.Type
	lower        []byte
}

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

func Extensions(cb *codex.Codebase, m *Mapping) analyzer.Extensions {
	r := &resolver{
		cb: cb, mapping: m, arena: types.NewArena(),
		index: make(map[string]int, len(m.entities)), byRepository: map[string]int{},
		models: make([]*model, len(m.entities)), owners: map[string]owner{}, magic: map[member]types.Type{},
	}
	for i, e := range m.entities {
		r.index[strings.ToLower(e.class)] = i
		if e.repository != token.TextNone {
			r.byRepository[strings.ToLower(e.repository)] = i
		}
	}
	r.scalar = r.arena.Union(r.arena.Bool(), r.arena.Float(), r.arena.Int(), r.arena.String(0), r.arena.Null())
	out := analyzer.Extensions{Methods: []analyzer.MethodsExtension{r}}
	for _, e := range slices.Concat(r.repositoryReturns(), r.queryReturns()) {
		out.ReturnTypes = append(out.ReturnTypes, e)
	}
	return out
}

func (r *resolver) lookup(index map[string]int, class string) (*model, bool) {
	r.lower = token.AppendLowerASCII(r.lower[:0], class)
	i, ok := index[string(r.lower)]
	if !ok {
		return nil, false
	}
	return r.model(i), true
}

func (r *resolver) entity(class string) (*model, bool) {
	m, ok := r.lookup(r.index, class)
	if !ok || m.superclass {
		return nil, false
	}
	return m, true
}

func (r *resolver) model(i int) *model {
	if m := r.models[i]; m != nil {
		return m
	}
	e := r.mapping.entities[i]
	m := &model{class: e.class, manager: e.manager, superclass: e.superclass}
	if repo, ok := r.cb.Class(e.repository); ok {
		m.repository = repo.Name()
	}
	r.models[i] = m
	k, ok := r.cb.Class(e.class)
	if !ok {
		m.columns = r.appendColumns(m.columns, codex.Class{}, e)
		return m
	}
	m.class = k.Name()
	for decl := range declarations(k) {
		r.lower = token.AppendLowerASCII(r.lower[:0], decl.Name())
		if j, mapped := r.index[string(r.lower)]; mapped {
			m.columns = r.appendColumns(m.columns, k, r.mapping.entities[j])
		}
	}
	return m
}

func declarations(k codex.Class) func(func(codex.ClassLike) bool) {
	return func(yield func(codex.ClassLike) bool) {
		if !yield(k.Decl()) {
			return
		}
		for a := range k.Ancestors() {
			if a.Name() != k.Name() && !yield(a) {
				return
			}
		}
	}
}

func (r *resolver) appendColumns(out []column, k codex.Class, e entity) []column {
	for _, f := range e.fields {
		if slices.ContainsFunc(out, func(c column) bool { return c.name == f.name }) {
			continue
		}
		out = append(out, column{name: f.name, typ: r.columnType(k, f), link: f.link})
	}
	return out
}

func (r *resolver) columnType(k codex.Class, f field) types.Type {
	if f.link != scalarField {
		return types.Type{}
	}
	t := r.declaredType(k, f)
	if f.nullable {
		return r.arena.Union(t, r.arena.Null())
	}
	return t
}

func (r *resolver) declaredType(k codex.Class, f field) types.Type {
	if f.enum != token.TextNone {
		return r.arena.Named(r.canonical(f.enum), types.Exact)
	}
	name := f.typ.name
	if f.typ.class != token.TextNone {
		name = r.constant(f.typ)
	}
	if name == token.TextNone {
		if look, ok := r.property(k, f.name); ok {
			return look.Type(r.arena)
		}
		name = typeString
	}
	if of, ok := columnTypes[strings.ToLower(name)]; ok {
		return of(r.arena)
	}
	return r.arena.Mixed(types.MixedAny)
}

func (r *resolver) property(k codex.Class, name string) (codex.Lookup, bool) {
	if k == (codex.Class{}) {
		return codex.Lookup{}, false
	}
	return k.Property(name)
}

func (r *resolver) constant(ref constRef) string {
	k, ok := r.cb.Class(ref.class)
	if !ok {
		return token.TextNone
	}
	look, ok := k.Constant(ref.name)
	if !ok {
		return token.TextNone
	}
	if v := look.Member().Value(); v.Kind() == types.KindStringLit {
		return v.Literal()
	}
	return token.TextNone
}

func (r *resolver) canonical(class string) string {
	if k, ok := r.cb.Class(class); ok {
		return k.Name()
	}
	return class
}

func (m *model) column(name string) (column, bool) {
	for _, c := range m.columns {
		if c.name == name {
			return c, true
		}
	}
	return column{}, false
}
