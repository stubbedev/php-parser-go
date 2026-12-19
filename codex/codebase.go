package codex

import (
	"cmp"
	"iter"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type Codebase struct {
	index    *project.Index
	builtins *File
	mu       sync.Mutex
	files    map[string]*File
	classes  map[string]*class
}

func New(index *project.Index, version token.Version) *Codebase {
	return &Codebase{index: index, builtins: Builtins(version), files: map[string]*File{}, classes: map[string]*class{}}
}

func (c *Codebase) Set(path string, f *File) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.files[hostfs.Key(path)] = f
	clear(c.classes)
}

func (c *Codebase) Remove(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.files, hostfs.Key(path))
	clear(c.classes)
}

func (c *Codebase) file(path string) (*File, bool) {
	if path == builtins.Path {
		return c.builtins, true
	}
	f, ok := c.files[hostfs.Key(path)]
	return f, ok
}

func (c *Codebase) decl(name string) (ClassLike, bool) {
	d, ok := c.index.Class(name)
	if !ok {
		return ClassLike{}, false
	}
	f, ok := c.file(d.Path)
	if !ok {
		return ClassLike{}, false
	}
	for cl := range f.Classes() {
		if cl.Span() == d.Symbol.Span() {
			return cl, true
		}
	}
	return ClassLike{}, false
}

func (c *Codebase) Function(name string) (Member, bool) {
	d, ok := c.index.Function(name)
	if !ok {
		return Member{}, false
	}
	f, ok := c.file(d.Path)
	if !ok {
		return Member{}, false
	}
	for fn := range f.Functions() {
		if fn.Span() == d.Symbol.Span() {
			return fn, true
		}
	}
	return Member{}, false
}

func (c *Codebase) Constant(name string) (Constant, bool) {
	d, ok := c.index.Constant(name)
	if !ok {
		return Constant{}, false
	}
	f, ok := c.file(d.Path)
	if !ok {
		return Constant{}, false
	}
	for k := range f.Constants() {
		if k.Span() == d.Symbol.Span() && k.NameSpan() == d.Symbol.NameSpan() {
			return k, true
		}
	}
	return Constant{}, false
}

type ancestor struct {
	decl ClassLike
	args []types.Type
}

type memberKey struct {
	kind symbols.MemberKind
	name string
}

type resolved struct {
	key        memberKey
	name       string
	member     Member
	owner      int
	docs       Member
	docsOwner  int
	visibility symbols.Visibility
}

type class struct {
	decl      ClassLike
	ancestors []ancestor
	members   []resolved
	arena     *types.Arena
}

const (
	ownClass        = -1
	ClassUnitEnum   = "UnitEnum"
	ClassBackedEnum = "BackedEnum"
)

type Class struct {
	cb *Codebase
	c  *class
}

func (c *Codebase) Class(name string) (Class, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cl := c.populate(strings.TrimPrefix(name, string(rune(token.CharBackslash))), map[string]bool{})
	return Class{c, cl}, cl != nil
}

func foldKey(name string) string { return strings.ToLower(name) }

func (c *Codebase) populate(name string, visiting map[string]bool) *class {
	key := foldKey(name)
	if cl, ok := c.classes[key]; ok {
		return cl
	}
	if visiting[key] {
		return nil
	}
	visiting[key] = true
	defer delete(visiting, key)
	decl, ok := c.decl(name)
	if !ok {
		c.classes[key] = nil
		return nil
	}
	cl := &class{decl: decl, arena: types.NewArena()}
	parents := slices.Collect(decl.Interfaces())
	if p := decl.Parent(); p != token.TextNone {
		parents = slices.Insert(parents, 0, p)
	}
	parents = slices.AppendSeq(parents, decl.Traits())
	parents = append(parents, implicitInterfaces(decl)...)
	for _, parentName := range parents {
		p := c.populate(parentName, visiting)
		if p == nil {
			continue
		}
		args := cl.argsFor(p.decl)
		cl.addAncestor(p.decl, args)
		bind := binding(p.decl, args)
		for _, a := range p.ancestors {
			lifted := make([]types.Type, len(a.args))
			for i, arg := range a.args {
				lifted[i] = cl.arena.Map(arg, bind)
			}
			cl.addAncestor(a.decl, lifted)
		}
	}
	cl.members = c.members(cl, visiting)
	cl.arena.Freeze()
	c.classes[key] = cl
	return cl
}

func implicitInterfaces(decl ClassLike) []string {
	if decl.Kind() != symbols.Enum {
		return nil
	}
	if decl.Backing().IsNil() {
		return []string{ClassUnitEnum}
	}
	return []string{ClassBackedEnum}
}

func (cl *class) addAncestor(decl ClassLike, args []types.Type) {
	if strings.EqualFold(decl.Name(), cl.decl.Name()) || cl.ancestorIndex(decl.Name()) != ownClass {
		return
	}
	cl.ancestors = append(cl.ancestors, ancestor{decl, args})
}

func (cl *class) ancestorIndex(name string) int {
	for i, a := range cl.ancestors {
		if strings.EqualFold(a.decl.Name(), name) {
			return i
		}
	}
	return ownClass
}

func (cl *class) argsFor(parent ClassLike) []types.Type {
	for h := range cl.decl.Inherits() {
		if strings.EqualFold(h.Name(), parent.Name()) {
			return fill(cl.arena, parent, slices.Collect(h.Args()))
		}
	}
	return fill(cl.arena, parent, nil)
}

func fill(a *types.Arena, decl ClassLike, given []types.Type) []types.Type {
	var args []types.Type
	i := 0
	for t := range decl.Templates() {
		switch {
		case i < len(given):
			args = append(args, given[i])
		case !t.Default().IsNil():
			args = append(args, t.Default())
		case !t.Bound().IsNil():
			args = append(args, t.Bound())
		default:
			args = append(args, a.Mixed(types.MixedAny))
		}
		i++
	}
	return args
}

func binding(owner ClassLike, args []types.Type) types.Mapping {
	return func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindTemplate || !strings.EqualFold(atom.Owner(), owner.Name()) {
			return types.Type{}, false
		}
		i := 0
		for t := range owner.Templates() {
			if t.Name() == atom.Name() && i < len(args) {
				return args[i], true
			}
			i++
		}
		return types.Type{}, false
	}
}

func keyOf(kind symbols.MemberKind, name string) memberKey {
	if kind == symbols.Method {
		name = foldKey(name)
	}
	return memberKey{kind, name}
}

func compareKeys(a, b memberKey) int {
	return cmp.Or(cmp.Compare(a.kind, b.kind), strings.Compare(a.name, b.name))
}

type memberSet struct {
	cl   *class
	seen map[memberKey]bool
	out  []resolved
}

func (s *memberSet) add(r resolved) {
	if s.seen[r.key] {
		return
	}
	s.seen[r.key] = true
	s.out = append(s.out, r)
}

func declaredOnly(m Member) bool { return m.Origin() == Declared }
func pseudoOnly(m Member) bool   { return m.Origin() != Declared }

func (c *Codebase) members(cl *class, visiting map[string]bool) []resolved {
	set := memberSet{cl: cl, seen: map[memberKey]bool{}}
	for _, keep := range [...]func(Member) bool{declaredOnly, pseudoOnly} {
		for m := range cl.decl.Members() {
			if keep(m) {
				set.add(resolved{key: keyOf(m.Kind(), m.Name()), name: m.Name(), member: m, owner: ownClass, docs: m, docsOwner: ownClass, visibility: m.Visibility()})
			}
		}
		for trait := range cl.decl.Traits() {
			if t := c.populate(trait, visiting); t != nil {
				set.addTrait(t, keep)
			}
		}
		parents := slices.Collect(cl.decl.Interfaces())
		if p := cl.decl.Parent(); p != token.TextNone {
			parents = slices.Insert(parents, 0, p)
		}
		parents = append(parents, implicitInterfaces(cl.decl)...)
		for _, name := range parents {
			if p := c.populate(name, visiting); p != nil {
				set.addInherited(p, keep)
			}
		}
	}
	set.inheritDocs(c, visiting)
	slices.SortFunc(set.out, func(a, b resolved) int { return compareKeys(a.key, b.key) })
	return set.out
}

func (s *memberSet) owner(from *class, owner int) int {
	if owner == ownClass {
		return s.cl.ancestorIndex(from.decl.Name())
	}
	return s.cl.ancestorIndex(from.ancestors[owner].decl.Name())
}

func (s *memberSet) addInherited(p *class, keep func(Member) bool) {
	for _, r := range p.members {
		if !keep(r.member) {
			continue
		}
		r.owner, r.docsOwner = s.owner(p, r.owner), s.owner(p, r.docsOwner)
		s.add(r)
	}
}

func (s *memberSet) addTrait(t *class, keep func(Member) bool) {
	for _, r := range t.members {
		if !keep(r.member) {
			continue
		}
		r.owner, r.docsOwner = s.owner(t, r.owner), s.owner(t, r.docsOwner)
		for a := range s.cl.decl.Adaptations() {
			if !strings.EqualFold(a.Method(), r.name) || a.Trait() != token.TextNone && !strings.EqualFold(a.Trait(), t.decl.Name()) {
				continue
			}
			visibility, changes := a.Visibility()
			if a.Alias() != token.TextNone {
				alias := r
				alias.key, alias.name = keyOf(symbols.Method, a.Alias()), a.Alias()
				if changes {
					alias.visibility = visibility
				}
				s.add(alias)
			} else if changes {
				r.visibility = visibility
			}
		}
		if r.key.kind != symbols.Method || !s.excluded(t.decl.Name(), r.name) {
			s.add(r)
		}
	}
}

func (s *memberSet) excluded(trait, method string) bool {
	for a := range s.cl.decl.Adaptations() {
		if !strings.EqualFold(a.Method(), method) {
			continue
		}
		for other := range a.InsteadOf() {
			if strings.EqualFold(other, trait) {
				return true
			}
		}
	}
	return false
}

func (s *memberSet) inheritDocs(c *Codebase, visiting map[string]bool) {
	for i := range s.out {
		r := &s.out[i]
		if r.owner != ownClass || documented(r.member) {
			continue
		}
		for _, a := range s.cl.ancestors {
			p := c.populate(a.decl.Name(), visiting)
			if p == nil {
				continue
			}
			if inherited, ok := p.lookup(r.key); ok && documented(inherited.docs) {
				r.docs, r.docsOwner = inherited.docs, s.owner(p, inherited.docsOwner)
				break
			}
		}
	}
}

func documented(m Member) bool {
	if !m.DocType().IsNil() {
		return true
	}
	for p := range m.Params() {
		if !p.DocType().IsNil() {
			return true
		}
	}
	return false
}

func (cl *class) lookup(key memberKey) (resolved, bool) {
	i, ok := slices.BinarySearchFunc(cl.members, key, func(r resolved, k memberKey) int { return compareKeys(r.key, k) })
	if !ok {
		return resolved{}, false
	}
	return cl.members[i], true
}

func (k Class) Decl() ClassLike { return k.c.decl }
func (k Class) Name() string    { return k.c.decl.Name() }

func (k Class) Ancestors() iter.Seq[ClassLike] {
	return func(yield func(ClassLike) bool) {
		for _, a := range k.c.ancestors {
			if !yield(a.decl) {
				return
			}
		}
	}
}

func (k Class) Extends(name string) bool {
	return strings.EqualFold(k.Name(), name) || k.c.ancestorIndex(name) != ownClass
}

func (k Class) ArgsOf(ancestorName string) ([]types.Type, bool) {
	i := k.c.ancestorIndex(ancestorName)
	if i == ownClass {
		return nil, false
	}
	return k.c.ancestors[i].args, true
}

func (k Class) Binding(dst *types.Arena, named types.Type) types.Mapping {
	given := make([]types.Type, 0, named.Len())
	for i := range named.Len() {
		given = append(given, named.At(i))
	}
	return binding(k.c.decl, fill(dst, k.c.decl, given))
}

func (k Class) member(kind symbols.MemberKind, name string) (Lookup, bool) {
	r, ok := k.c.lookup(keyOf(kind, name))
	return Lookup{k.c, r}, ok
}

func (k Class) Method(name string) (Lookup, bool)   { return k.member(symbols.Method, name) }
func (k Class) Property(name string) (Lookup, bool) { return k.member(symbols.Property, name) }
func (k Class) Constant(name string) (Lookup, bool) { return k.member(symbols.Constant, name) }
func (k Class) Case(name string) (Lookup, bool)     { return k.member(symbols.Case, name) }

func (k Class) Members() iter.Seq[Lookup] {
	return func(yield func(Lookup) bool) {
		for _, r := range k.c.members {
			if !yield(Lookup{k.c, r}) {
				return
			}
		}
	}
}

type Lookup struct {
	c *class
	r resolved
}

func (l Lookup) Member() Member                 { return l.r.member }
func (l Lookup) Name() string                   { return l.r.name }
func (l Lookup) Visibility() symbols.Visibility { return l.r.visibility }

func (l Lookup) Declaring() ClassLike {
	if l.r.owner == ownClass {
		return l.c.decl
	}
	return l.c.ancestors[l.r.owner].decl
}

func (l Lookup) inClass(dst *types.Arena, t types.Type, owner int) types.Type {
	if t.IsNil() || owner == ownClass {
		return dst.Import(t)
	}
	from := l.c.ancestors[owner]
	bind := binding(from.decl, from.args)
	trait := from.decl.Kind() == symbols.Trait
	return dst.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindNamed && strings.EqualFold(atom.Class(), from.decl.Name()) && (trait || atom.Late() != types.Exact) {
			return dst.Named(l.c.decl.Name(), atom.Late()), true
		}
		return bind(atom)
	})
}

func (l Lookup) Type(dst *types.Arena) types.Type {
	if doc := l.r.docs.DocType(); !doc.IsNil() {
		return l.inClass(dst, doc, l.r.docsOwner)
	}
	if value := l.r.member.Value(); l.r.member.Kind() == symbols.Constant && !value.IsNil() {
		return l.inClass(dst, value, l.r.owner)
	}
	return l.inClass(dst, l.r.member.Native(), l.r.owner)
}

func (l Lookup) Params() iter.Seq[Param] { return l.r.member.Params() }

func (l Lookup) ParamType(dst *types.Arena, i int) types.Type {
	p, ok := nth(l.r.member.Params(), i)
	if !ok {
		return types.Type{}
	}
	if doc := p.DocType(); !doc.IsNil() {
		return l.inClass(dst, doc, l.r.owner)
	}
	if inherited, ok := nth(l.r.docs.Params(), i); ok && !inherited.DocType().IsNil() {
		return l.inClass(dst, inherited.DocType(), l.r.docsOwner)
	}
	return l.inClass(dst, p.Native(), l.r.owner)
}

func nth[V any](seq iter.Seq[V], i int) (V, bool) {
	for v := range seq {
		if i == 0 {
			return v, true
		}
		i--
	}
	var zero V
	return zero, false
}
