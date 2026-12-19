package codeigniter

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/token"
)

type App struct {
	namespace string
	models    []string
	schemas   map[string][]field
}

func Discover(fsys fs.FS, sources []string) (*App, error) {
	app := &App{schemas: map[string][]field{}}
	reader := hostfs.NewReader(fsys)
	for _, path := range sources {
		if err := app.scanSource(reader, path); err != nil {
			return nil, err
		}
	}
	if app.namespace == token.TextNone {
		return nil, errors.New(errNoNamespace)
	}
	slices.Sort(app.models)
	app.models = slices.Compact(app.models)
	return app, nil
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

func (app *App) field(table, name string) (column, bool) {
	for _, f := range app.schemas[table] {
		if f.name == name {
			return f.column, true
		}
	}
	return column{}, false
}
