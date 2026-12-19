package cakephp

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/phpfile"
)

const (
	configDir    = "config"
	appConfig    = "app.php"
	appKey       = "App"
	namespaceKey = "namespace"
)

type table struct {
	associations []association
	behaviors    []string
	entity       string
	name         string
}

type App struct {
	namespace string
	tables    map[string]*table
	schemas   map[string]map[string]column
}

func Discover(fsys fs.FS, autoload *composer.Autoload, sources []string) (*App, error) {
	app := &App{tables: map[string]*table{}, schemas: map[string]map[string]column{}}
	if err := app.readNamespace(fsys, filepath.Join(autoload.Dir(), configDir, appConfig)); err != nil {
		return nil, err
	}
	if err := phpfile.Scan(hostfs.NewReader(fsys), sources, interesting, app.scan); err != nil {
		return nil, err
	}
	return app, nil
}

func (app *App) readNamespace(fsys fs.FS, path string) error {
	f, err := phpfile.Open(fsys, path)
	if err != nil {
		return err
	}
	return errors.Join(app.namespaceOf(f), f.Close())
}

func (app *App) namespaceOf(f *phpfile.File) error {
	root, err := f.Returned()
	if err != nil {
		return err
	}
	settings, ok := f.ArrayItem(root, appKey)
	if !ok {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	text, ok := f.TextItem(settings, namespaceKey)
	if !ok {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	app.namespace = strings.Clone(text)
	return nil
}

func (app *App) table(class string) *table {
	t, ok := app.tables[class]
	if !ok {
		t = &table{}
		app.tables[strings.Clone(class)] = t
	}
	return t
}
