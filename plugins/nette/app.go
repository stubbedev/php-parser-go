package nette

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	configDir       = "config"
	appDir          = "app"
	neonExtension   = ".neon"
	servicesKey     = "services"
	includesKey     = "includes"
	typeKey         = "type"
	classKey        = "class"
	implementKey    = "implement"
	createKey       = "create"
	factoryKey      = "factory"
	referencePrefix = "@"
	parameterMark   = "%"
	staticSeparator = "::"
	namespaceSep    = string(rune(token.CharBackslash))
	argumentsOpen   = "("
	listOpen        = "["
)

var definitionKeys = [...]string{typeKey, classKey, implementKey, createKey, factoryKey}

type service struct {
	class  string
	method string
}

type App struct {
	services map[string]service
}

func Discover(fsys fs.FS, autoload *composer.Autoload) (*App, error) {
	d := discovery{fsys: fsys, app: &App{services: map[string]service{}}, seen: map[string]bool{}}
	root := autoload.Dir()
	for _, dir := range [...]string{filepath.Join(root, configDir), filepath.Join(root, appDir, configDir)} {
		if err := d.dir(dir); err != nil {
			return nil, err
		}
	}
	return d.app, nil
}

type discovery struct {
	fsys fs.FS
	app  *App
	seen map[string]bool
}

func (d *discovery) dir(dir string) error {
	entries, err := fs.ReadDir(d.fsys, hostfs.Name(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf(errReading, dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), neonExtension) {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	for _, name := range names {
		if err := d.file(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func (d *discovery) file(path string) error {
	if d.seen[path] {
		return nil
	}
	d.seen[path] = true
	src, err := hostfs.ReadString(d.fsys, path)
	if err != nil {
		return fmt.Errorf(errReading, path, err)
	}
	entries := parseNeon(src)
	for i, e := range entries {
		if e.parent != noParent {
			continue
		}
		switch e.key {
		case includesKey:
			for _, inc := range children(entries, i) {
				if err := d.file(filepath.Join(filepath.Dir(path), filepath.FromSlash(inc.value))); err != nil {
					return err
				}
			}
		case servicesKey:
			d.services(entries, i)
		}
	}
	return nil
}

func children(entries []neonEntry, parent int) []neonEntry {
	var out []neonEntry
	for _, e := range entries[parent+1:] {
		if e.parent == parent {
			out = append(out, e)
		}
	}
	return out
}

func (d *discovery) services(entries []neonEntry, section int) {
	for i := section + 1; i < len(entries); i++ {
		e := entries[i]
		if e.parent != section || e.item {
			continue
		}
		if s, ok := definition(entries, i); ok {
			d.app.services[strings.Clone(e.key)] = s
		}
	}
}

func definition(entries []neonEntry, at int) (service, bool) {
	if v := entries[at].value; v != token.TextNone {
		return entity(v)
	}
	fields := children(entries, at)
	for _, key := range definitionKeys {
		for _, f := range fields {
			if f.key == key && f.value != token.TextNone {
				return entity(f.value)
			}
		}
	}
	return service{}, false
}

func entity(v string) (service, bool) {
	v, _, _ = strings.Cut(v, argumentsOpen)
	if strings.HasPrefix(v, referencePrefix) || strings.HasPrefix(v, listOpen) || strings.Contains(v, parameterMark) {
		return service{}, false
	}
	class, method, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(v), namespaceSep), staticSeparator)
	if class == token.TextNone {
		return service{}, false
	}
	return service{class: strings.Clone(class), method: strings.Clone(method)}, true
}
