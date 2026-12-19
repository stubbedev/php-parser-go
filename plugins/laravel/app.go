package laravel

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	authConfig      = "auth.php"
	defaultsKey     = "defaults"
	guardKey        = "guard"
	guardsKey       = "guards"
	providersKey    = "providers"
	providerKey     = "provider"
	driverKey       = "driver"
	modelKey        = "model"
	sessionDriver   = "session"
	coreAliases     = "registerCoreContainerAliases"
	facadeAccessor  = "getFacadeAccessor"
	macroNeedle     = macroMethod + string(rune(token.CharLeftParen))
	castsNeedle     = castsName
	relationNeedle  = variablePrefix + token.TextThis + token.TextObjectOperator
	hasRelation     = "has"
	belongsRelation = "belongsTo"
	morphRelation   = "morph"
)

type guard struct {
	model    string
	stateful bool
}

type macro struct {
	class     string
	name      string
	signature types.Type
}

type member struct {
	class, name string
}

type App struct {
	guards       map[string]guard
	defaultGuard string
	bindings     map[string][]string
	macros       []macro
	facades      map[string]string
	casts        map[member]string
	relations    map[member]string
	arena        *types.Arena
}

func Discover(fsys fs.FS, autoload *composer.Autoload, sources []string) (*App, error) {
	framework, err := discovery.Framework(fsys, autoload)
	if err != nil {
		return nil, err
	}
	app := &App{
		guards: map[string]guard{}, bindings: map[string][]string{}, facades: map[string]string{},
		casts: map[member]string{}, relations: map[member]string{}, arena: types.NewArena(),
	}
	if err := app.readAuth(fsys, autoload, framework); err != nil {
		return nil, err
	}
	if err := app.readBindings(fsys, autoload); err != nil {
		return nil, err
	}
	for _, path := range sources {
		if err := app.scanSource(fsys, path); err != nil {
			return nil, err
		}
	}
	if err := app.resolveFacades(fsys, autoload); err != nil {
		return nil, err
	}
	app.arena.Freeze()
	return app, nil
}

func (app *App) guardOf(name string) (guard, bool) {
	g, ok := app.guards[name]
	return g, ok
}

func (app *App) defaultGuardOf() (guard, bool) { return app.guardOf(app.defaultGuard) }

func open(fsys fs.FS, path string, read func(*discovery.File) error) error {
	f, err := discovery.Open(fsys, path)
	if err != nil {
		return err
	}
	return errors.Join(read(f), f.Close())
}

func (app *App) readAuth(fsys fs.FS, autoload *composer.Autoload, framework string) error {
	for _, path := range discovery.ConfigPaths(autoload, framework, authConfig) {
		err := open(fsys, path, app.auth)
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (app *App) auth(f *discovery.File) error {
	root, err := f.Returned()
	if err != nil {
		return err
	}
	if defaults, ok := array(f, root, defaultsKey); ok {
		name, _ := text(f, defaults, guardKey)
		app.defaultGuard = strings.Clone(name)
	}
	providers, _ := array(f, root, providersKey)
	guards, ok := array(f, root, guardsKey)
	if !ok {
		return nil
	}
	for _, item := range guards.Items().All() {
		name, ok := f.Text(item.Key())
		config, isArray := ast.As[ast.Array](item.Value())
		if !ok || !isArray {
			continue
		}
		driver, _ := text(f, config, driverKey)
		g := guard{stateful: driver == sessionDriver}
		if provider, ok := text(f, config, providerKey); ok {
			if p, ok := array(f, providers, provider); ok {
				model, _ := text(f, p, modelKey)
				g.model = strings.Clone(model)
			}
		}
		app.guards[strings.Clone(name)] = g
	}
	return nil
}

func array(f *discovery.File, a ast.Array, key string) (ast.Array, bool) {
	if a.IsNil() {
		return ast.Array{}, false
	}
	x, ok := f.Item(a, key)
	if !ok {
		return ast.Array{}, false
	}
	return ast.As[ast.Array](x)
}

func text(f *discovery.File, a ast.Array, key string) (string, bool) {
	x, ok := f.Item(a, key)
	if !ok {
		return token.TextNone, false
	}
	return f.Text(x)
}

func (app *App) readBindings(fsys fs.FS, autoload *composer.Autoload) error {
	for candidate := range autoload.Candidates(classApplication) {
		err := open(fsys, candidate, app.coreAliases)
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return fmt.Errorf(errNoClass, classApplication, fs.ErrNotExist)
}

func (app *App) coreAliases(f *discovery.File) error {
	m, ok := f.Method(coreAliases)
	if !ok || m.Body().IsNil() {
		return fmt.Errorf(errNoMethod, f.Name, classApplication, coreAliases)
	}
	var aliases ast.Array
	ast.Walk(m.Body().Node(), func(n ast.Node) bool {
		if a, ok := ast.As[ast.Array](n); ok && aliases.IsNil() {
			aliases = a
		}
		return aliases.IsNil()
	})
	for _, item := range aliases.Items().All() {
		name, ok := f.Text(item.Key())
		classes, isList := f.Eval(item.Value())
		if !ok || !isList {
			continue
		}
		key := strings.Clone(name)
		for _, c := range classes.Items() {
			if class, ok := c.Value.Text(); ok {
				app.bindings[key] = append(app.bindings[key], strings.Clone(class))
			}
		}
	}
	return nil
}

func (app *App) scanSource(fsys fs.FS, path string) error {
	src, err := hostfs.ReadString(fsys, path)
	if err != nil {
		return fmt.Errorf(errReading, path, err)
	}
	if !interesting(src) {
		return nil
	}
	return discovery.Inspect(path, src, app.scan)
}

func interesting(src string) bool {
	if strings.Contains(src, macroNeedle) || strings.Contains(src, castsNeedle) {
		return true
	}
	for i := 0; ; {
		at := strings.Index(src[i:], relationNeedle)
		if at < 0 {
			return false
		}
		rest := src[i+at+len(relationNeedle):]
		if strings.HasPrefix(rest, hasRelation) || strings.HasPrefix(rest, belongsRelation) || strings.HasPrefix(rest, morphRelation) {
			return true
		}
		i += at + len(relationNeedle)
	}
}

func (app *App) resolveFacades(fsys fs.FS, autoload *composer.Autoload) error {
	for i, m := range app.macros {
		target, seen := app.facades[m.class]
		if !seen {
			var err error
			if target, err = app.facadeTarget(fsys, autoload, m.class); err != nil {
				return err
			}
			app.facades[m.class] = target
		}
		app.macros[i].class = target
	}
	return nil
}

func (app *App) facadeTarget(fsys fs.FS, autoload *composer.Autoload, class string) (string, error) {
	target := class
	for candidate := range autoload.Candidates(class) {
		err := open(fsys, candidate, func(f *discovery.File) error {
			m, ok := f.Method(facadeAccessor)
			if !ok || m.Body().IsNil() {
				return nil
			}
			for _, s := range m.Body().Stmts().All() {
				ret, ok := ast.As[ast.Return](s)
				if !ok {
					continue
				}
				accessor, ok := f.Text(ret.Value())
				if !ok {
					return nil
				}
				target = strings.Clone(accessor)
				if bound := app.bindings[accessor]; len(bound) > 0 {
					target = bound[0]
				}
				return nil
			}
			return nil
		})
		if !errors.Is(err, fs.ErrNotExist) {
			return target, err
		}
	}
	return target, nil
}
