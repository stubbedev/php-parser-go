package project

import (
	"hash/maphash"
	"iter"
	"slices"
	"strings"
	"sync"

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
			classes:   newDeclared(foldName, seed, (*symbols.Table).ClassAt),
			aliases:   newDeclared(foldName, seed, (*symbols.Table).AliasAt),
			functions: newDeclared(foldName, seed, (*symbols.Table).FunctionAt),
			constants: newDeclared(foldNamespace, seed, (*symbols.Table).ConstantAt),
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

func declareAll[S named](d *declared[S], files []indexed, file fileID, all iter.Seq[S]) {
	i := uint32(0)
	for s := range all {
		d.add(files, file, i, s.Name())
		i++
	}
}

func (x *Index) declare(id fileID) {
	t, d := x.files[id].table, &x.decls
	declareAll(&d.classes, x.files, id, t.Classes())
	declareAll(&d.aliases, x.files, id, t.Aliases())
	declareAll(&d.functions, x.files, id, t.Functions())
	declareAll(&d.constants, x.files, id, t.Constants())
}

func (x *Index) declarations() *declarations {
	x.builtins.Do(func() {
		x.files[builtinsFile].table = builtins.Table(x.version)
		x.declare(builtinsFile)
	})
	return &x.decls
}

func removeAll[S named](d *declared[S], file fileID, all iter.Seq[S]) {
	for s := range all {
		d.remove(file, s.Name())
	}
}

func (x *Index) Remove(path string) {
	key := hostfs.Key(path)
	id, ok := x.ids[key]
	if !ok {
		return
	}
	delete(x.ids, key)
	t, d := x.files[id].table, &x.decls
	removeAll(&d.classes, id, t.Classes())
	removeAll(&d.aliases, id, t.Aliases())
	removeAll(&d.functions, id, t.Functions())
	removeAll(&d.constants, id, t.Constants())
	x.files[id] = indexed{}
	x.unused = append(x.unused, id)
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

func choose[S any](decls []Decl[S], autoloaded func() (string, bool), loadOrder map[string]int) (Decl[S], bool) {
	if len(decls) == 0 {
		return Decl[S]{}, false
	}
	if !slices.ContainsFunc(decls, func(d Decl[S]) bool { return d.Path != decls[0].Path }) {
		return decls[0], true
	}
	if i := slices.IndexFunc(decls, func(d Decl[S]) bool { return d.Path == builtins.Path }); i >= 0 {
		return decls[i], true
	}
	if file, ok := autoloaded(); ok {
		if i := slices.IndexFunc(decls, func(d Decl[S]) bool { return d.Path == file }); i >= 0 {
			return decls[i], true
		}
	}
	first, at := -1, 0
	for i, d := range decls {
		if o, ok := loadOrder[hostfs.Key(d.Path)]; ok && (first < 0 || o < at) {
			first, at = i, o
		}
	}
	if first < 0 {
		return Decl[S]{}, false
	}
	return decls[first], true
}

const lookupBuffer = 4

func (x *Index) Classes(name string) []Decl[symbols.ClassSymbol] {
	return x.declarations().classes.appendMatches(nil, x.files, strings.TrimPrefix(name, classSeparator))
}

func (x *Index) Class(name string) (Decl[symbols.ClassSymbol], bool) {
	return x.class(strings.TrimPrefix(name, classSeparator), nil)
}

func (x *Index) class(name string, seen map[string]bool) (Decl[symbols.ClassSymbol], bool) {
	var classes [lookupBuffer]Decl[symbols.ClassSymbol]
	if decls := x.declarations().classes.appendMatches(classes[:0], x.files, name); len(decls) > 0 {
		return choose(decls, func() (string, bool) { return x.AutoloadFile(name) }, x.loadOrder)
	}
	var aliases [lookupBuffer]Decl[symbols.AliasSymbol]
	alias, ok := choose(x.declarations().aliases.appendMatches(aliases[:0], x.files, name), notAutoloaded, x.loadOrder)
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
	return choose(x.declarations().functions.appendMatches(buf[:0], x.files, strings.TrimPrefix(name, classSeparator)), notAutoloaded, x.loadOrder)
}

func (x *Index) Constants(name string) []Decl[symbols.ConstantSymbol] {
	return x.declarations().constants.appendMatches(nil, x.files, strings.TrimPrefix(name, classSeparator))
}

func (x *Index) Constant(name string) (Decl[symbols.ConstantSymbol], bool) {
	var buf [lookupBuffer]Decl[symbols.ConstantSymbol]
	return choose(x.declarations().constants.appendMatches(buf[:0], x.files, strings.TrimPrefix(name, classSeparator)), notAutoloaded, x.loadOrder)
}
