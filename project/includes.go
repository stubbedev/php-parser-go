package project

import (
	"io/fs"
	"iter"
	"path"
	"slices"

	"github.com/stubbedev/php-parser-go/symbols"
)

func target(file string, inc symbols.IncludeSymbol) (string, bool) {
	switch inc.Base() {
	case symbols.FromFile, symbols.FromIncludePath:
		t := path.Join(path.Dir(file), inc.Path())
		return t, fs.ValidPath(t)
	}
	return "", false
}

func targets(file string, t *symbols.Table) iter.Seq[string] {
	return func(yield func(string) bool) {
		var seen []string
		for inc := range t.Includes() {
			to, ok := target(file, inc)
			if !ok || slices.Contains(seen, to) {
				continue
			}
			seen = append(seen, to)
			if !yield(to) {
				return
			}
		}
	}
}

func (x *Index) Includes(file string) []string {
	t, ok := x.tables[file]
	if !ok {
		return nil
	}
	var found []string
	for to := range targets(file, t) {
		if _, ok := x.tables[to]; ok {
			found = append(found, to)
		}
	}
	return found
}

func (x *Index) IncludedBy(file string) []string {
	return slices.Sorted(slices.Values(x.includedBy[file]))
}
