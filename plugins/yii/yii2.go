package yii

import (
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	configDir         = "config"
	anyDir            = "*"
	anyConfig         = "*" + token.TextSourceExtension
	componentsKey     = "components"
	containerKey      = "container"
	definitionsKey    = "definitions"
	singletonsKey     = "singletons"
	userComponent     = "user"
	identityClassKey  = "identityClass"
	coreComponentsFor = "coreComponents"
)

var applicationClasses = [...]string{classApplication, classWebApplication, classConsoleApp}

var definitionKinds = [...]string{definitionsKey, singletonsKey}

type configured struct {
	id    string
	value value
}

func (app *App) readApplications(r *reader, autoload *composer.Autoload) {
	for _, class := range applicationClasses {
		app.readCore(r, autoload, class)
	}
	var pending []configured
	root := autoload.Dir()
	for _, pattern := range [...]string{filepath.Join(root, configDir, anyConfig), filepath.Join(root, anyDir, configDir, anyConfig)} {
		for _, path := range r.glob(pattern) {
			pending = app.readConfig(r, path, pending)
		}
	}
	for _, c := range pending {
		class, ok := r.classOf(c.value)
		if !ok {
			if _, seen := app.components[c.id]; !seen {
				app.components[c.id] = nil
			}
			continue
		}
		if concrete, ok := app.definitions[class]; ok {
			class = concrete
		}
		app.components[c.id] = appendNew(app.components[c.id], class)
	}
}

func (app *App) readCore(r *reader, autoload *composer.Autoload, class string) {
	for candidate := range autoload.Candidates(class) {
		src := r.open(candidate)
		if src == nil {
			continue
		}
		m, ok := src.f.Method(coreComponentsFor)
		if !ok || m.Body().IsNil() {
			r.fail(phpfile.MissingMethod(candidate, class, coreComponentsFor))
			return
		}
		core := map[string]string{}
		for _, s := range m.Body().Stmts().All() {
			if ret, ok := ast.As[ast.Return](s); ok {
				r.entries(value{src: src, x: ret.Value()}, func(e entry) {
					if c, ok := r.classOf(e.value); ok && e.keyed {
						core[strings.Clone(e.key)] = strings.Clone(c)
					}
				})
			}
		}
		app.core[class] = core
		return
	}
	r.fail(phpfile.MissingClass(class))
}

func (app *App) readConfig(r *reader, path string, pending []configured) []configured {
	root := returned(r.open(path))
	r.lookup(root, containerKey, func(container value) {
		for _, kind := range definitionKinds {
			r.lookup(container, kind, func(defs value) { app.define(r, defs) })
		}
	})
	r.lookup(root, componentsKey, func(components value) {
		r.entries(components, func(e entry) {
			if !e.keyed {
				return
			}
			pending = append(pending, configured{id: strings.Clone(e.key), value: e.value})
			if e.key != userComponent {
				return
			}
			r.lookup(e.value, identityClassKey, func(identity value) {
				if class, ok := r.text(identity); ok {
					app.identities = appendNew(app.identities, class)
				}
			})
		})
	})
	return pending
}

func (app *App) define(r *reader, defs value) {
	r.entries(defs, func(e entry) {
		if !e.keyed {
			return
		}
		if class, ok := r.classOf(e.value); ok {
			app.definitions[strings.Clone(e.key)] = strings.Clone(class)
		}
	})
}
