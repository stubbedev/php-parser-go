package composer_test

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/hostfstest"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	testdataDir = "testdata"
	projectName = "proj"
	firstClass  = `App\A`
	emptyJSON   = "{}"
	invalidJSON = "{"

	manifestFixture          = "manifest.json"
	locationsPSR4Fixture     = "php/locations_psr4.php"
	emptyMapFixture          = "php/empty.php"
	realFixture              = "php/real.php"
	authoritativeFixture     = "php/real_authoritative.php"
	returnArrayFixture       = "php/return_array.php"
	returnIntFixture         = "php/return_int.php"
	dynamicFixture           = "php/dynamic.php"
	includePathsFixture      = "php/include_paths.php"
	generatedPSR4Fixture     = "php/generated_psr4.php"
	generatedPSR0Fixture     = "php/generated_namespaces.php"
	generatedClassMapFixture = "php/generated_classmap.php"
	generatedFilesFixture    = "php/generated_files.php"

	manifestCandidateCases      = "manifest_candidates.txt"
	manifestClassCases          = "manifest_classes.txt"
	manifestListCases           = "manifest_lists.txt"
	projectLocationCases        = "locations_project.txt"
	manifestLocationCases       = "locations_manifest.txt"
	generatedLocationCases      = "locations_generated.txt"
	globalLocationCases         = "locations_global.txt"
	includePathCases            = "include_paths.txt"
	generatedCandidateCases     = "generated_candidates.txt"
	authoritativeCandidateCases = "authoritative_candidates.txt"
	generatedListCases          = "generated_lists.txt"
	generatedClassCases         = "generated_classes.txt"
	installedCases              = "installed.txt"
	addedRuleCases              = "added_rules.txt"
	addedCandidateCases         = "added_candidates.txt"
	addedClassCases             = "added_classes.txt"
	invalidRuleCases            = "invalid_rules.txt"

	rulePSR4     = "psr-4"
	ruleClassMap = "classmap"

	listFiles          = "files"
	listRoots          = "roots"
	includeFromSources = "manifest"
	includeFromMaps    = "generated"
	includeManifest    = `{"include-path": ["lib/", "/usr/share/php"]}`

	globalDir      = "/c"
	otherManifest  = "x.json"
	relativeDir    = "relative"
	badPSR4        = `{"autoload": {"psr-4": {"A\\": 1}}}`
	extraManifest  = `{"extra": {"laravel": {"dont-discover": ["*"]}}}`
	extra          = `{"laravel": {"dont-discover": ["*"]}}`
	packageA       = "acme/a"
	packageB       = "acme/b"
	packageADir    = "vendor/acme/a"
	packageBDir    = "/opt/b"
	packageAExtra  = `{"x": 1}`
	noManifest     = "no manifest"
	missingOther   = "other manifest missing"
	notAMap        = "not a map"
	dynamicEntry   = "dynamic entry"
	partGenerated  = "partly generated"
	invalidJSONFor = "invalid json"
	badGlobal      = "bad global config"
	badPSR4For     = "bad psr-4"

	errCheck         = "%s:\n got %q\nwant %q"
	errFixture       = "reading fixture %s: %v"
	errSource        = "unknown source %q"
	errLocationShape = "%s: case %q has %d fields, want %d and pairs of environment variables"
	errManifestState = "source %s, vendor %s, authoritative %t"
	errLocation      = "%s: vendor %s, source %s, first %q"
	errNotAuthor     = "not authoritative"
	errLoad          = "%s: %v, want %v"
	errLoaded        = "%s: loaded"
	errLoadedRel     = "loaded a relative project dir"
	errInstalled     = "%s: %v"
	errInstalledWant = "%s: %+v, want %+v"
	errNoInstalled   = "missing installed.json: %v"
	errExtra         = "extra %s"
	errAddRule       = "adding %q: %v"
	errRuleAccepted  = "adding %q: %v, want %v"
)

var projectDir = hostfstest.Path(projectName)

func host(fsys fstest.MapFS, vars map[string]string) composer.Host {
	files := make(fstest.MapFS, len(fsys))
	for name, f := range fsys {
		files[hostfs.Name(abs(name))] = f
	}
	return composer.Host{FS: files, LookupEnv: func(name string) (string, bool) {
		v, ok := vars[name]
		if strings.HasPrefix(v, token.TextPathSeparator) {
			v = hostfstest.Path(v)
		}
		return v, ok
	}}
}

func abs(p string) string {
	switch {
	case p == token.TextNone:
		return token.TextNone
	case strings.HasPrefix(p, token.TextPathSeparator):
		return hostfstest.Path(p)
	}
	return hostfstest.Path(path.Join(projectName, p))
}

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdataDir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf(errFixture, name, err)
	}
	return string(data)
}

func load(t *testing.T, fsys fstest.MapFS, vars map[string]string) *composer.Autoload {
	t.Helper()
	a, err := composer.Load(host(fsys, vars), projectDir)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func check(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) && (len(got) > 0 || len(want) > 0) {
		t.Errorf(errCheck, what, got, want)
	}
}

func checkPaths(t *testing.T, what string, got, want []string) {
	t.Helper()
	full := make([]string, len(want))
	for i, w := range want {
		full[i] = abs(w)
	}
	check(t, what, got, full)
}

func lists(t *testing.T, cases string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, c := range casefile.Read(t, cases) {
		out[c[0]] = c[1:]
	}
	return out
}

func checkCandidates(t *testing.T, a *composer.Autoload, cases string) {
	t.Helper()
	for _, c := range casefile.Read(t, cases) {
		checkPaths(t, c[0], slices.Collect(a.Candidates(c[1])), c[2:])
	}
}

func checkClasses(t *testing.T, a *composer.Autoload, cases string) {
	t.Helper()
	for _, c := range casefile.Read(t, cases) {
		check(t, c[0], a.ClassesAt(abs(c[0])), c[1:])
	}
}

func checkLists(t *testing.T, a *composer.Autoload, cases string) {
	t.Helper()
	want := lists(t, cases)
	checkPaths(t, listFiles, a.Files(), want[listFiles])
	checkPaths(t, listRoots, a.Roots(), want[listRoots])
}

func TestManifest(t *testing.T) {
	a := load(t, fstest.MapFS{composer.ManifestFile: file(fixture(t, manifestFixture))}, nil)
	if a.Source() != composer.Manifest || a.VendorDir() != abs(composer.VendorDir) || a.Authoritative() {
		t.Errorf(errManifestState, a.Source(), a.VendorDir(), a.Authoritative())
	}
	for _, c := range casefile.Read(t, manifestCandidateCases) {
		checkPaths(t, c[0], slices.Collect(a.Candidates(c[0])), c[1:])
	}
	checkLists(t, a, manifestListCases)
	checkClasses(t, a, manifestClassCases)
}

type location struct {
	name   string
	fsys   fstest.MapFS
	env    map[string]string
	vendor string
	source composer.Source
	first  string
}

func source(t *testing.T, name string) composer.Source {
	t.Helper()
	for _, s := range []composer.Source{composer.Generated, composer.Manifest} {
		if s.String() == name {
			return s
		}
	}
	t.Fatalf(errSource, name)
	return 0
}

func locations(t *testing.T, cases string, fixtureFields int, build func(args []string) fstest.MapFS) []location {
	t.Helper()
	var out []location
	for _, c := range casefile.Read(t, cases) {
		want := 1 + fixtureFields + 3
		if len(c) < want || (len(c)-want)%2 != 0 {
			t.Fatalf(errLocationShape, cases, c, len(c), want)
		}
		rest := c[1+fixtureFields:]
		var env map[string]string
		for i := 3; i < len(rest); i += 2 {
			if env == nil {
				env = map[string]string{}
			}
			env[rest[i]] = rest[i+1]
		}
		out = append(out, location{c[0], build(c[1 : 1+fixtureFields]), env, rest[0], source(t, rest[1]), rest[2]})
	}
	return out
}

func globalLocations(t *testing.T, cases string) []location {
	t.Helper()
	return locations(t, cases, 3, func(args []string) fstest.MapFS { return withGlobal(args[0], args[1], args[2]) })
}

func checkLocations(t *testing.T, cases []location) {
	t.Helper()
	for _, c := range cases {
		a := load(t, c.fsys, c.env)
		first, _ := firstOf(a, firstClass)
		if a.VendorDir() != abs(c.vendor) || a.Source() != c.source || first != abs(c.first) {
			t.Errorf(errLocation, c.name, a.VendorDir(), a.Source(), first)
		}
	}
}

func TestLocations(t *testing.T) {
	manifest := fixture(t, manifestFixture)
	psr4 := fixture(t, locationsPSR4Fixture)
	checkLocations(t, slices.Concat(
		locations(t, projectLocationCases, 1, func(args []string) fstest.MapFS {
			return fstest.MapFS{args[0]: file(manifest)}
		}),
		locations(t, manifestLocationCases, 1, func(args []string) fstest.MapFS {
			return fstest.MapFS{composer.ManifestFile: file(args[0])}
		}),
		locations(t, generatedLocationCases, 2, func(args []string) fstest.MapFS {
			return generatedFS(t, args[0], psr4, args[1])
		}),
		globalLocations(t, globalLocationCases),
	))
}

func withGlobal(config, global, project string) fstest.MapFS {
	return fstest.MapFS{composer.ManifestFile: file(project), config: file(global)}
}

func TestIncludePaths(t *testing.T) {
	want := lists(t, includePathCases)
	a := load(t, fstest.MapFS{composer.ManifestFile: file(includeManifest)}, nil)
	checkPaths(t, includeFromSources, a.IncludePaths(), want[includeFromSources])
	fsys := generatedFS(t, composer.VendorDir, fixture(t, returnArrayFixture), token.TextNone)
	fsys[generatedFile(composer.VendorDir, composer.IncludePathsFile)] = file(fixture(t, includePathsFixture))
	checkPaths(t, includeFromMaps, load(t, fsys, nil).IncludePaths(), want[includeFromMaps])
}

func firstOf(a *composer.Autoload, class string) (string, bool) {
	for c := range a.Candidates(class) {
		return c, true
	}
	return token.TextNone, false
}

func generatedFile(vendor, name string) string {
	return path.Join(vendor, composer.GeneratedDir, name)
}

func generatedFS(t *testing.T, vendor, psr4, manifest string) fstest.MapFS {
	t.Helper()
	if manifest == token.TextNone {
		manifest = emptyJSON
	}
	empty := fixture(t, emptyMapFixture)
	return fstest.MapFS{
		composer.ManifestFile:                        file(manifest),
		generatedFile(vendor, composer.PSR4File):     file(psr4),
		generatedFile(vendor, composer.PSR0File):     file(empty),
		generatedFile(vendor, composer.ClassMapFile): file(empty),
		generatedFile(vendor, composer.FilesFile):    file(empty),
		generatedFile(vendor, composer.RealFile):     file(fixture(t, realFixture)),
	}
}

func TestGenerated(t *testing.T) {
	fsys := generatedFS(t, composer.VendorDir, fixture(t, generatedPSR4Fixture), token.TextNone)
	fsys[generatedFile(composer.VendorDir, composer.PSR0File)] = file(fixture(t, generatedPSR0Fixture))
	fsys[generatedFile(composer.VendorDir, composer.ClassMapFile)] = file(fixture(t, generatedClassMapFixture))
	fsys[generatedFile(composer.VendorDir, composer.FilesFile)] = file(fixture(t, generatedFilesFixture))
	a := load(t, fsys, nil)
	checkCandidates(t, a, generatedCandidateCases)
	checkLists(t, a, generatedListCases)
	checkClasses(t, a, generatedClassCases)

	fsys[generatedFile(composer.VendorDir, composer.RealFile)] = file(fixture(t, authoritativeFixture))
	a = load(t, fsys, nil)
	if !a.Authoritative() {
		t.Error(errNotAuthor)
	}
	checkCandidates(t, a, authoritativeCandidateCases)
}

func TestLoadFails(t *testing.T) {
	broken := generatedFS(t, composer.VendorDir, fixture(t, returnIntFixture), token.TextNone)
	partial := generatedFS(t, composer.VendorDir, fixture(t, returnArrayFixture), token.TextNone)
	delete(partial, generatedFile(composer.VendorDir, composer.FilesFile))
	dynamic := generatedFS(t, composer.VendorDir, fixture(t, dynamicFixture), token.TextNone)
	globalConfig := path.Join(globalDir, composer.GlobalConfig)
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
		env  map[string]string
		want error
	}{
		{noManifest, fstest.MapFS{}, nil, fs.ErrNotExist},
		{missingOther, fstest.MapFS{composer.ManifestFile: file(emptyJSON)}, map[string]string{composer.ManifestEnv: otherManifest}, fs.ErrNotExist},
		{notAMap, broken, nil, composer.ErrFormat},
		{dynamicEntry, dynamic, nil, composer.ErrFormat},
		{partGenerated, partial, nil, fs.ErrNotExist},
	} {
		if _, err := composer.Load(host(c.fsys, c.env), projectDir); !errors.Is(err, c.want) {
			t.Errorf(errLoad, c.name, err, c.want)
		}
	}
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
		env  map[string]string
	}{
		{invalidJSONFor, fstest.MapFS{composer.ManifestFile: file(invalidJSON)}, nil},
		{badGlobal, withGlobal(globalConfig, invalidJSON, emptyJSON), map[string]string{composer.HomeEnv: globalDir}},
		{badPSR4For, fstest.MapFS{composer.ManifestFile: file(badPSR4)}, nil},
	} {
		if _, err := composer.Load(host(c.fsys, c.env), projectDir); err == nil {
			t.Errorf(errLoaded, c.name)
		}
	}
	if _, err := composer.Load(host(fstest.MapFS{composer.ManifestFile: file(emptyJSON)}, nil), filepath.Join(relativeDir, projectName)); err == nil {
		t.Error(errLoadedRel)
	}
}

func TestInstalled(t *testing.T) {
	installed := generatedFile(composer.VendorDir, composer.InstalledFile)
	for _, c := range casefile.Fixed(t, installedCases, 2) {
		name := c[0]
		h := host(fstest.MapFS{installed: file(fixture(t, c[1]))}, nil)
		got, err := composer.Installed(h.FS, abs(composer.VendorDir))
		if err != nil {
			t.Fatalf(errInstalled, name, err)
		}
		want := []composer.Package{{Name: packageA, Dir: abs(packageADir), Extra: []byte(packageAExtra)}, {Name: packageB, Dir: abs(packageBDir)}}
		if len(got) != len(want) || got[0].Name != want[0].Name || got[0].Dir != want[0].Dir || string(got[0].Extra) != string(want[0].Extra) || got[1].Dir != want[1].Dir {
			t.Errorf(errInstalledWant, name, got, want)
		}
	}
	if _, err := composer.Installed(host(fstest.MapFS{}, nil).FS, abs(composer.VendorDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf(errNoInstalled, err)
	}
	a := load(t, fstest.MapFS{composer.ManifestFile: file(extraManifest)}, nil)
	if string(a.Extra()) != extra {
		t.Errorf(errExtra, a.Extra())
	}
}

func addRule(a *composer.Autoload, rule []string, path func(string) string) error {
	if rule[0] == rulePSR4 {
		return a.AddPSR4(rule[1], path(rule[2]))
	}
	return a.AddClassMap(rule[1], path(rule[2]))
}

func TestAddedRules(t *testing.T) {
	a := load(t, fstest.MapFS{composer.ManifestFile: file(fixture(t, manifestFixture))}, nil)
	for _, c := range casefile.Fixed(t, addedRuleCases, 3) {
		if err := addRule(a, c, abs); err != nil {
			t.Fatalf(errAddRule, c, err)
		}
	}
	checkCandidates(t, a, addedCandidateCases)
	checkClasses(t, a, addedClassCases)
	for _, c := range casefile.Fixed(t, invalidRuleCases, 3) {
		if err := addRule(a, c, func(p string) string { return p }); !errors.Is(err, composer.ErrRule) {
			t.Errorf(errRuleAccepted, c, err, composer.ErrRule)
		}
	}
}
