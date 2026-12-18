package names

import (
	"cmp"
	"iter"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type Symbol uint8

const (
	Class Symbol = iota
	Function
	Constant
	numSymbols
)

type Role uint8

const (
	Reference Role = iota
	Declaration
	Import
)

type Resolved struct {
	Name     string
	Symbol   Symbol
	Role     Role
	Fallback bool
}

func (r Resolved) Global() string { return lexer.LastSegment(r.Name) }

type Table struct {
	entries []entry
	text    string
	scopes  string
}

type entry struct {
	id       ast.NodeID
	at       uint32
	length   uint32
	symbol   Symbol
	role     Role
	fallback bool
}

func (t *Table) resolved(e entry) Resolved {
	return Resolved{Name: t.text[e.at : e.at+e.length], Symbol: e.symbol, Role: e.role, Fallback: e.fallback}
}

func byID(e entry, id ast.NodeID) int { return cmp.Compare(e.id, id) }

func (t *Table) Lookup(id ast.NodeID) (Resolved, bool) {
	i, found := slices.BinarySearchFunc(t.entries, id, byID)
	if !found {
		return Resolved{}, false
	}
	return t.resolved(t.entries[i]), true
}

func (t *Table) Len() int { return len(t.entries) }

func (t *Table) All() iter.Seq2[ast.NodeID, Resolved] {
	return func(yield func(ast.NodeID, Resolved) bool) {
		for _, e := range t.entries {
			if !yield(e.id, t.resolved(e)) {
				return
			}
		}
	}
}

const (
	separator    = token.CharBackslash
	triviaStarts = string(rune(token.CharSpace)) + string(rune(token.CharTab)) + string(rune(token.CharNewline)) + string(rune(token.CharCarriageReturn)) + string(rune(token.CharVerticalTab)) + string(rune(token.CharFormFeed)) + string(rune(token.CharSlash)) + string(rune(token.CharHash))
	nameSelf     = "self"
	nameParent   = "parent"
	nameStatic   = "static"
	nameTrue     = "true"
	nameFalse    = "false"
	nameNull     = "null"
	typeBool     = "bool"
	typeInt      = "int"
	typeFloat    = "float"
	typeString   = "string"
	typeIterable = "iterable"
	typeObject   = "object"
	typeMixed    = "mixed"
	typeVoid     = "void"
	typeNever    = "never"
	typeArray    = "array"
	typeCallable = "callable"
	bitsPerWord  = 64
	fieldEnd     = 0
)

var (
	enclosingClass = set(nameSelf, nameParent, nameStatic)
	builtinConsts  = set(nameTrue, nameFalse, nameNull)
	builtinTypes   = map[string]token.Version{
		typeArray: token.PHP74, typeCallable: token.PHP74, typeBool: token.PHP74, typeInt: token.PHP74,
		typeFloat: token.PHP74, typeString: token.PHP74, typeIterable: token.PHP74, typeVoid: token.PHP74,
		typeObject: token.PHP74, nameNull: token.PHP80, nameFalse: token.PHP80, typeMixed: token.PHP80,
		typeNever: token.PHP81, nameTrue: token.PHP82,
	}
)

var startsTrivia = func() (table [256]bool) {
	for i := range len(triviaStarts) {
		table[triviaStarts[i]] = true
	}
	return table
}()

func hasTrivia(text string) bool {
	for i := range len(text) {
		if startsTrivia[text[i]] {
			return true
		}
	}
	return false
}

func set(words ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(words))
	for _, w := range words {
		m[w] = struct{}{}
	}
	return m
}

type importAt struct {
	target string
	at     uint32
}

type scope struct {
	start     uint32
	namespace string
	imports   [numSymbols]map[string][]importAt
}

type resolver struct {
	tree     *ast.File
	src      string
	version  token.Version
	scopes   []scope
	claimed  []uint64
	entries  []entry
	text     []byte
	interned map[string]uint32
	scratch  []byte
	key      []byte
	shape    []byte
}

var resolvers = sync.Pool{New: func() any { return &resolver{interned: map[string]uint32{}} }}

func Resolve(tree *ast.File, src string) *Table {
	return Update(nil, tree, src, nil)
}

func Update(prev *Table, tree *ast.File, src string, reused []ast.Relocation) *Table {
	r := resolvers.Get().(*resolver)
	defer r.release()
	r.tree, r.src, r.version = tree, src, tree.Version
	r.readScopes(tree.Program())
	if prev == nil || prev.scopes != string(r.shape) {
		reused = nil
	}
	r.scan(prev, reused)
	slices.SortFunc(r.entries, func(a, b entry) int { return cmp.Compare(a.id, b.id) })
	return &Table{entries: slices.Clone(r.entries), text: string(r.text), scopes: string(r.shape)}
}

func (r *resolver) release() {
	clear(r.scopes)
	clear(r.interned)
	r.tree, r.src = nil, ""
	r.scopes, r.claimed, r.entries, r.text, r.shape = r.scopes[:0], r.claimed[:0], r.entries[:0], r.text[:0], r.shape[:0]
	resolvers.Put(r)
}

func (r *resolver) readScopes(program ast.Program) {
	r.open(0, "")
	for _, s := range program.Stmts().All() {
		r.topLevel(s)
	}
}

func (r *resolver) open(start uint32, namespace string) {
	r.scopes = append(r.scopes, scope{start: start, namespace: namespace})
	r.shape = append(append(r.shape, namespace...), fieldEnd)
}

func (r *resolver) topLevel(s ast.Stmt) {
	switch s.Kind() {
	case ast.KindNamespace:
		ns := as[ast.Namespace](s)
		name := ""
		if n := ns.Name(); !n.IsNil() {
			name = r.canonical(n.Span().Text(r.src))
		}
		r.open(ns.Span().Start, name)
		if !ns.Braced() {
			return
		}
		for _, inner := range ns.Stmts().All() {
			r.topLevel(inner)
		}
		r.open(ns.Span().End, "")
	case ast.KindUse:
		r.use(as[ast.Use](s))
	}
}

func (r *resolver) use(u ast.Use) {
	prefix := ""
	if p := u.Prefix(); !p.IsNil() {
		prefix = strings.TrimPrefix(r.canonical(p.Span().Text(r.src)), string(separator))
	}
	sc := &r.scopes[len(r.scopes)-1]
	for _, item := range u.Items().All() {
		if item.IsNil() || item.Name().IsNil() {
			continue
		}
		name := item.Name()
		sym := importSymbol(item.Token())
		target := strings.TrimPrefix(r.canonical(name.Span().Text(r.src)), string(separator))
		if prefix != "" {
			target = prefix + string(separator) + target
		}
		alias := lexer.LastSegment(target)
		if a := item.Alias(); !a.IsNil() {
			alias = a.Span().Text(r.src)
		}
		if sc.imports[sym] == nil {
			sc.imports[sym] = map[string][]importAt{}
		}
		key := string(r.aliasKey(alias, sym))
		sc.imports[sym][key] = append(sc.imports[sym][key], importAt{target, u.Span().End})
		r.shape = append(append(append(append(r.shape, byte(sym)), key...), fieldEnd), target...)
		r.shape = append(r.shape, fieldEnd)
		r.scratch = append(r.scratch[:0], target...)
		r.add(name.ID(), sym, Import, false)
	}
}

func importSymbol(k token.Kind) Symbol {
	switch k {
	case token.Function:
		return Function
	case token.Const:
		return Constant
	}
	return Class
}

func (r *resolver) scopeAt(at uint32) *scope {
	i, _ := slices.BinarySearchFunc(r.scopes, at+1, func(s scope, at uint32) int { return cmp.Compare(s.start, at) })
	return &r.scopes[i-1]
}

func (r *resolver) imported(sc *scope, sym Symbol, alias string, at uint32) (string, bool) {
	list := sc.imports[sym][string(r.aliasKey(alias, sym))]
	for _, imp := range slices.Backward(list) {
		if imp.at <= at {
			return imp.target, true
		}
	}
	return "", false
}

func as[T ast.View[T], V ast.View[V]](n V) T {
	t, _ := ast.As[T](n)
	return t
}

func (r *resolver) scan(prev *Table, reused []ast.Relocation) {
	n := r.tree.NumNodes()
	words := (n + bitsPerWord - 1) / bitsPerWord
	r.claimed = slices.Grow(r.claimed[:0], words)[:words]
	clear(r.claimed)
	next := len(reused) - 1
	for id := ast.NodeID(n - 1); id > 0; id-- {
		if next >= 0 && id < reused[next].To().End {
			r.relocate(prev, reused[next])
			id = reused[next].To().Start
			next--
			continue
		}
		r.node(r.tree.Node(id))
	}
}

func (r *resolver) relocate(prev *Table, moved ast.Relocation) {
	from := moved.From()
	start, _ := slices.BinarySearchFunc(prev.entries, from.Start, byID)
	end, _ := slices.BinarySearchFunc(prev.entries[start:], from.End, byID)
	for _, e := range slices.Backward(prev.entries[start : start+end]) {
		if e.role == Import {
			continue
		}
		r.scratch = append(r.scratch[:0], prev.text[e.at:e.at+e.length]...)
		r.add(moved.ID(e.id), e.symbol, e.role, e.fallback)
	}
}

func (r *resolver) claim(e ast.Expr, sym Symbol) {
	fetch, ok := ast.As[ast.ConstFetch](e)
	if !ok {
		return
	}
	r.claimed[fetch.ID()/bitsPerWord] |= 1 << (fetch.ID() % bitsPerWord)
	r.reference(fetch.Name(), sym)
}

func (r *resolver) isClaimed(id ast.NodeID) bool {
	return r.claimed[id/bitsPerWord]&(1<<(id%bitsPerWord)) != 0
}

func (r *resolver) classes(names ast.Nodes[ast.Name]) {
	for _, name := range names.All() {
		r.reference(name, Class)
	}
}

func (r *resolver) node(n ast.Node) {
	switch n.Kind() {
	case ast.KindCall:
		r.claim(as[ast.Call](n).Callee(), Function)
	case ast.KindNew:
		r.claim(as[ast.New](n).Class(), Class)
	case ast.KindStaticCall:
		r.claim(as[ast.StaticCall](n).Class(), Class)
	case ast.KindClassConstFetch:
		r.claim(as[ast.ClassConstFetch](n).Class(), Class)
	case ast.KindStaticPropertyFetch:
		r.claim(as[ast.StaticPropertyFetch](n).Class(), Class)
	case ast.KindInstanceOf:
		r.claim(as[ast.InstanceOf](n).Class(), Class)
	case ast.KindConstFetch:
		if !r.isClaimed(n.ID()) {
			r.reference(as[ast.ConstFetch](n).Name(), Constant)
		}
	case ast.KindNamedType:
		r.typeName(as[ast.NamedType](n).Name())
	case ast.KindAttribute:
		r.reference(as[ast.Attribute](n).Name(), Class)
	case ast.KindCatch:
		r.classes(as[ast.Catch](n).Types())
	case ast.KindTraitUse:
		r.classes(as[ast.TraitUse](n).Traits())
	case ast.KindTraitAdaptation:
		a := as[ast.TraitAdaptation](n)
		r.reference(a.Trait(), Class)
		r.classes(a.InsteadOf())
	case ast.KindClassDecl:
		c := as[ast.ClassDecl](n)
		r.declare(c.Name(), Class)
		r.reference(c.Extends(), Class)
		r.classes(c.Implements())
	case ast.KindInterfaceDecl:
		i := as[ast.InterfaceDecl](n)
		r.declare(i.Name(), Class)
		r.classes(i.Extends())
	case ast.KindEnumDecl:
		e := as[ast.EnumDecl](n)
		r.declare(e.Name(), Class)
		r.classes(e.Implements())
	case ast.KindTraitDecl:
		r.declare(as[ast.TraitDecl](n).Name(), Class)
	case ast.KindFunctionDecl:
		r.declare(as[ast.FunctionDecl](n).Name(), Function)
	case ast.KindConst:
		for _, item := range as[ast.Const](n).Items().All() {
			if !item.IsNil() {
				r.declare(item.Name(), Constant)
			}
		}
	}
}

func (r *resolver) declare(id ast.Identifier, sym Symbol) {
	if id.IsNil() {
		return
	}
	span := id.Span()
	r.scratch = r.qualify(r.scratch[:0], r.scopeAt(span.Start), span.Text(r.src))
	r.add(id.ID(), sym, Declaration, false)
}

func isQualified(k token.Kind) bool {
	return k == token.NameQualified || k == token.NameFullyQualified || k == token.NameRelative
}

func (r *resolver) typeName(name ast.Name) {
	if name.IsNil() || name.Token() != token.Identifier && !isQualified(name.Token()) {
		return
	}
	text := r.canonical(name.Span().Text(r.src))
	if name.Token() == token.Identifier && (r.isOneOf(text, enclosingClass) || r.isBuiltinType(text)) {
		return
	}
	r.resolveText(name, text, Class)
}

func (r *resolver) reference(name ast.Name, sym Symbol) {
	if name.IsNil() || name.Token() != token.Identifier && !isQualified(name.Token()) {
		return
	}
	text := r.canonical(name.Span().Text(r.src))
	if name.Token() == token.Identifier {
		switch {
		case sym == Class && r.isOneOf(text, enclosingClass):
			return
		case sym == Constant && r.isOneOf(text, builtinConsts):
			return
		}
	}
	r.resolveText(name, text, sym)
}

func (r *resolver) resolveText(name ast.Name, text string, sym Symbol) {
	at := name.Span().Start
	sc := r.scopeAt(at)
	fallback := false
	switch name.Token() {
	case token.NameFullyQualified:
		r.scratch = append(r.scratch[:0], text[1:]...)
	case token.NameRelative:
		r.scratch = r.qualify(r.scratch[:0], sc, text[strings.IndexByte(text, separator)+1:])
	case token.NameQualified:
		first := strings.IndexByte(text, separator)
		if target, ok := r.imported(sc, Class, text[:first], at); ok {
			r.scratch = append(append(r.scratch[:0], target...), text[first:]...)
		} else {
			r.scratch = r.qualify(r.scratch[:0], sc, text)
		}
	default:
		if target, ok := r.imported(sc, sym, text, at); ok {
			r.scratch = append(r.scratch[:0], target...)
		} else {
			r.scratch = r.qualify(r.scratch[:0], sc, text)
			fallback = sym != Class && sc.namespace != ""
		}
	}
	r.add(name.ID(), sym, Reference, fallback)
}

func (r *resolver) qualify(dst []byte, sc *scope, name string) []byte {
	if sc.namespace != "" {
		dst = append(append(dst, sc.namespace...), separator)
	}
	return append(dst, name...)
}

func (r *resolver) aliasKey(alias string, sym Symbol) []byte {
	r.key = append(r.key[:0], alias...)
	if sym == Constant {
		return r.key
	}
	for i, c := range r.key {
		r.key[i] = token.LowerASCII(c)
	}
	return r.key
}

func (r *resolver) isBuiltinType(text string) bool {
	since, ok := builtinTypes[string(r.aliasKey(text, Class))]
	return ok && since <= r.version
}

func (r *resolver) isOneOf(text string, words map[string]struct{}) bool {
	_, ok := words[string(r.aliasKey(text, Class))]
	return ok
}

func (r *resolver) add(id ast.NodeID, sym Symbol, role Role, fallback bool) {
	if len(r.scratch) == 0 {
		return
	}
	at, ok := r.interned[string(r.scratch)]
	if !ok {
		at = uint32(len(r.text))
		r.text = append(r.text, r.scratch...)
		r.interned[string(r.scratch)] = at
	}
	r.entries = append(r.entries, entry{id: id, at: at, length: uint32(len(r.scratch)), symbol: sym, role: role, fallback: fallback})
}

func (r *resolver) canonical(text string) string {
	if !hasTrivia(text) {
		return text
	}
	var b strings.Builder
	for _, t := range lexer.Significant(lexer.LexCode(text, r.version)) {
		b.WriteString(t.Text(text))
	}
	return b.String()
}
