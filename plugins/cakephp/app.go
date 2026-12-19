package cakephp

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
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
	reader := hostfs.NewReader(fsys)
	for _, path := range sources {
		if err := app.scanSource(reader, path); err != nil {
			return nil, err
		}
	}
	return app, nil
}

func (app *App) readNamespace(fsys fs.FS, path string) error {
	f, err := discovery.Open(fsys, path)
	if err != nil {
		return err
	}
	return errors.Join(app.namespaceOf(f), f.Close())
}

func (app *App) namespaceOf(f *discovery.File) error {
	root, err := f.Returned()
	if err != nil {
		return err
	}
	config, ok := f.Item(root, appKey)
	settings, isArray := ast.As[ast.Array](config)
	if !ok || !isArray {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	namespace, ok := f.Item(settings, namespaceKey)
	if !ok {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	text, ok := f.Text(namespace)
	if !ok {
		return fmt.Errorf(errNoNamespace, f.Name)
	}
	app.namespace = strings.Clone(text)
	return nil
}

func (app *App) scanSource(reader *hostfs.Reader, path string) error {
	data, err := reader.Read(path)
	if err != nil {
		return fmt.Errorf(errReading, path, err)
	}
	if !interesting(data) {
		return nil
	}
	return discovery.Inspect(path, string(data), app.scan)
}

func (app *App) table(class string) *table {
	t, ok := app.tables[class]
	if !ok {
		t = &table{}
		app.tables[strings.Clone(class)] = t
	}
	return t
}
