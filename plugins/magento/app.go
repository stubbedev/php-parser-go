package magento

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	appDir         = "app"
	codeDir        = "code"
	etcDir         = "etc"
	generatedDir   = "generated"
	registration   = "registration.php"
	registerMethod = "register"
	moduleType     = "MODULE"
	registerArgs   = 2
)

type attribute struct {
	method, param, typ string
}

type extension struct {
	of         string
	attributes []attribute
}

type preference struct {
	of, typ string
}

type config struct {
	preferences []preference
	extensions  []extension
	referenced  []string
}

type module struct {
	name string
	config
}

type App struct {
	generated   string
	preferences map[string]string
	attributes  map[string][]attribute
	referenced  []string
}

func Discover(fsys fs.FS, autoload *composer.Autoload) (*App, error) {
	root := autoload.Dir()
	paths, err := registrations(fsys, root, autoload)
	if err != nil {
		return nil, err
	}
	modules := make([]module, len(paths))
	errs := make([]error, len(paths))
	var next atomic.Int64
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(paths)) {
		workers.Go(func() {
			for i := next.Add(1) - 1; i < int64(len(paths)); i = next.Add(1) - 1 {
				modules[i], errs[i] = readModule(fsys, paths[i])
			}
		})
	}
	workers.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	global, err := readConfig(fsys, filepath.Join(root, appDir, etcDir))
	if err != nil {
		return nil, err
	}
	modules = slices.DeleteFunc(modules, func(m module) bool { return m.name == token.TextNone })
	slices.SortFunc(modules, func(a, b module) int { return cmp.Compare(a.name, b.name) })
	app := &App{generated: filepath.Join(root, generatedDir, codeDir), preferences: map[string]string{}, attributes: map[string][]attribute{}}
	app.merge(global)
	for _, m := range modules {
		app.merge(m.config)
	}
	return app, nil
}

func (app *App) merge(c config) {
	for _, p := range c.preferences {
		app.preferences[lower(p.of)] = p.typ
	}
	for _, e := range c.extensions {
		key := lower(e.of)
		app.attributes[key] = append(app.attributes[key], e.attributes...)
		app.referenced = append(app.referenced, extensionInterfaceOf(e.of))
	}
	app.referenced = append(app.referenced, c.referenced...)
}

func lower(name string) string { return string(token.AppendLowerASCII(nil, name)) }

func registrations(fsys fs.FS, root string, autoload *composer.Autoload) ([]string, error) {
	var paths []string
	code := filepath.Join(root, appDir, codeDir)
	vendors, err := fs.ReadDir(fsys, hostfs.Name(code))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf(errListing, code, err)
	}
	for _, vendor := range vendors {
		dir := filepath.Join(code, vendor.Name())
		modules, err := fs.ReadDir(fsys, hostfs.Name(dir))
		if err != nil {
			return nil, fmt.Errorf(errListing, dir, err)
		}
		for _, m := range modules {
			paths = append(paths, filepath.Join(dir, m.Name(), registration))
		}
	}
	for _, f := range autoload.Files() {
		if filepath.Base(f) == registration {
			paths = append(paths, f)
		}
	}
	slices.SortFunc(paths, func(a, b string) int { return cmp.Compare(hostfs.Key(a), hostfs.Key(b)) })
	return slices.CompactFunc(paths, hostfs.Same), nil
}

func readModule(fsys fs.FS, path string) (module, error) {
	src, err := hostfs.ReadString(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return module{}, nil
	}
	if err != nil {
		return module{}, fmt.Errorf(errReading, path, err)
	}
	name, err := registered(path, src)
	if err != nil || name == token.TextNone {
		return module{}, err
	}
	c, err := readConfig(fsys, filepath.Join(filepath.Dir(path), etcDir))
	return module{name: name, config: c}, err
}

func registered(path, src string) (string, error) {
	name := token.TextNone
	err := parser.Inspect(src, token.Latest, func(tree *ast.File) {
		table := names.Resolve(tree, src)
		eval := consteval.New(src, table)
		ast.Walk(tree.Program().Node(), func(n ast.Node) bool {
			if call, ok := ast.As[ast.StaticCall](n); ok {
				name = moduleOf(call, src, table, &eval)
			}
			return name == token.TextNone
		})
	})
	if err != nil {
		return token.TextNone, fmt.Errorf(errParsing, path, err)
	}
	return name, nil
}

func moduleOf(call ast.StaticCall, src string, table *names.Table, eval *consteval.Evaluator) string {
	fetch, ok := ast.As[ast.ConstFetch](call.Class())
	if !ok {
		return token.TextNone
	}
	class, ok := table.Lookup(fetch.Name().ID())
	args := call.Args().Args()
	if !ok || class.Name != classComponentRegistrar || !token.EqualFoldASCII(call.Name().Span().Text(src), registerMethod) || args.Len() < registerArgs {
		return token.TextNone
	}
	kind, ok := ast.As[ast.ClassConstFetch](args.At(0).Value())
	if !ok || kind.Name().Span().Text(src) != moduleType {
		return token.TextNone
	}
	v, _ := eval.Eval(args.At(1).Value())
	name, _ := v.Text()
	return strings.Clone(name)
}
