package project

import (
	"cmp"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

type Decl[S any] struct {
	Path   string
	Symbol S
}

type declared[S any] map[string][]Decl[S]

func (d declared[S]) add(key string, decl Decl[S]) { d[key] = append(d[key], decl) }

func (d declared[S]) remove(key, path string) {
	list := slices.DeleteFunc(d[key], func(x Decl[S]) bool { return hostfs.Same(x.Path, path) })
	if len(list) == 0 {
		delete(d, key)
		return
	}
	d[key] = list
}

func (d declared[S]) all(key string) []Decl[S] {
	return slices.SortedStableFunc(slices.Values(d[key]), func(a, b Decl[S]) int { return cmp.Compare(a.Path, b.Path) })
}

type Index struct {
	version      token.Version
	autoload     *composer.Autoload
	loadOrder    map[string]int
	files        map[string]indexed
	classes      declared[symbols.ClassSymbol]
	aliases      declared[symbols.AliasSymbol]
	functions    declared[symbols.FunctionSymbol]
	constants    declared[symbols.ConstantSymbol]
	includePaths []string
	projectDirs  []string
	graph        *links
	graphLock    sync.Mutex
}

func New(autoload *composer.Autoload, version token.Version) *Index {
	x := &Index{
		version:   version,
		autoload:  autoload,
		loadOrder: map[string]int{},
		files:     map[string]indexed{},
		classes:   declared[symbols.ClassSymbol]{},
		aliases:   declared[symbols.AliasSymbol]{},
		functions: declared[symbols.FunctionSymbol]{},
		constants: declared[symbols.ConstantSymbol]{},
	}
	x.declare(builtins.Path, builtins.Table(version))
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

func foldKey(name string) string { return folded(name, len(name)) }

func constantKey(name string) string { return folded(name, len(name)-len(lexer.LastSegment(name))) }

func folded(name string, upTo int) string {
	var b strings.Builder
	b.Grow(len(name))
	for i := range upTo {
		b.WriteByte(token.LowerASCII(name[i]))
	}
	b.WriteString(name[upTo:])
	return b.String()
}

type indexed struct {
	path  string
	table *symbols.Table
}

func (x *Index) Set(path string, t *symbols.Table) {
	x.Remove(path)
	x.files[hostfs.Key(path)] = indexed{path, t}
	x.declare(path, t)
	x.graph = nil
}

func (x *Index) indexed(path string) (indexed, bool) {
	f, ok := x.files[hostfs.Key(path)]
	return f, ok
}

func (x *Index) declare(path string, t *symbols.Table) {
	for c := range t.Classes() {
		x.classes.add(foldKey(c.Name()), Decl[symbols.ClassSymbol]{path, c})
	}
	for a := range t.Aliases() {
		x.aliases.add(foldKey(a.Name()), Decl[symbols.AliasSymbol]{path, a})
	}
	for f := range t.Functions() {
		x.functions.add(foldKey(f.Name()), Decl[symbols.FunctionSymbol]{path, f})
	}
	for c := range t.Constants() {
		x.constants.add(constantKey(c.Name()), Decl[symbols.ConstantSymbol]{path, c})
	}
}

func (x *Index) Remove(path string) {
	f, ok := x.indexed(path)
	if !ok {
		return
	}
	delete(x.files, hostfs.Key(path))
	t := f.table
	for c := range t.Classes() {
		x.classes.remove(foldKey(c.Name()), path)
	}
	for a := range t.Aliases() {
		x.aliases.remove(foldKey(a.Name()), path)
	}
	for f := range t.Functions() {
		x.functions.remove(foldKey(f.Name()), path)
	}
	for c := range t.Constants() {
		x.constants.remove(constantKey(c.Name()), path)
	}
	x.graph = nil
}

func (x *Index) Table(path string) (*symbols.Table, bool) {
	f, ok := x.indexed(path)
	return f.table, ok
}

func (x *Index) Len() int { return len(x.files) }

func (x *Index) AutoloadFile(class string) (string, bool) {
	if x.autoload == nil {
		return "", false
	}
	for candidate := range x.autoload.Candidates(strings.TrimPrefix(class, classSeparator)) {
		if f, ok := x.indexed(candidate); ok {
			return f.path, true
		}
	}
	return "", false
}

func choose[S any](decls []Decl[S], autoloaded string, loadOrder map[string]int) (Decl[S], bool) {
	if len(decls) == 0 {
		return Decl[S]{}, false
	}
	for _, preferred := range [...]string{builtins.Path, autoloaded} {
		for _, d := range decls {
			if d.Path == preferred {
				return d, true
			}
		}
	}
	first, at := -1, 0
	for i, d := range decls {
		if o, ok := loadOrder[hostfs.Key(d.Path)]; ok && (first < 0 || o < at) {
			first, at = i, o
		}
	}
	if first >= 0 {
		return decls[first], true
	}
	if slices.ContainsFunc(decls, func(d Decl[S]) bool { return d.Path != decls[0].Path }) {
		return Decl[S]{}, false
	}
	return decls[0], true
}

func (x *Index) Classes(name string) []Decl[symbols.ClassSymbol] {
	return x.classes.all(foldKey(strings.TrimPrefix(name, classSeparator)))
}

func (x *Index) Class(name string) (Decl[symbols.ClassSymbol], bool) {
	return x.class(strings.TrimPrefix(name, classSeparator), map[string]bool{})
}

func (x *Index) class(name string, seen map[string]bool) (Decl[symbols.ClassSymbol], bool) {
	key := foldKey(name)
	if decls := x.classes.all(key); len(decls) > 0 {
		file, _ := x.AutoloadFile(name)
		return choose(decls, file, x.loadOrder)
	}
	alias, ok := choose(x.aliases.all(key), "", x.loadOrder)
	if !ok || seen[key] {
		return Decl[symbols.ClassSymbol]{}, false
	}
	seen[key] = true
	return x.class(alias.Symbol.Original(), seen)
}

func (x *Index) Aliases(name string) []Decl[symbols.AliasSymbol] {
	return x.aliases.all(foldKey(strings.TrimPrefix(name, classSeparator)))
}

func (x *Index) Functions(name string) []Decl[symbols.FunctionSymbol] {
	return x.functions.all(foldKey(strings.TrimPrefix(name, classSeparator)))
}

func (x *Index) Function(name string) (Decl[symbols.FunctionSymbol], bool) {
	return choose(x.Functions(name), "", x.loadOrder)
}

func (x *Index) Constants(name string) []Decl[symbols.ConstantSymbol] {
	return x.constants.all(constantKey(strings.TrimPrefix(name, classSeparator)))
}

func (x *Index) Constant(name string) (Decl[symbols.ConstantSymbol], bool) {
	return choose(x.Constants(name), "", x.loadOrder)
}
