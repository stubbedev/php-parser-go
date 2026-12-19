package codex

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	errSupplied          = "codex: parsing the supplied source of %s at %s: %v"
	errSuppliedElsewhere = "codex: the source supplied at %s does not declare %s"
	ownClass             = -1
	keyBuffer            = 128
	classSeparator       = string(rune(token.CharBackslash))
	ClassUnitEnum        = "UnitEnum"
	ClassBackedEnum      = "BackedEnum"
)

type classMap = map[string]*class

type source struct {
	file    *File
	aliases []string
}

type ClassSource func(name string) (path, src string, ok bool)

type Codebase struct {
	index    *project.Index
	builtins *File
	version  token.Version
	supply   ClassSource
	supplies []string
	files    map[string]source
	read     atomic.Pointer[classMap]
	mu       sync.Mutex
	dirty    classMap
	misses   int
	users    map[string][]*class
	visiting []string
	parents  []*class
	scratch  []resolved
	owners   []owner
	checkers sync.Pool
}

func New(index *project.Index, version token.Version) *Codebase {
	c := &Codebase{index: index, builtins: Builtins(version), version: version, files: map[string]source{}, users: map[string][]*class{}}
	c.checkers.New = func() any { return types.NewChecker(c) }
	c.read.Store(&classMap{})
	return c
}

func (c *Codebase) Set(path string, f *File) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := hostfs.Key(path)
	old := c.files[key]
	now := source{file: f, aliases: c.aliasKeys(path)}
	c.files[key] = now
	return c.retrySupply(c.invalidateAll(old, now))
}

func (c *Codebase) SupplyClasses(s ClassSource) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.supply = s
	c.retrySupply(nil)
}

func (c *Codebase) retrySupply(changed []string) []string {
	for _, key := range c.supplies {
		changed = c.invalidate(key, changed)
	}
	c.supplies = c.supplies[:0]
	return changed
}

func (c *Codebase) Remove(path string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := hostfs.Key(path)
	old, ok := c.files[key]
	if !ok {
		return nil
	}
	delete(c.files, key)
	return c.retrySupply(c.invalidateAll(old, source{aliases: c.aliasKeys(path)}))
}

func (c *Codebase) aliasKeys(path string) []string {
	t, ok := c.index.Table(path)
	if !ok {
		return nil
	}
	var keys []string
	for a := range t.Aliases() {
		keys = append(keys, string(token.AppendLowerASCII(nil, a.Name())))
	}
	return keys
}

func (c *Codebase) invalidateAll(sources ...source) []string {
	var changed []string
	for _, s := range sources {
		if s.file != nil {
			for i := range s.file.classes {
				changed = c.invalidate(string(token.AppendLowerASCII(nil, s.file.str(s.file.classes[i].name))), changed)
			}
		}
		for _, key := range s.aliases {
			changed = c.invalidate(key, changed)
		}
	}
	return changed
}

func (c *Codebase) invalidate(key string, changed []string) []string {
	if cl, ok := c.entries()[key]; ok && !cl.stale.Load() {
		cl.stale.Store(true)
		delete(c.dirty, key)
		changed = append(changed, key)
	}
	users := c.users[key]
	delete(c.users, key)
	for _, u := range users {
		if !u.stale.Load() {
			changed = c.invalidate(u.key, changed)
		}
	}
	return changed
}

func (c *Codebase) entries() classMap {
	if c.dirty != nil {
		return c.dirty
	}
	return *c.read.Load()
}

func (c *Codebase) cached(key []byte) (*class, bool) {
	cl, ok := c.entries()[string(key)]
	if !ok || cl.stale.Load() {
		return nil, false
	}
	if c.dirty == nil {
		return cl, true
	}
	if c.misses++; c.misses >= len(c.dirty) {
		published := c.dirty
		c.read.Store(&published)
		c.dirty, c.misses = nil, 0
	}
	return cl, true
}

func (c *Codebase) store(cl *class) {
	if c.dirty == nil {
		read := *c.read.Load()
		c.dirty = make(classMap, len(read)+1)
		for k, v := range read {
			if !v.stale.Load() {
				c.dirty[k] = v
			}
		}
	}
	c.dirty[cl.key] = cl
}

func (c *Codebase) depend(user *class, key string) {
	users := c.users[key]
	if len(users) == cap(users) {
		users = slices.DeleteFunc(users, func(u *class) bool { return u.stale.Load() })
	}
	c.users[key] = append(users, user)
}

func (c *Codebase) file(path string) (*File, bool) {
	if path == builtins.Path {
		return c.builtins, true
	}
	s, ok := c.files[hostfs.Key(path)]
	return s.file, ok
}

func at[R any](records []R, span func(*R) ast.Span, want ast.Span) (int, bool) {
	i := sort.Search(len(records), func(i int) bool { return span(&records[i]).Start >= want.Start })
	return i, i < len(records) && span(&records[i]) == want
}

func cut[R any](records []R, l list) []R { return records[l.first : l.first+l.count] }

func classSpan(r *classRecord) ast.Span       { return r.span }
func memberSpan(r *memberRecord) ast.Span     { return r.span }
func constantSpan(r *constantRecord) ast.Span { return r.span }

func (c *Codebase) decl(name string) (ClassLike, bool) {
	d, ok := c.index.Class(name)
	if !ok {
		return c.supplied(name)
	}
	f, ok := c.file(d.Path)
	if !ok {
		return ClassLike{}, false
	}
	i, ok := at(f.classes, classSpan, d.Symbol.Span())
	return ClassLike{f, uint32(i)}, ok
}

func (c *Codebase) supplied(name string) (ClassLike, bool) {
	if c.supply == nil {
		return ClassLike{}, false
	}
	c.supplies = append(c.supplies, string(token.AppendLowerASCII(nil, name)))
	path, src, ok := c.supply(name)
	if !ok {
		return ClassLike{}, false
	}
	f, err := scanSupplied(src, c.version)
	if err != nil {
		panic(fmt.Sprintf(errSupplied, name, path, err))
	}
	c.files[hostfs.Key(path)] = source{file: f}
	for k := range f.Classes() {
		if strings.EqualFold(k.Name(), name) {
			return k, true
		}
	}
	panic(fmt.Sprintf(errSuppliedElsewhere, path, name))
}

func scanSupplied(src string, version token.Version) (*File, error) {
	var f *File
	err := parser.Inspect(src, version, func(t *ast.File) { f = Scan(t, src, names.Resolve(t, src)) })
	return f, err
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
	i, ok := at(f.functions, memberSpan, d.Symbol.Span())
	return Member{f, uint32(i), fileFunctions}, ok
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
	i, _ := at(f.constants, constantSpan, d.Symbol.Span())
	for ; i < len(f.constants) && f.constants[i].span == d.Symbol.Span(); i++ {
		if f.constants[i].nameSpan == d.Symbol.NameSpan() {
			return Constant{f, uint32(i)}, true
		}
	}
	return Constant{}, false
}

type ancestor struct {
	cls  *class
	args list
}

type owner int16

type resolved struct {
	name       string
	member     uint32
	docs       uint32
	owner      owner
	docsOwner  owner
	kind       symbols.MemberKind
	visibility symbols.Visibility
}

type class struct {
	cb        *Codebase
	key       string
	decl      ClassLike
	ancestors []ancestor
	args      []types.Type
	members   []resolved
	arena     *types.Arena
	stale     atomic.Bool
}

type Class struct {
	c *class
}

func (c *Codebase) Class(name string) (Class, bool) {
	name = strings.TrimPrefix(name, classSeparator)
	var buf [keyBuffer]byte
	key := token.AppendLowerASCII(buf[:0], name)
	if cl, ok := (*c.read.Load())[string(key)]; ok && !cl.stale.Load() {
		return cl.view()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cl, _ := c.populate(name, key)
	if cl == nil {
		return Class{}, false
	}
	return cl.view()
}

func (cl *class) found() bool { return cl.decl.f != nil }

func (cl *class) declaring(o owner) ClassLike {
	if o == ownClass {
		return cl.decl
	}
	return cl.ancestors[o].cls.decl
}

func (cl *class) member(o owner, i uint32) Member { return Member{cl.declaring(o).f, i, classMembers} }

func (cl *class) memberOf(r *resolved) Member { return cl.member(r.owner, r.member) }

func (cl *class) docsOf(r *resolved) Member { return cl.member(r.docsOwner, r.docs) }

func (cl *class) view() (Class, bool) {
	if !cl.found() {
		return Class{}, false
	}
	return Class{cl}, true
}

func (c *Codebase) populate(name string, key []byte) (*class, string) {
	if cl, ok := c.cached(key); ok {
		return cl, cl.key
	}
	for _, v := range c.visiting {
		if v == string(key) {
			return nil, v
		}
	}
	cl := &class{cb: c, key: string(key)}
	c.visiting = append(c.visiting, cl.key)
	defer func() { c.visiting = c.visiting[:len(c.visiting)-1] }()
	if decl, ok := c.decl(name); ok {
		cl.decl = decl
		c.link(cl)
	}
	c.store(cl)
	return cl, cl.key
}

func (c *Codebase) dependency(user *class, name string) *class {
	var buf [keyBuffer]byte
	p, key := c.populate(name, token.AppendLowerASCII(buf[:0], name))
	c.depend(user, key)
	if p == nil || !p.found() {
		return nil
	}
	return p
}

func (c *Codebase) link(cl *class) {
	if declName := cl.decl.Name(); !strings.EqualFold(declName, cl.key) {
		c.depend(cl, string(token.AppendLowerASCII(nil, declName)))
	}
	base := len(c.parents)
	defer func() { c.parents = c.parents[:base] }()
	r, f := cl.decl.r(), cl.decl.f
	if r.parent.length > 0 {
		c.inherit(cl, f.str(r.parent))
	}
	for _, n := range cut(f.names, r.interfaces) {
		c.inherit(cl, f.str(n))
	}
	for _, n := range cut(f.names, r.traits) {
		c.inherit(cl, f.str(n))
	}
	for _, n := range implicitInterfaces(cl.decl) {
		c.inherit(cl, n)
	}
	inherited := int(r.interfaces.count)
	if r.parent.length > 0 {
		inherited++
	}
	c.members(cl, directParents{all: c.parents[base:], traitsAt: inherited, traits: int(r.traits.count)})
	if cl.arena != nil {
		cl.arena.Freeze()
	}
}

func (c *Codebase) inherit(cl *class, name string) {
	p := c.dependency(cl, name)
	c.parents = append(c.parents, p)
	if p == nil {
		return
	}
	args := cl.argsFor(p.decl)
	cl.addAncestor(p, args)
	if len(p.ancestors) == 0 {
		return
	}
	for _, a := range p.ancestors {
		first := len(cl.args)
		for _, arg := range cut(p.args, a.args) {
			cl.args = append(cl.args, cl.ownArena().Map(arg, func(atom types.Type) (types.Type, bool) {
				return p.decl.argOf(cut(cl.args, args), atom)
			}))
		}
		if !cl.addAncestor(a.cls, list{uint32(first), uint32(len(cl.args) - first)}) {
			cl.args = cl.args[:first]
		}
	}
}

func (cl *class) ownArena() *types.Arena {
	if cl.arena == nil {
		cl.arena = types.NewArena()
	}
	return cl.arena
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

func (cl *class) addAncestor(p *class, args list) bool {
	if strings.EqualFold(p.decl.Name(), cl.decl.Name()) || cl.ancestorIndex(p.decl.Name()) != ownClass {
		return false
	}
	cl.ancestors = append(cl.ancestors, ancestor{p, args})
	return true
}

func (cl *class) ancestorIndex(name string) int {
	for i, a := range cl.ancestors {
		if strings.EqualFold(a.cls.decl.Name(), name) {
			return i
		}
	}
	return ownClass
}

func (cl *class) argsFor(parent ClassLike) list {
	first := len(cl.args)
	given, declared := Inherit{}, false
	for h := range cl.decl.Inherits() {
		if strings.EqualFold(h.Name(), parent.Name()) {
			given, declared = h, true
			break
		}
	}
	for i := range parent.NumTemplates() {
		if declared && i < given.NumArgs() {
			cl.args = append(cl.args, given.Arg(i))
		} else {
			cl.args = append(cl.args, templateArg(parent.Template(i), cl.ownArena))
		}
	}
	return list{uint32(first), uint32(len(cl.args) - first)}
}

func templateArg(t Template, arena func() *types.Arena) types.Type {
	switch {
	case !t.Default().IsNil():
		return t.Default()
	case !t.Bound().IsNil():
		return t.Bound()
	}
	return arena().Mixed(types.MixedAny)
}

func (c ClassLike) argOf(args []types.Type, atom types.Type) (types.Type, bool) {
	if i, ok := c.templateIndex(atom); ok && i < len(args) {
		return args[i], true
	}
	return types.Type{}, false
}

func (c ClassLike) templateIndex(atom types.Type) (int, bool) {
	if atom.Kind() != types.KindTemplate || !strings.EqualFold(atom.Owner(), c.Name()) {
		return 0, false
	}
	for i, t := range cut(c.f.templates, c.r().templates) {
		if c.f.str(t.name) == atom.Name() {
			return i, true
		}
	}
	return 0, false
}

func unbound(types.Type) (types.Type, bool) { return types.Type{}, false }

func compareMember(kind symbols.MemberKind, name string, r *resolved) int {
	if c := cmp.Compare(r.kind, kind); c != 0 {
		return c
	}
	if kind == symbols.Method {
		return token.CompareFoldASCII(r.name, name)
	}
	return strings.Compare(r.name, name)
}

func compareResolved(a, b resolved) int { return compareMember(b.kind, b.name, &a) }

type memberSet struct {
	cl     *class
	out    []resolved
	owners []owner
}

func (s *memberSet) add(r resolved) { s.out = append(s.out, r) }

func declaredOnly(r *memberRecord) bool { return r.origin == Declared }
func pseudoOnly(r *memberRecord) bool   { return r.origin != Declared }

func hiddenProperty(r *memberRecord) bool {
	return r.kind == symbols.Property && r.visibility == symbols.Private && r.origin == Declared
}

func visibleDeclared(r *memberRecord) bool { return declaredOnly(r) && !hiddenProperty(r) }
func pseudoOrHidden(r *memberRecord) bool  { return pseudoOnly(r) || hiddenProperty(r) }

type memberPass struct {
	own, parent func(*memberRecord) bool
}

var memberPasses = [...]memberPass{{declaredOnly, visibleDeclared}, {pseudoOnly, pseudoOrHidden}}

type directParents struct {
	all      []*class
	traitsAt int
	traits   int
}

func (d directParents) traitClasses() []*class { return d.all[d.traitsAt : d.traitsAt+d.traits] }

func (d directParents) inherited() [2][]*class {
	return [2][]*class{d.all[:d.traitsAt], d.all[d.traitsAt+d.traits:]}
}

func (c *Codebase) members(cl *class, direct directParents) {
	set := memberSet{cl: cl, out: c.scratch[:0], owners: c.owners[:0]}
	f, own := cl.decl.f, cl.decl.r().members
	for _, pass := range memberPasses {
		for i := own.first; i < own.first+own.count; i++ {
			if r := &f.members[i]; pass.own(r) {
				set.add(resolved{name: f.str(r.name), member: i, docs: i, owner: ownClass, docsOwner: ownClass, kind: r.kind, visibility: r.visibility})
			}
		}
		for _, t := range direct.traitClasses() {
			if t != nil {
				set.addTrait(t, pass.own)
			}
		}
		for _, parents := range direct.inherited() {
			for _, p := range parents {
				if p != nil {
					set.addInherited(p, pass.parent)
				}
			}
		}
	}
	slices.SortStableFunc(set.out, compareResolved)
	set.out = slices.CompactFunc(set.out, func(a, b resolved) bool { return compareResolved(a, b) == 0 })
	set.inheritDocs()
	cl.members = slices.Clone(set.out)
	c.scratch, c.owners = set.out[:0], set.owners[:0]
}

func (s *memberSet) owner(from *class, o owner) owner {
	return owner(s.cl.ancestorIndex(from.declaring(o).Name()))
}

func (s *memberSet) mapOwners(from *class) {
	s.owners = append(s.owners[:0], s.owner(from, ownClass))
	for i := range from.ancestors {
		s.owners = append(s.owners, s.owner(from, owner(i)))
	}
}

func (s *memberSet) mapped(o owner) owner { return s.owners[o-ownClass] }

func (s *memberSet) addInherited(p *class, keep func(*memberRecord) bool) {
	s.mapOwners(p)
	for _, r := range p.members {
		if !keep(p.memberOf(&r).r()) {
			continue
		}
		r.owner, r.docsOwner = s.mapped(r.owner), s.mapped(r.docsOwner)
		s.add(r)
	}
}

func (s *memberSet) addTrait(t *class, keep func(*memberRecord) bool) {
	s.mapOwners(t)
	for _, r := range t.members {
		if !keep(t.memberOf(&r).r()) {
			continue
		}
		r.owner, r.docsOwner = s.mapped(r.owner), s.mapped(r.docsOwner)
		for a := range s.cl.decl.Adaptations() {
			if !strings.EqualFold(a.Method(), r.name) || a.Trait() != token.TextNone && !strings.EqualFold(a.Trait(), t.decl.Name()) {
				continue
			}
			visibility, changes := a.Visibility()
			if a.Alias() != token.TextNone {
				alias := r
				alias.kind, alias.name = symbols.Method, a.Alias()
				if changes {
					alias.visibility = visibility
				}
				s.add(alias)
			} else if changes {
				r.visibility = visibility
			}
		}
		if r.kind != symbols.Method || !s.excluded(t.decl.Name(), r.name) {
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

func (s *memberSet) inheritDocs() {
	for i := range s.out {
		r := &s.out[i]
		if r.owner != ownClass || documented(s.cl.memberOf(r)) {
			continue
		}
		for _, a := range s.cl.ancestors {
			if inherited, ok := a.cls.lookup(r.kind, r.name); ok && documented(a.cls.docsOf(inherited)) {
				r.docs, r.docsOwner = inherited.docs, s.owner(a.cls, inherited.docsOwner)
				break
			}
		}
	}
}

func documented(m Member) bool {
	r := m.r()
	if r.docType != 0 {
		return true
	}
	for _, p := range cut(m.f.params, r.params) {
		if p.docType != 0 || p.closureThis != 0 {
			return true
		}
	}
	return false
}

func (cl *class) lookup(kind symbols.MemberKind, name string) (*resolved, bool) {
	i, ok := slices.BinarySearchFunc(cl.members, name, func(r resolved, name string) int { return compareMember(kind, name, &r) })
	if !ok {
		return nil, false
	}
	return &cl.members[i], true
}

func (k Class) Decl() ClassLike { return k.c.decl }
func (k Class) Name() string    { return k.c.decl.Name() }

func (k Class) Ancestors() iter.Seq[ClassLike] {
	return func(yield func(ClassLike) bool) {
		for _, a := range k.c.ancestors {
			if !yield(a.cls.decl) {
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
	args := k.c.ancestors[i].args
	return slices.Clip(cut(k.c.args, args)), true
}

func (k Class) Binding(dst *types.Arena, named types.Type) types.Mapping {
	decl := k.c.decl
	if decl.NumTemplates() == 0 {
		return unbound
	}
	return func(atom types.Type) (types.Type, bool) {
		return decl.boundArg(dst, named, atom)
	}
}

func (k Class) Bind(dst *types.Arena, named, atom types.Type) (types.Type, bool) {
	return k.c.decl.boundArg(dst, named, atom)
}

func (c ClassLike) boundArg(dst *types.Arena, named, atom types.Type) (types.Type, bool) {
	i, ok := c.templateIndex(atom)
	switch {
	case !ok:
		return types.Type{}, false
	case i < named.Len():
		return named.At(i), true
	}
	return templateArg(c.Template(i), func() *types.Arena { return dst }), true
}

func (k Class) member(kind symbols.MemberKind, name string) (Lookup, bool) {
	r, ok := k.c.lookup(kind, name)
	if !ok {
		return Lookup{}, false
	}
	return Lookup{k.c, *r}, true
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

func (l Lookup) Member() Member                 { return l.c.memberOf(&l.r) }
func (l Lookup) Name() string                   { return l.r.name }
func (l Lookup) Visibility() symbols.Visibility { return l.r.visibility }

func (l Lookup) Declaring() ClassLike { return l.c.declaring(l.r.owner) }

func (l Lookup) inClass(dst *types.Arena, t types.Type, o owner) types.Type {
	if t.IsNil() || o == ownClass {
		return dst.Import(t)
	}
	from := l.c.ancestors[o]
	decl := from.cls.decl
	args := cut(l.c.args, from.args)
	trait := decl.Kind() == symbols.Trait
	return dst.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindNamed && strings.EqualFold(atom.Class(), decl.Name()) && (trait || atom.Late() != types.Exact) {
			return dst.Named(l.c.decl.Name(), atom.Late()), true
		}
		return decl.argOf(args, atom)
	})
}

func (l Lookup) Type(dst *types.Arena) types.Type {
	m := l.Member()
	if doc := l.c.docsOf(&l.r).DocType(); !doc.IsNil() {
		return l.decided(dst, m.Native(), l.inClass(dst, doc, l.r.docsOwner))
	}
	if value := m.Value(); l.r.kind == symbols.Constant && !value.IsNil() {
		return l.inClass(dst, value, l.r.owner)
	}
	return l.inClass(dst, m.Native(), l.r.owner)
}

func (l Lookup) decided(dst *types.Arena, native, doc types.Type) types.Type {
	if l.r.docsOwner == l.r.owner || native.IsNil() {
		return doc
	}
	own := l.inClass(dst, native, l.r.owner)
	if l.c.cb.contains(own, doc) {
		return doc
	}
	return own
}

func (l Lookup) SelfOut(dst *types.Arena) types.Type {
	return l.inClass(dst, l.c.docsOf(&l.r).SelfOut(), l.r.docsOwner)
}

func (l Lookup) Params() iter.Seq[Param] { return l.Member().Params() }

func (l Lookup) ParamType(dst *types.Arena, i int) types.Type {
	m := l.Member()
	if i >= m.NumParams() {
		return types.Type{}
	}
	p := m.Param(i)
	if doc := p.DocType(); !doc.IsNil() {
		return l.inClass(dst, doc, l.r.owner)
	}
	if docs := l.c.docsOf(&l.r); i < docs.NumParams() {
		if doc := docs.Param(i).DocType(); !doc.IsNil() {
			return l.inClass(dst, doc, l.r.docsOwner)
		}
	}
	return l.inClass(dst, p.Native(), l.r.owner)
}

func (l Lookup) ParamClosureThis(dst *types.Arena, i int) types.Type {
	if docs := l.c.docsOf(&l.r); i < docs.NumParams() {
		return l.inClass(dst, docs.Param(i).ClosureThis(), l.r.docsOwner)
	}
	return types.Type{}
}
