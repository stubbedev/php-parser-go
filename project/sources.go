package project

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	phpExtension   = token.TextSourceExtension
	pathSeparator  = token.TextPathSeparator
	classSeparator = string(rune(token.CharBackslash))
)

type Workspace struct {
	FS       fs.FS
	Dir      string
	Autoload *composer.Autoload
	Excludes []string
}

func (w Workspace) Sources() ([]string, error) {
	if !filepath.IsAbs(w.Dir) {
		return nil, fmt.Errorf(errNotAbsolute, w.Dir)
	}
	w.Dir = filepath.Clean(w.Dir)
	skip := make(map[string]bool, len(w.Excludes)+1)
	for _, e := range w.Excludes {
		if !filepath.IsAbs(e) {
			e = filepath.Join(w.Dir, e)
		}
		skip[hostfs.Key(filepath.Clean(e))] = true
	}
	var files []string
	walk := func(root string) error {
		err := hostfs.Walk(w.FS, root, func(p string, dir bool) bool {
			if skip[hostfs.Key(p)] {
				return false
			}
			if !dir && hostfs.HasSuffix(p, phpExtension) {
				files = append(files, strings.Clone(p))
			}
			return true
		})
		if err != nil {
			return fmt.Errorf(errWalking, root, err)
		}
		return nil
	}
	if w.Autoload != nil {
		skip[hostfs.Key(w.Autoload.VendorDir())] = true
	}
	if err := walk(w.Dir); err != nil {
		return nil, err
	}
	if w.Autoload != nil {
		vendor := w.Autoload.VendorDir()
		delete(skip, hostfs.Key(vendor))
		for _, root := range w.Autoload.Roots() {
			if within(w.Dir, root) && !within(vendor, root) {
				continue
			}
			if err := walk(root); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

func within(dir, p string) bool {
	_, ok := hostfs.Within(dir, p)
	return ok
}

func (x *Index) Parse(fsys fs.FS, files []string) error {
	tables := make([]*symbols.Table, len(files))
	errs := make([]error, len(files))
	var next atomic.Int64
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(files)) {
		workers.Go(func() {
			r := hostfs.NewReader(fsys)
			for i := next.Add(1) - 1; i < int64(len(files)); i = next.Add(1) - 1 {
				tables[i], errs[i] = build(r, files[i], x.version)
			}
		})
	}
	workers.Wait()
	for i, t := range tables {
		if t != nil {
			x.Set(files[i], t)
		}
	}
	return errors.Join(errs...)
}

func build(r *hostfs.Reader, name string, version token.Version) (*symbols.Table, error) {
	data, err := r.Read(name)
	if err != nil {
		return nil, fmt.Errorf(errReading, name, err)
	}
	table, err := symbols.Parse(unsafe.String(unsafe.SliceData(data), len(data)), version) //nolint:gosec // symbols.Parse keeps no part of the source, and the buffer is not reused before it returns
	if err != nil {
		return nil, fmt.Errorf(errParsing, name, err)
	}
	return table, nil
}
