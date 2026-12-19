package composer

import (
	"iter"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	phpExtension   = token.TextSourceExtension
	pathSeparator  = token.TextPathSeparator
	classSeparator = string(rune(token.CharBackslash))
	pearSeparator  = string(rune(token.CharUnderscore))
)

func (a *Autoload) Candidates(class string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if file, ok := a.classMap[class]; ok {
			yield(file)
			return
		}
		if a.authoritative {
			return
		}
		logical := strings.ReplaceAll(class, classSeparator, pathSeparator) + phpExtension
		for sub := class; ; {
			last := strings.LastIndex(sub, classSeparator)
			if last < 0 {
				break
			}
			sub = sub[:last]
			if i, ok := a.psr4At[sub+classSeparator]; ok && !yieldAll(yield, a.psr4[i].dirs, logical[last+1:]) {
				return
			}
		}
		if !yieldAll(yield, a.psr4Fallback, logical) {
			return
		}
		logical = psr0Path(class)
		for _, r := range a.psr0 {
			if strings.HasPrefix(class, r.prefix) && !yieldAll(yield, r.dirs, logical) {
				return
			}
		}
		yieldAll(yield, a.psr0Fallback, logical)
	}
}

func yieldAll(yield func(string) bool, dirs []string, file string) bool {
	for _, dir := range dirs {
		if !yield(filepath.Join(dir, file)) {
			return false
		}
	}
	return true
}

func psr0Path(class string) string {
	last := strings.LastIndex(class, classSeparator) + 1
	return strings.ReplaceAll(class[:last], classSeparator, pathSeparator) +
		strings.ReplaceAll(class[last:], pearSeparator, pathSeparator) + phpExtension
}

func (a *Autoload) ClassesAt(file string) []string {
	classes := slices.Clone(a.classesByFile[hostfs.Key(file)])
	slices.Sort(classes)
	stem, ok := cutExtension(file)
	if !ok {
		return classes
	}
	add := func(class string) {
		if !slices.Contains(classes, class) {
			classes = append(classes, class)
		}
	}
	for _, r := range a.psr4 {
		for _, dir := range r.dirs {
			if class, ok := psr4Class(r.prefix, dir, stem); ok {
				add(class)
			}
		}
	}
	for _, dir := range a.psr4Fallback {
		if class, ok := psr4Class(token.TextNone, dir, stem); ok {
			add(class)
		}
	}
	for _, r := range a.psr0 {
		for _, dir := range r.dirs {
			for class := range psr0Classes(dir, stem) {
				if strings.HasPrefix(class, r.prefix) {
					add(class)
				}
			}
		}
	}
	for _, dir := range a.psr0Fallback {
		for class := range psr0Classes(dir, stem) {
			add(class)
		}
	}
	return classes
}

func cutExtension(file string) (string, bool) {
	if !hostfs.HasSuffix(file, phpExtension) {
		return token.TextNone, false
	}
	return file[:len(file)-len(phpExtension)], true
}

func segmentsWithin(dir, file string) ([]string, bool) {
	rel, ok := hostfs.Within(dir, file)
	if !ok {
		return nil, false
	}
	return strings.Split(filepath.ToSlash(rel), pathSeparator), true
}

func psr4Class(prefix, dir, stem string) (string, bool) {
	segments, ok := segmentsWithin(dir, stem)
	if !ok {
		return token.TextNone, false
	}
	if !slices.ContainsFunc(segments, func(s string) bool { return !lexer.IsLabel(s) }) {
		return prefix + strings.Join(segments, classSeparator), true
	}
	return token.TextNone, false
}

func psr0Classes(dir, stem string) iter.Seq[string] {
	return func(yield func(string) bool) {
		segments, ok := segmentsWithin(dir, stem)
		if !ok {
			return
		}
		if slices.ContainsFunc(segments, func(s string) bool { return !lexer.IsLabel(s) }) {
			return
		}
		for split := range slices.Backward(segments) {
			if slices.ContainsFunc(segments[split:], func(s string) bool { return strings.Contains(s, pearSeparator) }) {
				return
			}
			class := strings.Join(segments[split:], pearSeparator)
			if split > 0 {
				class = strings.Join(segments[:split], classSeparator) + classSeparator + class
			}
			if !yield(class) {
				return
			}
		}
	}
}

func (a *Autoload) Files() []string { return slices.Clone(a.files) }

func (a *Autoload) Roots() []string {
	all := slices.Concat(a.psr4Fallback, a.psr0Fallback, a.classPaths, a.files)
	for _, r := range a.psr4 {
		all = append(all, r.dirs...)
	}
	for _, r := range a.psr0 {
		all = append(all, r.dirs...)
	}
	for _, file := range a.classMap {
		all = append(all, file)
	}
	slices.Sort(all)
	all = slices.Compact(all)
	kept := make(map[string]bool, len(all))
	roots := all[:0]
	for _, p := range all {
		if !coveredBy(kept, p) {
			kept[hostfs.Key(p)] = true
			roots = append(roots, p)
		}
	}
	return roots
}

func coveredBy(kept map[string]bool, p string) bool {
	for dir := filepath.Dir(p); ; dir = filepath.Dir(dir) {
		if kept[hostfs.Key(dir)] {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}
