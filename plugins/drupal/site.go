package drupal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	coreDir           = "core"
	libDir            = "lib"
	includesDir       = "includes"
	srcDir            = "src"
	testsDir          = "tests"
	sitesDir          = "sites"
	entityDir         = "Entity"
	drupalDir         = "Drupal"
	drupalClassFile   = "Drupal.php"
	infoSuffix        = ".info.yml"
	servicesSuffix    = ".services.yml"
	apiSuffix         = ".api.php"
	coreServices      = "core.services.yml"
	installerPaths    = "installer-paths"
	coreInstallerType = "type:drupal-core"
	namespaceRoot     = "Drupal\\"
	testsNamespace    = "Drupal\\Tests\\"
	hiddenPrefix      = "."
	webRoot           = "web"
	docRoot           = "docroot"
	modulesDir        = "modules"
	profilesDir       = "profiles"
	themesDir         = "themes"
	vendorDir         = "vendor"
	nodeModulesDir    = "node_modules"
	assetsDir         = "assets"
	cssDir            = "css"
	jsDir             = "js"
	imagesDir         = "images"
	templatesDir      = "templates"
	configDir         = "config"
	filesDir          = "files"
	miscDir           = "misc"
	moduleExt         = ".module"
	installExt        = ".install"
	themeExt          = ".theme"
	profileExt        = ".profile"
	engineExt         = ".engine"
	incExt            = ".inc"
	testsNS           = "Tests"
	kernelTestsNS     = "KernelTests"
	functionalNS      = "FunctionalTests"
	javascriptNS      = "FunctionalJavascriptTests"
	buildTestsNS      = "BuildTests"
	testToolsNS       = "TestTools"
	testSiteNS        = "TestSite"
)

var (
	extensionRoots = [...]string{coreDir, modulesDir, profilesDir, themesDir, sitesDir}
	proceduralExts = [...]string{moduleExt, installExt, themeExt, profileExt, engineExt, incExt}
	skippedDirs    = map[string]bool{
		srcDir: true, libDir: true, vendorDir: true, nodeModulesDir: true, assetsDir: true, cssDir: true, jsDir: true,
		imagesDir: true, templatesDir: true, configDir: true, filesDir: true, miscDir: true,
	}
	coreTestNamespaces = [...]string{testsNS, kernelTestsNS, functionalNS, javascriptNS, buildTestsNS, testToolsNS, testSiteNS}
	rootCandidates     = [...]string{token.TextCurrentDir, webRoot, docRoot}
)

var ErrNoDrupal = errors.New(errNoDrupal)

type Extension struct {
	Name string
	Dir  string
}

type Namespace struct {
	Prefix string
	Dir    string
}

type Site struct {
	root       string
	extensions []Extension
	files      []string
	services   map[string]service
	entities   []entityType
	hooks      hookSet
}

func Discover(fsys fs.FS, autoload *composer.Autoload) (*Site, error) {
	root, err := drupalRoot(fsys, autoload)
	if err != nil {
		return nil, err
	}
	s := &Site{root: root}
	found, err := s.scan(fsys)
	if err != nil {
		return nil, err
	}
	s.files = found.procedural(s.extensions, s.path(coreDir, includesDir))
	files := reader{hostfs.NewReader(fsys)}
	if s.services, err = readServices(files, found.serviceFiles(s.path(coreDir, coreServices), s.extensions)); err != nil {
		return nil, err
	}
	entityFiles, err := found.entityFiles(fsys, s.extensions)
	if err != nil {
		return nil, err
	}
	if s.entities, err = readEntityTypes(files, entityFiles); err != nil {
		return nil, err
	}
	if s.hooks, err = readHooks(files, found.apis, s.extensions); err != nil {
		return nil, err
	}
	return s, nil
}

type reader struct{ r *hostfs.Reader }

func (r reader) read(path string) (string, error) {
	data, err := r.r.Read(path)
	if err != nil {
		return token.TextNone, phpfile.ReadError(path, err)
	}
	return unsafe.String(unsafe.SliceData(data), len(data)), nil //nolint:gosec
}

func (s *Site) Root() string { return s.root }

func (s *Site) Extensions() []Extension { return slices.Clone(s.extensions) }

func (s *Site) Files() []string { return slices.Clone(s.files) }

func (s *Site) Namespaces() []Namespace {
	out := make([]Namespace, 0, 2*len(s.extensions)+len(coreTestNamespaces))
	for _, e := range s.extensions {
		out = append(out,
			Namespace{Prefix: namespaceRoot + e.Name + token.TextNamespaceSeparator, Dir: filepath.Join(e.Dir, srcDir)},
			Namespace{Prefix: testsNamespace + e.Name + token.TextNamespaceSeparator, Dir: filepath.Join(e.Dir, testsDir, srcDir)},
		)
	}
	for _, name := range coreTestNamespaces {
		out = append(out, Namespace{Prefix: namespaceRoot + name + token.TextNamespaceSeparator, Dir: s.path(coreDir, testsDir, drupalDir, name)})
	}
	return out
}

func (s *Site) Sources(fsys fs.FS) ([]string, error) {
	files := slices.Clone(s.files)
	for _, ns := range s.Namespaces() {
		err := hostfs.Walk(fsys, ns.Dir, func(p string, dir bool) bool {
			if !dir && hostfs.HasSuffix(p, token.TextSourceExtension) {
				files = append(files, strings.Clone(p))
			}
			return true
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf(errWalking, ns.Dir, err)
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

func (s *Site) path(parts ...string) string {
	return filepath.Join(append([]string{s.root}, parts...)...)
}

func drupalRoot(fsys fs.FS, autoload *composer.Autoload) (string, error) {
	if core, ok := installedCore(autoload); ok {
		return filepath.Dir(core), nil
	}
	for _, c := range rootCandidates {
		dir := filepath.Join(autoload.Dir(), c)
		if _, err := fs.Stat(fsys, hostfs.Name(filepath.Join(dir, coreDir, libDir, drupalClassFile))); err == nil {
			return dir, nil
		}
	}
	return token.TextNone, fmt.Errorf(errNoRoot, autoload.Dir(), ErrNoDrupal)
}

func installedCore(autoload *composer.Autoload) (string, bool) {
	var extra map[string]json.RawMessage
	if err := json.Unmarshal(autoload.Extra(), &extra); err != nil {
		return token.TextNone, false
	}
	var paths map[string][]string
	if err := json.Unmarshal(extra[installerPaths], &paths); err != nil {
		return token.TextNone, false
	}
	for _, dir := range slices.Sorted(maps.Keys(paths)) {
		if slices.Contains(paths[dir], coreInstallerType) {
			return filepath.Join(autoload.Dir(), dir), true
		}
	}
	return token.TextNone, false
}

type found struct {
	procedurals []string
	serviceYmls []string
	apis        []string
	coreEntity  []string
}

func (s *Site) scan(fsys fs.FS) (found, error) {
	var f found
	visit := func(p string, dir bool) bool {
		name := filepath.Base(p)
		if dir {
			return !skippedDirs[name] && !strings.HasPrefix(name, hiddenPrefix)
		}
		switch {
		case strings.HasSuffix(name, infoSuffix):
			s.extensions = append(s.extensions, Extension{Name: strings.Clone(strings.TrimSuffix(name, infoSuffix)), Dir: strings.Clone(filepath.Dir(p))})
		case strings.HasSuffix(name, servicesSuffix):
			f.serviceYmls = append(f.serviceYmls, strings.Clone(p))
		case strings.HasSuffix(name, apiSuffix):
			f.apis = append(f.apis, strings.Clone(p))
		case procedural(name):
			f.procedurals = append(f.procedurals, strings.Clone(p))
		}
		return true
	}
	for _, r := range extensionRoots {
		dir := s.path(r)
		if err := hostfs.Walk(fsys, dir, visit); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return f, fmt.Errorf(errWalking, dir, err)
		}
	}
	lib := s.path(coreDir, libDir, drupalDir)
	err := hostfs.Walk(fsys, lib, func(p string, dir bool) bool {
		switch {
		case dir:
		case strings.HasSuffix(p, apiSuffix):
			f.apis = append(f.apis, strings.Clone(p))
		case filepath.Base(filepath.Dir(p)) == entityDir && hostfs.HasSuffix(p, token.TextSourceExtension):
			f.coreEntity = append(f.coreEntity, strings.Clone(p))
		}
		return true
	})
	if err != nil {
		return f, fmt.Errorf(errWalking, lib, err)
	}
	return f, nil
}

func procedural(name string) bool {
	for _, ext := range proceduralExts {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

func (f found) procedural(exts []Extension, includes string) []string {
	dirs := make(map[string]bool, 2*len(exts)+1)
	dirs[includes] = true
	for _, e := range exts {
		dirs[e.Dir] = true
		dirs[filepath.Join(e.Dir, includesDir)] = true
	}
	out := make([]string, 0, len(f.procedurals))
	for _, p := range f.procedurals {
		if dirs[filepath.Dir(p)] {
			out = append(out, p)
		}
	}
	return out
}

func (f found) serviceFiles(core string, exts []Extension) []string {
	wanted := make(map[string]bool, len(exts))
	for _, e := range exts {
		wanted[filepath.Join(e.Dir, e.Name+servicesSuffix)] = true
	}
	out := []string{core}
	for _, p := range f.serviceYmls {
		if wanted[p] {
			out = append(out, p)
		}
	}
	return out
}

func (f found) entityFiles(fsys fs.FS, exts []Extension) ([]string, error) {
	out := slices.Clone(f.coreEntity)
	for _, e := range exts {
		dir := filepath.Join(e.Dir, srcDir, entityDir)
		err := hostfs.Walk(fsys, dir, func(p string, isDir bool) bool {
			if !isDir && hostfs.HasSuffix(p, token.TextSourceExtension) {
				out = append(out, strings.Clone(p))
			}
			return isDir && p == dir
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf(errWalking, dir, err)
		}
	}
	return out, nil
}
