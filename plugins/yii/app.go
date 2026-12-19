package yii

import (
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/plugins/extension"
)

var ErrNotYii = errors.New(msgNotYii)

type relation struct {
	model string
	many  bool
}

type App struct {
	components  map[string][]string
	core        map[string]map[string]string
	definitions map[string]string
	identities  []string
	behaviors   map[string][]string
	relations   map[extension.Member]relation
	finders     map[string]string
	queries     map[string]string
}

func Discover(fsys fs.FS, autoload *composer.Autoload, sources []string) (*App, error) {
	packages, err := composer.Installed(fsys, autoload.VendorDir())
	if err != nil {
		return nil, err
	}
	yii2 := slices.IndexFunc(packages, func(p composer.Package) bool { return p.Name == packageYii2 })
	yii3 := slices.IndexFunc(packages, func(p composer.Package) bool { return p.Name == packageDI })
	if yii2 < 0 && yii3 < 0 {
		return nil, ErrNotYii
	}
	app := &App{
		components: map[string][]string{}, core: map[string]map[string]string{}, definitions: map[string]string{}, behaviors: map[string][]string{},
		relations: map[extension.Member]relation{}, finders: map[string]string{}, queries: map[string]string{},
	}
	r := newReader(fsys)
	if yii2 >= 0 {
		app.readApplications(r, autoload)
	}
	if yii3 >= 0 {
		app.readDefinitions(r, autoload, packages)
	}
	app.scanSources(r, sources)
	return app, r.close()
}

func appendNew(list []string, item string) []string {
	if slices.ContainsFunc(list, func(s string) bool { return strings.EqualFold(s, item) }) {
		return list
	}
	return append(list, strings.Clone(item))
}
