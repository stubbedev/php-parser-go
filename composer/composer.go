package composer

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
)

type Env func(name string) (string, bool)

type Source uint8

const (
	Generated Source = iota
	Manifest
	numSources
)

var sourceNames = [numSources]string{Generated: "generated", Manifest: "manifest"}

func (s Source) String() string { return sourceNames[s] }

const (
	manifestEnv      = "COMPOSER"
	vendorDirEnv     = "COMPOSER_VENDOR_DIR"
	defaultManifest  = "composer.json"
	defaultVendorDir = "vendor"
	generatedDir     = "composer"
)

type rule struct {
	prefix string
	dirs   []string
}

type Autoload struct {
	source        Source
	vendorDir     string
	authoritative bool
	psr4          []rule
	psr4At        map[string]int
	psr4Fallback  []string
	psr0          []rule
	psr0Fallback  []string
	classMap      map[string]string
	classesByFile map[string][]string
	classPaths    []string
	files         []string
}

func Load(fsys fs.FS, env Env) (*Autoload, error) {
	name := defaultManifest
	if v, ok := env(manifestEnv); ok && v != "" {
		name = path.Clean(v)
	}
	m, err := readManifest(fsys, name)
	if err != nil {
		return nil, err
	}
	root := path.Dir(name)
	vendor := m.Config.VendorDir
	if v, ok := env(vendorDirEnv); ok && v != "" {
		vendor = v
	}
	if vendor == "" {
		vendor = defaultVendorDir
	}
	if path.IsAbs(vendor) {
		return nil, fmt.Errorf(errVendorOutside, vendor)
	}
	vendor = path.Join(root, vendor)
	if !fs.ValidPath(vendor) {
		return nil, fmt.Errorf(errVendorOutside, vendor)
	}
	a := &Autoload{vendorDir: vendor, psr4At: map[string]int{}, classMap: map[string]string{}, classesByFile: map[string][]string{}}
	switch err := a.readGenerated(fsys, path.Join(vendor, generatedDir)); {
	case errors.Is(err, errNotGenerated):
		a.source = Manifest
		a.addManifest(root, m)
	case err != nil:
		return nil, err
	}
	return a, nil
}

func (a *Autoload) Source() Source      { return a.source }
func (a *Autoload) VendorDir() string   { return a.vendorDir }
func (a *Autoload) Authoritative() bool { return a.authoritative }

func (a *Autoload) addPSR4(prefix string, dirs []string) {
	if prefix == "" {
		a.psr4Fallback = append(a.psr4Fallback, dirs...)
		return
	}
	if i, ok := a.psr4At[prefix]; ok {
		a.psr4[i].dirs = append(a.psr4[i].dirs, dirs...)
		return
	}
	a.psr4At[prefix] = len(a.psr4)
	a.psr4 = append(a.psr4, rule{prefix, dirs})
}

func (a *Autoload) addPSR0(prefix string, dirs []string) {
	if prefix == "" {
		a.psr0Fallback = append(a.psr0Fallback, dirs...)
		return
	}
	a.psr0 = append(a.psr0, rule{prefix, dirs})
}
