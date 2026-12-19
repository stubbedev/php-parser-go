package laminas

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	configDir         = "config"
	applicationConfig = "application.config.php"
	aggregatorConfig  = "config.php"
	autoloadDir       = "autoload"
	modulesKey        = "modules"
	moduleClass       = "Module"
	getConfig         = "getConfig"
	globalSuffix      = "global" + token.TextSourceExtension
	localSuffix       = "local" + token.TextSourceExtension
)

type loadOrder uint8

const (
	loadGlobal loadOrder = iota
	loadLocal
	notLoaded
)

func orderOf(name string) loadOrder {
	switch {
	case strings.HasSuffix(name, globalSuffix):
		return loadGlobal
	case strings.HasSuffix(name, localSuffix):
		return loadLocal
	}
	return notLoaded
}

func byLoadOrder(a, b string) int {
	return cmp.Or(cmp.Compare(orderOf(a), orderOf(b)), strings.Compare(a, b))
}

type registry [numEntryKinds]map[string]string

func (g *registry) set(kind entryKind, name, value string) {
	if g[kind] == nil {
		g[kind] = map[string]string{}
	}
	g[kind][name] = value
}

type App struct {
	registries [numSections]registry
}

func Discover(fsys fs.FS, autoload *composer.Autoload) (*App, error) {
	app := &App{}
	r := &reader{fsys: fsys, autoload: autoload, app: app, files: map[string]*discovery.File{}}
	for s, spec := range sections {
		r.properties(spec.manager, section(s), token.TextNone)
	}
	for _, d := range mvcDefaults {
		r.properties(d.class, d.section, d.property)
	}
	root := filepath.Join(autoload.Dir(), configDir)
	r.returned(filepath.Join(root, applicationConfig), r.modules)
	r.providers(filepath.Join(root, aggregatorConfig))
	if err := r.autoloaded(filepath.Join(root, autoloadDir)); err != nil {
		return nil, err
	}
	if err := r.close(); err != nil {
		return nil, err
	}
	return app, nil
}

func (r *reader) modules(sc *scope, a ast.Array) {
	modules, ok := sc.f.Item(a, modulesKey)
	if !ok {
		return
	}
	r.arrays(sc, modules, func(sc *scope, list ast.Array) {
		for _, item := range list.Items().All() {
			if name, ok := sc.f.Text(item.Value()); ok {
				r.module(name + namespaceSeparator + moduleClass)
			}
		}
	})
}

func (r *reader) module(class string) {
	r.method(class, getConfig, r.config)
	for s, spec := range sections {
		r.method(class, spec.method, func(sc *scope, a ast.Array) { r.serviceConfig(section(s), sc, a) })
	}
}

func (r *reader) providers(path string) {
	f, ok := r.open(path)
	if !ok {
		return
	}
	var classes []string
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if fetch, ok := ast.As[ast.ClassConstFetch](n); ok {
			if class, ok := f.Text(fetch.Expr()); ok {
				classes = append(classes, class)
			}
		}
		return true
	})
	for _, class := range classes {
		r.method(class, token.TextInvoke, r.config)
	}
}

func (r *reader) autoloaded(dir string) error {
	entries, err := fs.ReadDir(r.fsys, hostfs.Name(dir))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf(errReading, dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && orderOf(e.Name()) != notLoaded {
			names = append(names, e.Name())
		}
	}
	slices.SortFunc(names, byLoadOrder)
	for _, name := range names {
		r.returned(filepath.Join(dir, name), r.config)
	}
	return nil
}
