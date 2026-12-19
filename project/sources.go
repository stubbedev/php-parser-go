package project

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	phpExtension   = token.TextSourceExtension
	workspaceRoot  = token.TextCurrentDir
	pathSeparator  = token.TextPathSeparator
	classSeparator = string(rune(token.CharBackslash))
)

func Sources(fsys fs.FS, autoload *composer.Autoload, excludes []string) ([]string, error) {
	skip := make(map[string]bool, len(excludes)+1)
	for _, e := range excludes {
		skip[path.Clean(e)] = true
	}
	var files []string
	walk := func(root string) error {
		return fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return fmt.Errorf(errWalking, p, err)
			case skip[p] && d.IsDir():
				return fs.SkipDir
			case !skip[p] && !d.IsDir() && strings.HasSuffix(p, phpExtension):
				files = append(files, p)
			}
			return nil
		})
	}
	if autoload != nil {
		skip[autoload.VendorDir()] = true
	}
	if err := walk(workspaceRoot); err != nil {
		return nil, err
	}
	if autoload != nil {
		vendor := autoload.VendorDir()
		delete(skip, vendor)
		for _, root := range autoload.Roots() {
			if !strings.HasPrefix(root, vendor+pathSeparator) {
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

func (x *Index) Parse(fsys fs.FS, files []string, version token.Version) error {
	type result struct {
		path  string
		table *symbols.Table
		err   error
	}
	paths := make(chan string)
	results := make(chan result)
	var workers sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		workers.Go(func() {
			for p := range paths {
				t, err := build(fsys, p, version)
				results <- result{p, t, err}
			}
		})
	}
	go func() {
		for _, f := range files {
			paths <- f
		}
		close(paths)
		workers.Wait()
		close(results)
	}()
	var errs []error
	for r := range results {
		if r.err != nil {
			errs = append(errs, r.err)
			continue
		}
		x.Set(r.path, r.table)
	}
	return errors.Join(errs...)
}

func build(fsys fs.FS, name string, version token.Version) (*symbols.Table, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf(errReading, name, err)
	}
	src := string(data)
	tree, err := parser.Parse(src, version)
	if err != nil {
		return nil, fmt.Errorf(errParsing, name, err)
	}
	table := symbols.Build(tree, src, names.Resolve(tree, src))
	if err := tree.Close(); err != nil {
		return nil, fmt.Errorf(errParsing, name, err)
	}
	return table, nil
}
