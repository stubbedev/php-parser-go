package symfony

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	cacheDir         = "var/cache/dev"
	containerSuffix  = "Container.xml"
	servicesYAML     = "config/services.yaml"
	maxAliasHops     = 32
	aliasOptionalTag = "?"
)

type Project struct {
	FS        fs.FS
	Autoload  *composer.Autoload
	Sources   []string
	Container string
}

type handler struct {
	class, method, message string
}

type App struct {
	arena      *types.Arena
	compiled   bool
	services   map[string]string
	autowired  []string
	parameters map[string]types.Type
	commands   []command
	defaults   []input
	forms      map[string]string
	handlers   []handler
}

func Discover(p Project) (*App, error) {
	app := &App{
		arena: types.NewArena(), services: map[string]string{},
		parameters: map[string]types.Type{}, forms: map[string]string{},
	}
	aliases := map[string]string{}
	if err := app.readConfig(p, aliases); err != nil {
		return nil, err
	}
	app.resolveAliases(aliases)
	if err := app.readApplication(p.FS, p.Autoload); err != nil {
		return nil, err
	}
	vendor := p.Autoload.VendorDir()
	own := make([]string, 0, len(p.Sources))
	for _, path := range p.Sources {
		if _, inVendor := hostfs.Within(vendor, path); !inVendor {
			own = append(own, path)
		}
	}
	if err := phpfile.Scan(hostfs.NewReader(p.FS), own, interesting, app.scan); err != nil {
		return nil, err
	}
	app.arena.Freeze()
	return app, nil
}

func (app *App) readConfig(p Project, aliases map[string]string) error {
	path := p.Container
	if path == token.TextNone {
		found, err := compiledContainer(p.FS, filepath.Join(p.Autoload.Dir(), filepath.FromSlash(cacheDir)))
		if err != nil {
			return err
		}
		path = found
	}
	if path == token.TextNone {
		return app.readServicesFile(p.FS, filepath.Join(p.Autoload.Dir(), filepath.FromSlash(servicesYAML)), aliases)
	}
	src, err := hostfs.ReadString(p.FS, path)
	if err != nil {
		return phpfile.ReadError(path, err)
	}
	app.compiled = true
	app.readContainer(src, aliases)
	return nil
}

func compiledContainer(fsys fs.FS, dir string) (string, error) {
	entries, err := fs.ReadDir(fsys, hostfs.Name(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return token.TextNone, nil
	}
	if err != nil {
		return token.TextNone, phpfile.ReadError(dir, err)
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), containerSuffix) {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return token.TextNone, nil
}

func (app *App) readServicesFile(fsys fs.FS, path string, aliases map[string]string) error {
	src, err := hostfs.ReadString(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return phpfile.ReadError(path, err)
	}
	return app.readServicesYAML(path, src, aliases)
}

func (app *App) resolveAliases(aliases map[string]string) {
	for id, target := range aliases {
		for range maxAliasHops {
			next, ok := aliases[target]
			if !ok {
				break
			}
			target = next
		}
		class, ok := app.services[target]
		if !ok {
			class = target
		}
		app.services[id] = class
	}
}

func (app *App) autowires(class string) bool {
	return slices.ContainsFunc(app.autowired, func(prefix string) bool { return strings.HasPrefix(class, prefix) })
}
