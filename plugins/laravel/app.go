package laravel

import (
	"bytes"
	"errors"
	"io/fs"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/plugins/extension"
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
	relationNeedle  = token.TextVariablePrefix + token.TextThis + token.TextObjectOperator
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

type App struct {
	guards       map[string]guard
	defaultGuard string
	bindings     map[string][]string
	macros       []macro
	facades      map[string]string
	casts        map[extension.Member]string
	relations    map[extension.Member]string
	arena        *types.Arena
}

func Discover(fsys fs.FS, autoload *composer.Autoload, sources []string) (*App, error) {
	framework, err := discovery.Framework(fsys, autoload)
	if err != nil {
		return nil, err
	}
	app := &App{
		guards: map[string]guard{}, bindings: map[string][]string{}, facades: map[string]string{},
		casts: map[extension.Member]string{}, relations: map[extension.Member]string{}, arena: types.NewArena(),
	}
	if err := app.readAuth(fsys, autoload, framework); err != nil {
		return nil, err
	}
	if err := app.readBindings(fsys, autoload); err != nil {
		return nil, err
	}
	if err := phpfile.Scan(hostfs.NewReader(fsys), sources, interesting, app.scan); err != nil {
		return nil, err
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

func (app *App) readAuth(fsys fs.FS, autoload *composer.Autoload, framework string) error {
	for _, path := range discovery.ConfigPaths(autoload, framework, authConfig) {
		f, err := phpfile.Open(fsys, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		return errors.Join(app.auth(f), f.Close())
	}
	return nil
}

func (app *App) auth(f *phpfile.File) error {
	root, err := f.Returned()
	if err != nil {
		return err
	}
	if defaults, ok := f.ArrayItem(root, defaultsKey); ok {
		name, _ := f.TextItem(defaults, guardKey)
		app.defaultGuard = strings.Clone(name)
	}
	providers, _ := f.ArrayItem(root, providersKey)
	guards, ok := f.ArrayItem(root, guardsKey)
	if !ok {
		return nil
	}
	for _, item := range guards.Items().All() {
		name, ok := f.Text(item.Key())
		config, isArray := ast.As[ast.Array](item.Value())
		if !ok || !isArray {
			continue
		}
		driver, _ := f.TextItem(config, driverKey)
		g := guard{stateful: driver == sessionDriver}
		if provider, ok := f.TextItem(config, providerKey); ok {
			if p, ok := f.ArrayItem(providers, provider); ok {
				model, _ := f.TextItem(p, modelKey)
				g.model = strings.Clone(model)
			}
		}
		app.guards[strings.Clone(name)] = g
	}
	return nil
}

func (app *App) readBindings(fsys fs.FS, autoload *composer.Autoload) error {
	f, err := phpfile.OpenClass(fsys, autoload, classApplication)
	if err != nil {
		return err
	}
	return errors.Join(app.coreAliases(f), f.Close())
}

func (app *App) coreAliases(f *phpfile.File) error {
	m, ok := f.Method(coreAliases)
	if !ok || m.Body().IsNil() {
		return phpfile.MissingMethod(f.Name, classApplication, coreAliases)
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

func interesting(src []byte) bool {
	if bytes.Contains(src, []byte(macroNeedle)) || bytes.Contains(src, []byte(castsNeedle)) {
		return true
	}
	for i := 0; ; {
		at := bytes.Index(src[i:], []byte(relationNeedle))
		if at < 0 {
			return false
		}
		rest := src[i+at+len(relationNeedle):]
		if bytes.HasPrefix(rest, []byte(hasRelation)) || bytes.HasPrefix(rest, []byte(belongsRelation)) || bytes.HasPrefix(rest, []byte(morphRelation)) {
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

func (app *App) facadeTarget(fsys fs.FS, autoload *composer.Autoload, class string) (target string, err error) {
	target = class
	f, err := phpfile.OpenClass(fsys, autoload, class)
	if errors.Is(err, fs.ErrNotExist) {
		return target, nil
	}
	if err != nil {
		return target, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	m, ok := f.Method(facadeAccessor)
	if !ok || m.Body().IsNil() {
		return target, nil
	}
	for _, s := range m.Body().Stmts().All() {
		ret, ok := ast.As[ast.Return](s)
		if !ok {
			continue
		}
		accessor, ok := f.Text(ret.Value())
		if !ok {
			return target, nil
		}
		target = strings.Clone(accessor)
		if bound := app.bindings[accessor]; len(bound) > 0 {
			target = bound[0]
		}
		return target, nil
	}
	return target, nil
}
