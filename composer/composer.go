package composer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/token"
)

type Host struct {
	FS        fs.FS
	LookupEnv func(name string) (string, bool)
}

type Source uint8

const (
	Generated Source = iota
	Manifest
	numSources
)

var sourceNames = [numSources]string{Generated: generatedName, Manifest: manifestName}

func (s Source) String() string { return sourceNames[s] }

const (
	generatedName       = "generated"
	manifestName        = "manifest"
	envReferencePattern = `^(?:\$(\w+)|%(\w+)%)(.*)$`
)

const (
	manifestEnv      = "COMPOSER"
	vendorDirEnv     = "COMPOSER_VENDOR_DIR"
	homeEnv          = "COMPOSER_HOME"
	userHomeEnv      = "HOME"
	globalConfig     = "config.json"
	defaultManifest  = "composer.json"
	defaultVendorDir = "vendor"
	generatedDir     = "composer"
	homePlaceholder  = "{$home}"
	userHome         = "~"
	slash            = string(rune(token.CharSlash))
	uncPrefix        = string(rune(token.CharBackslash)) + string(rune(token.CharBackslash))
)

var envReference = regexp.MustCompile(envReferencePattern)

type rule struct {
	prefix string
	dirs   []string
}

type Autoload struct {
	source        Source
	dir           string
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
	includePaths  []string
	extra         json.RawMessage
}

type loader struct {
	host Host
	dir  string
}

func (l loader) env(name string) (string, bool) {
	v, ok := l.host.LookupEnv(name)
	return v, ok && v != token.TextNone
}

func (l loader) home() (string, bool) {
	if v, ok := l.env(homeEnv); ok {
		return l.expand(v, l.dir), true
	}
	return l.defaultHome()
}

func (l loader) expand(p, base string) string {
	if rest, ok := strings.CutPrefix(p, userHome); ok && rest != token.TextNone && isSeparator(rest[0]) {
		if user, ok := l.userDir(); ok {
			p = user + rest
		}
	} else if m := envReference.FindStringSubmatch(p); m != nil {
		p = l.envValue(m[1]+m[2]) + m[3]
	}
	return resolve(base, p)
}

func isSeparator(c byte) bool { return c == token.CharSlash || c == token.CharBackslash }

func isAbsolute(p string) bool {
	return strings.HasPrefix(p, slash) || strings.HasPrefix(p, uncPrefix) || (len(p) > 1 && p[1] == token.CharColon)
}

func resolve(base, p string) string {
	if !isAbsolute(p) {
		return filepath.Join(base, p)
	}
	return hostfs.OnVolumeOf(p, base)
}

func (l loader) setting(p, base string) string {
	if strings.Contains(p, homePlaceholder) {
		if home, ok := l.home(); ok {
			p = strings.ReplaceAll(p, homePlaceholder, home)
		}
	}
	return l.expand(p, base)
}

func Load(host Host, dir string) (*Autoload, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf(errNotAbsolute, dir)
	}
	l := loader{host, filepath.Clean(dir)}
	name := filepath.Join(l.dir, defaultManifest)
	if v, ok := l.env(manifestEnv); ok {
		name = l.expand(v, l.dir)
	}
	m, err := readManifest(host.FS, name)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(name)
	vendor, err := l.vendorDir(m)
	if err != nil {
		return nil, err
	}
	a := &Autoload{
		dir: root, vendorDir: l.setting(vendor, root), extra: m.Extra,
		psr4At: map[string]int{}, classMap: map[string]string{}, classesByFile: map[string][]string{},
	}
	switch err := a.readGenerated(host.FS, filepath.Join(a.vendorDir, generatedDir)); {
	case errors.Is(err, errNotGenerated):
		a.source = Manifest
		a.addManifest(root, m)
	case err != nil:
		return nil, err
	}
	return a, nil
}

func (l loader) vendorDir(m manifest) (string, error) {
	if v, ok := l.env(vendorDirEnv); ok {
		return v, nil
	}
	if m.Config.VendorDir != token.TextNone {
		return m.Config.VendorDir, nil
	}
	home, ok := l.home()
	if !ok {
		return defaultVendorDir, nil
	}
	g, err := readManifest(l.host.FS, filepath.Join(home, globalConfig))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return defaultVendorDir, nil
	case err != nil:
		return token.TextNone, err
	case g.Config.VendorDir != token.TextNone:
		return g.Config.VendorDir, nil
	}
	return defaultVendorDir, nil
}

func (a *Autoload) Source() Source         { return a.source }
func (a *Autoload) Dir() string            { return a.dir }
func (a *Autoload) VendorDir() string      { return a.vendorDir }
func (a *Autoload) Authoritative() bool    { return a.authoritative }
func (a *Autoload) IncludePaths() []string { return append([]string(nil), a.includePaths...) }
func (a *Autoload) Extra() json.RawMessage { return slices.Clone(a.extra) }

func (a *Autoload) AddPSR4(prefix string, dirs ...string) error {
	if prefix != token.TextNone && !strings.HasSuffix(prefix, classSeparator) {
		return fmt.Errorf(errPrefix, prefix, ErrRule)
	}
	clean := make([]string, len(dirs))
	for i, dir := range dirs {
		if !filepath.IsAbs(dir) {
			return fmt.Errorf(errRelativeDir, dir, prefix, ErrRule)
		}
		clean[i] = filepath.Clean(dir)
	}
	a.addPSR4(prefix, clean)
	return nil
}

func (a *Autoload) AddClassMap(class, file string) error {
	if !filepath.IsAbs(file) {
		return fmt.Errorf(errRelativeFile, file, class, ErrRule)
	}
	a.mapClass(strings.TrimPrefix(class, classSeparator), filepath.Clean(file))
	return nil
}

func (a *Autoload) mapClass(class, file string) {
	if old, ok := a.classMap[class]; ok {
		key := hostfs.Key(old)
		a.classesByFile[key] = slices.DeleteFunc(a.classesByFile[key], func(c string) bool { return c == class })
	}
	a.classMap[class] = file
	key := hostfs.Key(file)
	a.classesByFile[key] = append(a.classesByFile[key], class)
}

func (a *Autoload) addPSR4(prefix string, dirs []string) {
	if prefix == token.TextNone {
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
	if prefix == token.TextNone {
		a.psr0Fallback = append(a.psr0Fallback, dirs...)
		return
	}
	a.psr0 = append(a.psr0, rule{prefix, dirs})
}
