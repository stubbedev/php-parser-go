package yii

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/consteval"
)

const (
	mergePlan      = ".merge-plan.php"
	rootPackage    = "/"
	diGroup        = "di"
	diGroupPrefix  = diGroup + "-"
	delegatesGroup = diGroupPrefix + "delegates"
	providersGroup = diGroupPrefix + "providers"
	groupReference = "$"
)

var errBadPlan = errors.New(msgBadPlan)

func (app *App) readDefinitions(r *reader, autoload *composer.Autoload, packages []composer.Package) {
	configs := filepath.Join(autoload.Dir(), configDir)
	plan := r.open(filepath.Join(configs, mergePlan))
	if plan == nil {
		return
	}
	returned, err := plan.f.Returned()
	if err != nil {
		r.fail(err)
		return
	}
	environments, ok := plan.f.Eval(returned.Expr())
	if !ok || environments.Kind() != consteval.Array {
		r.fail(fmt.Errorf(errPlan, plan.f.Name, errBadPlan))
		return
	}
	dirs := make(map[string]string, len(packages)+1)
	dirs[rootPackage] = configs
	for _, p := range packages {
		dirs[p.Name] = p.Dir
	}
	for _, env := range environments.Items() {
		for _, group := range env.Value.Items() {
			name, ok := group.Key.Text()
			if !ok || !definitionGroup(name) {
				continue
			}
			for _, pkg := range group.Value.Items() {
				app.readPackageDefinitions(r, plan, dirs, pkg)
			}
		}
	}
}

func definitionGroup(name string) bool {
	if name == diGroup {
		return true
	}
	return strings.HasPrefix(name, diGroupPrefix) && !strings.HasPrefix(name, delegatesGroup) && !strings.HasPrefix(name, providersGroup)
}

func (app *App) readPackageDefinitions(r *reader, plan *source, dirs map[string]string, pkg consteval.Item) {
	name, ok := pkg.Key.Text()
	if !ok || pkg.Value.Kind() != consteval.Array {
		r.fail(fmt.Errorf(errPlan, plan.f.Name, errBadPlan))
		return
	}
	dir, installed := dirs[name]
	if !installed {
		return
	}
	for _, file := range pkg.Value.Items() {
		pattern, ok := file.Value.Text()
		if !ok {
			r.fail(fmt.Errorf(errPlan, plan.f.Name, errBadPlan))
			return
		}
		if strings.HasPrefix(pattern, groupReference) {
			continue
		}
		for _, path := range r.glob(filepath.Join(dir, filepath.FromSlash(pattern))) {
			app.define(r, returned(r.open(path)))
		}
	}
}
