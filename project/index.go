package project

import (
	"hash/maphash"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

type Index struct {
	version      token.Version
	autoload     *composer.Autoload
	loadOrder    map[string]int
	loadFirst    []string
	ids          map[string]fileID
	files        []indexed
	unused       []fileID
	decls        declarations
	builtins     sync.Once
	includePaths []string
	projectDirs  []string
	graph        *links
	graphLock    sync.Mutex
}

const builtinsFile fileID = 0

type declarations struct {
	classes   declared[symbols.ClassSymbol]
	aliases   declared[symbols.AliasSymbol]
	functions declared[symbols.FunctionSymbol]
	constants declared[symbols.ConstantSymbol]
}

func New(autoload *composer.Autoload, version token.Version) *Index {
	seed := maphash.MakeSeed()
	x := &Index{
		version:   version,
		autoload:  autoload,
		loadOrder: map[string]int{},
		ids:       map[string]fileID{},
		files:     []indexed{builtinsFile: {path: builtins.Path}},
		decls: declarations{
			classes:   newDeclared(foldName, seed, (*symbols.Table).NumClasses, (*symbols.Table).ClassAt),
			aliases:   newDeclared(foldName, seed, (*symbols.Table).NumAliases, (*symbols.Table).AliasAt),
			functions: newDeclared(foldName, seed, (*symbols.Table).NumFunctions, (*symbols.Table).FunctionAt),
			constants: newDeclared(foldNamespace, seed, (*symbols.Table).NumConstants, (*symbols.Table).ConstantAt),
		},
	}
	if autoload != nil {
		x.includePaths = autoload.IncludePaths()
		x.projectDirs = []string{autoload.Dir()}
		for i, path := range autoload.Files() {
			if _, ok := x.loadOrder[hostfs.Key(path)]; !ok {
				x.loadOrder[hostfs.Key(path)] = i
			}
		}
	}
	return x
}

type indexed struct {
	path  string
	table *symbols.Table
}

func (x *Index) Set(path string, t *symbols.Table) {
	x.Remove(path)
	id := fileID(len(x.files))
	if n := len(x.unused); n > 0 {
		id, x.unused = x.unused[n-1], x.unused[:n-1]
		x.files[id] = indexed{path, t}
	} else {
		x.files = append(x.files, indexed{path, t})
	}
	x.ids[hostfs.Key(path)] = id
	x.declare(id)
	x.graph = nil
}

func (x *Index) indexed(path string) (indexed, bool) {
	id, ok := x.ids[hostfs.Key(path)]
	if !ok {
		return indexed{}, false
	}
	return x.files[id], true
}

func (x *Index) declare(id fileID) {
	d := &x.decls
	d.classes.addAll(x.files, id)
	d.aliases.addAll(x.files, id)
	d.functions.addAll(x.files, id)
	d.constants.addAll(x.files, id)
}

func (x *Index) declarations() *declarations {
	x.builtins.Do(func() {
		x.files[builtinsFile].table = builtins.Table(x.version)
		x.declare(builtinsFile)
	})
	return &x.decls
}

func (x *Index) Remove(path string) {
	key := hostfs.Key(path)
	id, ok := x.ids[key]
	if !ok {
		return
	}
	delete(x.ids, key)
	d := &x.decls
	d.classes.removeAll(x.files, id)
	d.aliases.removeAll(x.files, id)
	d.functions.removeAll(x.files, id)
	d.constants.removeAll(x.files, id)
	x.files[id] = indexed{}
	x.unused = append(x.unused, id)
	x.graph = nil
}

func (x *Index) SetLoadOrder(files []string) {
	x.loadFirst = slices.Clone(files)
	x.graph = nil
}

func (x *Index) Table(path string) (*symbols.Table, bool) {
	f, ok := x.indexed(path)
	return f.table, ok
}

func (x *Index) Len() int { return len(x.ids) }

func (x *Index) AutoloadFile(class string) (string, bool) {
	if x.autoload == nil {
		return token.TextNone, false
	}
	for candidate := range x.autoload.Candidates(strings.TrimPrefix(class, classSeparator)) {
		if f, ok := x.indexed(candidate); ok {
			return f.path, true
		}
	}
	return token.TextNone, false
}

func notAutoloaded() (string, bool) { return token.TextNone, false }

func alwaysRuns[S any](S) bool { return true }

func runsUnlessDefined(c symbols.ConstantSymbol) bool { return c.Flags()&symbols.Guarded == 0 }

type located interface{ Span() ast.Span }

type policy[S located] struct {
	autoloaded    func() (string, bool)
	unconditional func(S) bool
}

var (
	aliasPolicy    = policy[symbols.AliasSymbol]{notAutoloaded, alwaysRuns[symbols.AliasSymbol]}
	functionPolicy = policy[symbols.FunctionSymbol]{notAutoloaded, alwaysRuns[symbols.FunctionSymbol]}
	constantPolicy = policy[symbols.ConstantSymbol]{notAutoloaded, runsUnlessDefined}
)

type precedence struct {
	loadOrder map[string]int
	execution execution
}

func (x *Index) precedence() precedence { return precedence{x.loadOrder, x} }

func earliest[S any](decls []Decl[S], rank func(Decl[S]) (uint32, bool)) (Decl[S], bool) {
	first, at := -1, uint32(0)
	for i, d := range decls {
		if r, ok := rank(d); ok && (first < 0 || r < at) {
			first, at = i, r
		}
	}
	if first < 0 {
		return Decl[S]{}, false
	}
	return decls[first], true
}

func only[S any](decls []Decl[S], keep func(S) bool) (Decl[S], bool) {
	found := -1
	for i, d := range decls {
		if !keep(d.Symbol) {
			continue
		}
		if found >= 0 {
			return Decl[S]{}, false
		}
		found = i
	}
	if found < 0 {
		return Decl[S]{}, false
	}
	return decls[found], true
}

func choose[S located](decls []Decl[S], p policy[S], order precedence) (Decl[S], bool) {
	if len(decls) == 0 {
		return Decl[S]{}, false
	}
	if !slices.ContainsFunc(decls, func(d Decl[S]) bool { return d.Path != decls[0].Path }) {
		return decls[0], true
	}
	if i := slices.IndexFunc(decls, func(d Decl[S]) bool { return d.Path == builtins.Path }); i >= 0 {
		return decls[i], true
	}
	if file, ok := p.autoloaded(); ok {
		if i := slices.IndexFunc(decls, func(d Decl[S]) bool { return d.Path == file }); i >= 0 {
			return decls[i], true
		}
	}
	if d, ok := earliest(decls, func(d Decl[S]) (uint32, bool) {
		o, ok := order.loadOrder[hostfs.Key(d.Path)]
		return uint32(o), ok
	}); ok {
		return d, true
	}
	if executed := order.execution.executionOrder(); executed != nil {
		if d, ok := earliest(decls, func(d Decl[S]) (uint32, bool) { return executed.rank(d.Path, d.Symbol.Span().Start) }); ok {
			return d, true
		}
	}
	return only(decls, p.unconditional)
}

const lookupBuffer = 8

func (x *Index) Classes(name string) []Decl[symbols.ClassSymbol] {
	return x.declarations().classes.appendMatches(nil, x.files, strings.TrimPrefix(name, classSeparator))
}

func (x *Index) Class(name string) (Decl[symbols.ClassSymbol], bool) {
	return x.class(strings.TrimPrefix(name, classSeparator), nil)
}

func (x *Index) class(name string, seen map[string]bool) (Decl[symbols.ClassSymbol], bool) {
	var classes [lookupBuffer]Decl[symbols.ClassSymbol]
	if decls := x.declarations().classes.appendMatches(classes[:0], x.files, name); len(decls) > 0 {
		autoloaded := func() (string, bool) { return x.AutoloadFile(name) }
		return choose(decls, policy[symbols.ClassSymbol]{autoloaded, alwaysRuns[symbols.ClassSymbol]}, x.precedence())
	}
	return x.aliased(name, seen)
}

func (x *Index) aliased(name string, seen map[string]bool) (Decl[symbols.ClassSymbol], bool) {
	var aliases [lookupBuffer]Decl[symbols.AliasSymbol]
	alias, ok := choose(x.declarations().aliases.appendMatches(aliases[:0], x.files, name), aliasPolicy, x.precedence())
	if !ok {
		return Decl[symbols.ClassSymbol]{}, false
	}
	key := foldName.key(name)
	if seen[key] {
		return Decl[symbols.ClassSymbol]{}, false
	}
	if seen == nil {
		seen = map[string]bool{}
	}
	seen[key] = true
	return x.class(alias.Symbol.Original(), seen)
}

func (x *Index) Aliases(name string) []Decl[symbols.AliasSymbol] {
	return x.declarations().aliases.appendMatches(nil, x.files, strings.TrimPrefix(name, classSeparator))
}

func (x *Index) Functions(name string) []Decl[symbols.FunctionSymbol] {
	return x.declarations().functions.appendMatches(nil, x.files, strings.TrimPrefix(name, classSeparator))
}

func (x *Index) Function(name string) (Decl[symbols.FunctionSymbol], bool) {
	var buf [lookupBuffer]Decl[symbols.FunctionSymbol]
	return choose(x.declarations().functions.appendMatches(buf[:0], x.files, strings.TrimPrefix(name, classSeparator)), functionPolicy, x.precedence())
}

func (x *Index) Constants(name string) []Decl[symbols.ConstantSymbol] {
	return x.appendConstants(nil, strings.TrimPrefix(name, classSeparator))
}

func (x *Index) Constant(name string) (Decl[symbols.ConstantSymbol], bool) {
	var buf [lookupBuffer]Decl[symbols.ConstantSymbol]
	return choose(x.appendConstants(buf[:0], strings.TrimPrefix(name, classSeparator)), constantPolicy, x.precedence())
}

func (x *Index) appendConstants(dst []Decl[symbols.ConstantSymbol], name string) []Decl[symbols.ConstantSymbol] {
	return x.declarations().constants.appendMatches(dst, x.files, name)
}
