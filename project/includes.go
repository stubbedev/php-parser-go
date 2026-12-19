package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

type links struct {
	out map[string][]string
	in  map[string][]string
}

func (x *Index) ConstantValue(name string) (string, bool) {
	return x.constantValue(strings.TrimPrefix(name, classSeparator), map[string]bool{})
}

func (x *Index) constantValue(name string, seen map[string]bool) (string, bool) {
	key := foldNamespace.key(name)
	if seen[key] {
		return token.TextNone, false
	}
	d, ok := x.Constant(name)
	if !ok {
		return token.TextNone, false
	}
	parts := d.Symbol.Parts()
	if parts == nil {
		return token.TextNone, false
	}
	seen[key] = true
	defer delete(seen, key)
	return x.value(d.Path, parts, seen)
}

func (x *Index) value(file string, parts []consteval.Part, seen map[string]bool) (string, bool) {
	var b strings.Builder
	for _, p := range parts {
		switch p.Kind {
		case consteval.PartText:
			b.WriteString(p.Text)
		case consteval.PartFile:
			b.WriteString(file)
		case consteval.PartDir:
			b.WriteString(dirJoin(filepath.Dir(file), p.Text))
		case consteval.PartConstant, consteval.PartConstantOrGlobal:
			v, ok := x.constantValue(p.Text, seen)
			if !ok && p.Kind == consteval.PartConstantOrGlobal {
				v, ok = x.constantValue(lexer.LastSegment(p.Text), seen)
			}
			if !ok {
				return token.TextNone, false
			}
			b.WriteString(v)
		}
	}
	return b.String(), true
}

func dirJoin(dir, rel string) string {
	joined := filepath.Join(dir, rel)
	if strings.HasSuffix(rel, pathSeparator) && !os.IsPathSeparator(joined[len(joined)-1]) {
		joined += string(filepath.Separator)
	}
	return joined
}

func (x *Index) candidates(file string, inc symbols.IncludeSymbol, workingDirs []string) []string {
	parts := inc.Parts()
	if parts == nil {
		return nil
	}
	s, ok := x.value(file, parts, map[string]bool{})
	if !ok || s == token.TextNone {
		return nil
	}
	join := func(dirs []string) []string {
		out := make([]string, len(dirs))
		for i, d := range dirs {
			out[i] = filepath.Join(d, s)
		}
		return out
	}
	switch symbols.PathBaseOf(s) {
	case symbols.Absolute:
		return []string{hostfs.OnVolumeOf(s, file)}
	case symbols.FromWorkingDir:
		return join(workingDirs)
	}
	return join(slices.Concat(x.includePaths, workingDirs, []string{filepath.Dir(file)}))
}

func (x *Index) resolve(file string, inc symbols.IncludeSymbol, workingDirs []string) (string, bool) {
	for _, c := range x.candidates(file, inc, workingDirs) {
		if f, ok := x.indexed(c); ok {
			return f.path, true
		}
	}
	return token.TextNone, false
}

func (x *Index) links() links {
	x.graphLock.Lock()
	defer x.graphLock.Unlock()
	if x.graph != nil {
		return *x.graph
	}
	first := x.link(func(string) []string { return nil })
	dirs := map[string][]string{}
	g := x.link(func(file string) []string {
		if d, ok := dirs[file]; ok {
			return d
		}
		d := entryDirs(first.in, file)
		for _, root := range x.projectDirs {
			if !slices.Contains(d, root) {
				d = append(d, root)
			}
		}
		dirs[file] = d
		return d
	})
	x.graph = &g
	return g
}

func (x *Index) link(workingDirs func(file string) []string) links {
	g := links{out: map[string][]string{}, in: map[string][]string{}}
	for _, id := range x.ids {
		f := x.files[id]
		file := f.path
		for inc := range f.table.Includes() {
			to, ok := x.resolve(file, inc, workingDirs(file))
			if !ok || slices.Contains(g.out[file], to) {
				continue
			}
			g.out[file] = append(g.out[file], to)
			g.in[to] = append(g.in[to], file)
		}
	}
	for _, from := range g.in {
		slices.Sort(from)
	}
	return g
}

func entryDirs(in map[string][]string, file string) []string {
	seen := map[string]bool{file: true}
	queue := []string{file}
	var dirs []string
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		if len(in[f]) == 0 {
			dirs = append(dirs, filepath.Dir(f))
			continue
		}
		for _, from := range in[f] {
			if !seen[from] {
				seen[from] = true
				queue = append(queue, from)
			}
		}
	}
	if len(dirs) == 0 {
		dirs = append(dirs, filepath.Dir(file))
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

func (x *Index) Includes(file string) []string {
	f, ok := x.indexed(file)
	if !ok {
		return nil
	}
	return slices.Clone(x.links().out[f.path])
}

func (x *Index) IncludedBy(file string) []string {
	f, ok := x.indexed(file)
	if !ok {
		return nil
	}
	return slices.Clone(x.links().in[f.path])
}
