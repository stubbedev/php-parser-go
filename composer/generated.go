package composer

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	psr4File            = "autoload_psr4.php"
	psr0File            = "autoload_namespaces.php"
	classMapFile        = "autoload_classmap.php"
	filesFile           = "autoload_files.php"
	includePathsFile    = "include_paths.php"
	realFile            = "autoload_real.php"
	authoritativeMethod = "setClassMapAuthoritative"
)

type generated struct {
	fsys fs.FS
	dir  string
}

func (a *Autoload) readGenerated(fsys fs.FS, dir string) error {
	g := generated{fsys, dir}
	psr4, err := g.array(psr4File)
	if errors.Is(err, fs.ErrNotExist) {
		return errNotGenerated
	}
	if err != nil {
		return err
	}
	if err := g.prefixes(psr4File, psr4, a.addPSR4); err != nil {
		return err
	}
	psr0, err := g.array(psr0File)
	if err != nil {
		return err
	}
	if err := g.prefixes(psr0File, psr0, a.addPSR0); err != nil {
		return err
	}
	if err := g.classMap(a); err != nil {
		return err
	}
	if err := g.files(a); err != nil {
		return err
	}
	if err := g.includePaths(a); err != nil {
		return err
	}
	a.authoritative, err = g.authoritative()
	return err
}

func (g generated) evaluate(file string, read func(tree *ast.File, src string, table *names.Table) error) error {
	name := filepath.Join(g.dir, file)
	src, err := hostfs.ReadString(g.fsys, name)
	if err != nil {
		return fmt.Errorf(errReading, name, err)
	}
	var readErr error
	if err := parser.Inspect(src, token.Latest, func(tree *ast.File) {
		readErr = read(tree, src, names.Resolve(tree, src))
	}); err != nil {
		return fmt.Errorf(errParsing, name, err)
	}
	return readErr
}

func (g generated) array(file string) (consteval.Value, error) {
	var v consteval.Value
	err := g.evaluate(file, func(tree *ast.File, src string, table *names.Table) error {
		var ok bool
		if v, ok = consteval.Returned(tree, src, table); !ok || v.Kind() != consteval.Array {
			return fmt.Errorf(errNotMap, filepath.Join(g.dir, file), ErrFormat)
		}
		return nil
	})
	return v, err
}

func (g generated) path(v consteval.Value) (string, bool) {
	if p, ok := v.Path(); ok {
		return filepath.Join(g.dir, p), true
	}
	if s, ok := v.Text(); ok && isAbsolute(s) {
		return resolve(g.dir, s), true
	}
	return token.TextNone, false
}

func (g generated) badEntry(file string, key consteval.Value) error {
	k, _ := key.Text()
	return fmt.Errorf(errEntry, filepath.Join(g.dir, file), k, ErrFormat)
}

func (g generated) prefixes(file string, m consteval.Value, add func(prefix string, dirs []string)) error {
	for _, item := range m.Items() {
		prefix, ok := item.Key.Text()
		if !ok || item.Value.Kind() != consteval.Array {
			return g.badEntry(file, item.Key)
		}
		dirs := make([]string, 0, len(item.Value.Items()))
		for _, d := range item.Value.Items() {
			dir, ok := g.path(d.Value)
			if !ok {
				return g.badEntry(file, item.Key)
			}
			dirs = append(dirs, dir)
		}
		add(prefix, dirs)
	}
	return nil
}

func (g generated) classMap(a *Autoload) error {
	m, err := g.array(classMapFile)
	if err != nil {
		return err
	}
	for _, item := range m.Items() {
		class, ok := item.Key.Text()
		file, isPath := g.path(item.Value)
		if !ok || !isPath {
			return g.badEntry(classMapFile, item.Key)
		}
		a.classMap[class] = file
		a.classesByFile[hostfs.Key(file)] = append(a.classesByFile[hostfs.Key(file)], class)
	}
	return nil
}

func (g generated) files(a *Autoload) error {
	m, err := g.array(filesFile)
	if err != nil {
		return err
	}
	for _, item := range m.Items() {
		file, ok := g.path(item.Value)
		if !ok {
			return g.badEntry(filesFile, item.Key)
		}
		a.files = append(a.files, file)
	}
	return nil
}

func (g generated) includePaths(a *Autoload) error {
	m, err := g.array(includePathsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, item := range m.Items() {
		dir, ok := g.path(item.Value)
		if !ok {
			return g.badEntry(includePathsFile, item.Key)
		}
		a.includePaths = append(a.includePaths, dir)
	}
	return nil
}

func (g generated) authoritative() (bool, error) {
	found := false
	err := g.evaluate(realFile, func(tree *ast.File, src string, table *names.Table) error {
		e := consteval.New(src, table)
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			call, ok := ast.As[ast.MethodCall](n)
			if !ok || call.Args().Args().Len() == 0 {
				return true
			}
			name, ok := ast.As[ast.IdentifierExpr](call.Name())
			if !ok || !strings.EqualFold(name.Span().Text(src), authoritativeMethod) {
				return true
			}
			v, _ := e.Eval(call.Args().Args().At(0).Value())
			on, _ := v.Bool()
			found = found || on
			return true
		})
		return nil
	})
	return found, err
}
