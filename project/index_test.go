package project_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/caseversion"
	"github.com/stubbedev/php-parser-go/internal/hostfstest"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	testdata            = "testdata"
	projectName         = "proj/"
	appDir              = "app"
	appUpdateDir        = "app_update"
	withoutComposerDir  = "without_composer"
	vendorOutsideDir    = "vendor_outside"
	includesDir         = "includes"
	polyfillsDir        = "polyfills"
	wordpressDir        = "wordpress"
	drupalDir           = "drupal"
	drupalModules       = "drupal_modules.txt"
	drupalLookups       = "drupal_lookups.txt"
	wordpressLookups    = "wordpress_lookups.txt"
	wordpressLinks      = "wordpress_links.txt"
	orderSeparator      = ","
	appSourceCases      = "app_sources.txt"
	appLookupCases      = "app_lookups.txt"
	appLinkCases        = "app_links.txt"
	includesLinkCases   = "includes_links.txt"
	polyfillLookupCases = "polyfills_lookups.txt"

	nowhere        = "none"
	builtin        = "builtin"
	linkIncludes   = "includes"
	linkIncludedBy = "included-by"

	excludedDir     = "storage"
	userFile        = "src/User.php"
	helpersFile     = "helpers.php"
	incFile         = "lib/inc.php"
	oneFile         = "lib/one.php"
	twoFile         = "lib/two.php"
	userClass       = `App\User`
	otherClass      = `App\Other`
	dupClass        = "Dup"
	dupFolded       = "dup"
	userAliasFolded = "useralias"
	helperFunction  = "helper"
	helper2Function = "helper2"
	afterRemove     = "after remove"
	afterUpdate     = "after update"
	includedByAfter = "included by after update"

	classA        = "A"
	classB        = "B"
	aFile         = "a.php"
	goneFile      = "gone.php"
	vendorBFile   = "vendor/b.php"
	vendorApp     = projectName + "app.php"
	vendorThing   = "shared/vendor/acme/src/Thing.php"
	thingClass    = `Acme\Thing`
	absPath       = "ABSPATH"
	loopConstant  = `N\LOOP`
	longSegment   = `Segment\`
	longSegments  = 40
	longPrefix    = `<?php namespace `
	longSuffix    = `Last; class Long {} const VALUE = 1;`
	longFile      = "long.php"
	longClass     = `Last\Long`
	longConstant  = `last\VALUE`
	errLoad       = "loading %s: %v"
	errSources    = "sources %q, indexed %d"
	errLookup     = "%s: %s, want %s"
	errAutoload   = "autoload file of App\\User: %q %t"
	errNoAutoload = "autoload file of App\\Other: %q"
	errDups       = "%d declarations of Dup"
	errAliases    = "%d aliases named UserAlias"
	errPaths      = "%s: %q, want %q"
	errSourcesOf  = "sources %q"
	errComposer   = "autoload file without Composer"
	errUnreadable = "error %v, A in %s"
	errSourcesNot = "sources %q, want %q"
	errThing      = "Acme\\Thing in %q"
	errAbsPath    = "ABSPATH = %q, %t"
	errCycle      = "a cycle of constants gives %q"
	errPolyfill   = "PHP %s: %s in %q, want %q"
	errLongName   = "a %d-byte class or constant name was not found"
	errChosen     = "%s first: %s in %s, want %s"
	errRegistered = "%s registered %t: in %s, want %s"
	errOutlived   = "a long name outlived its file"
)

func noEnv(string) (string, bool) { return token.TextNone, false }

var projectDir = hostfstest.Path(projectName)

type lookup func(*project.Index, string) (string, bool)

func class(x *project.Index, name string) (string, bool) {
	d, ok := x.Class(name)
	return d.Path, ok
}

func function(x *project.Index, name string) (string, bool) {
	d, ok := x.Function(name)
	return d.Path, ok
}

func constant(x *project.Index, name string) (string, bool) {
	d, ok := x.Constant(name)
	return d.Path, ok
}

var lookups = map[string]lookup{token.TextClass: class, token.TextFunction: function, token.TextConst: constant}

var links = map[string]func(*project.Index, string) []string{
	linkIncludes:   (*project.Index).Includes,
	linkIncludedBy: (*project.Index).IncludedBy,
}

func load(tb testing.TB, dir string) fstest.MapFS {
	tb.Helper()
	root := os.DirFS(filepath.Join(testdata, dir))
	files := fstest.MapFS{}
	err := fs.WalkDir(root, token.TextCurrentDir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		files[name] = &fstest.MapFile{Data: data}
		return nil
	})
	if err != nil {
		tb.Fatalf(errLoad, dir, err)
	}
	return files
}

func rooted(fsys fstest.MapFS) fstest.MapFS {
	files := make(map[string]*fstest.MapFile, len(fsys))
	for name, f := range fsys {
		files[projectName+name] = f
	}
	return hostfstest.FS(files)
}

func abs(paths ...string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = hostfstest.Path(projectName + p)
	}
	return out
}

func index(t *testing.T, version token.Version, dir string, excludes []string) (*project.Index, []string) {
	t.Helper()
	x, _, files := indexAutoloaded(t, version, dir, excludes)
	return x, files
}

func indexAutoloaded(t *testing.T, version token.Version, dir string, excludes []string) (*project.Index, *composer.Autoload, []string) {
	t.Helper()
	root := rooted(load(t, dir))
	a, err := composer.Load(composer.Host{FS: root, LookupEnv: noEnv}, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	files, err := project.Workspace{FS: root, Dir: projectDir, Autoload: a, Excludes: excludes}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	x := project.New(a, version)
	if err := x.Parse(root, files); err != nil {
		t.Fatal(err)
	}
	return x, a, files
}

func pathOf(path string, ok bool) string {
	if !ok {
		return nowhere
	}
	return filepath.ToSlash(strings.TrimPrefix(path, projectDir+string(filepath.Separator)))
}

func checkPaths(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf(errPaths, what, got, want)
	}
}

func checkLinks(t *testing.T, x *project.Index, cases string) {
	t.Helper()
	for _, c := range casefile.Read(t, cases) {
		checkPaths(t, c[0], links[c[1]](x, abs(c[2])[0]), abs(c[3:]...))
	}
}

func TestIndex(t *testing.T) {
	x, files := index(t, token.Latest, appDir, []string{excludedDir})
	wantFiles := casefile.Strings(t, appSourceCases)
	if !slices.Equal(files, abs(wantFiles...)) || x.Len() != len(wantFiles) {
		t.Errorf(errSources, files, x.Len())
	}
	for _, c := range casefile.Fixed(t, appLookupCases, 4) {
		what, find, name, want := c[0], lookups[c[1]], c[2], c[3]
		if got := pathOf(find(x, name)); got != want {
			t.Errorf(errLookup, what, got, want)
		}
	}
	if got, ok := x.AutoloadFile(userClass); !ok || got != abs(userFile)[0] {
		t.Errorf(errAutoload, got, ok)
	}
	if got, ok := x.AutoloadFile(otherClass); ok {
		t.Errorf(errNoAutoload, got)
	}
	if n := len(x.Classes(dupFolded)); n != 2 {
		t.Errorf(errDups, n)
	}
	if n := len(x.Aliases(userAliasFolded)); n != 1 {
		t.Errorf(errAliases, n)
	}
	checkLinks(t, x, appLinkCases)

	x.Remove(abs(twoFile)[0])
	checkPaths(t, afterRemove, []string{pathOf(class(x, dupClass))}, []string{oneFile})
	if err := x.Parse(rooted(load(t, appUpdateDir)), abs(helpersFile)); err != nil {
		t.Fatal(err)
	}
	checkPaths(t, afterUpdate, []string{pathOf(function(x, helperFunction)), pathOf(function(x, helper2Function))}, []string{nowhere, helpersFile})
	checkPaths(t, includedByAfter, x.IncludedBy(abs(incFile)[0]), nil)
}

func TestWithoutComposer(t *testing.T) {
	fsys := rooted(load(t, withoutComposerDir))
	files, err := project.Workspace{FS: fsys, Dir: projectDir}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	x := project.New(nil, token.Latest)
	if err := x.Parse(fsys, files); err != nil {
		t.Fatal(err)
	}
	if pathOf(class(x, classB)) != vendorBFile {
		t.Errorf(errSourcesOf, files)
	}
	if _, ok := x.AutoloadFile(classA); ok {
		t.Error(errComposer)
	}
}

func TestParseReportsUnreadableFiles(t *testing.T) {
	x := project.New(nil, token.Latest)
	err := x.Parse(rooted(load(t, withoutComposerDir)), abs(aFile, goneFile))
	if err == nil || pathOf(class(x, classA)) != aFile {
		t.Errorf(errUnreadable, err, pathOf(class(x, classA)))
	}
}

func TestVendorOutsideTheProject(t *testing.T) {
	fsys := hostfstest.FS(load(t, vendorOutsideDir))
	a, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	files, err := project.Workspace{FS: fsys, Dir: projectDir, Autoload: a}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{hostfstest.Path(vendorApp), hostfstest.Path(vendorThing)}
	if !slices.Equal(files, want) {
		t.Errorf(errSourcesNot, files, want)
	}
	x := project.New(a, token.Latest)
	if err := x.Parse(fsys, files); err != nil {
		t.Fatal(err)
	}
	if d, ok := x.Class(thingClass); !ok || d.Path != want[1] {
		t.Errorf(errThing, d.Path)
	}
}

func TestIncludesThroughConstants(t *testing.T) {
	x, _ := index(t, token.Latest, includesDir, nil)
	if v, ok := x.ConstantValue(absPath); !ok || v != projectDir+string(filepath.Separator) {
		t.Errorf(errAbsPath, v, ok)
	}
	if v, ok := x.ConstantValue(loopConstant); ok {
		t.Errorf(errCycle, v)
	}
	checkLinks(t, x, includesLinkCases)
}

func TestBuiltinsWinOverPolyfills(t *testing.T) {
	for _, c := range casefile.Fixed(t, polyfillLookupCases, 4) {
		version, find, name, want := caseversion.Read(t, c[0]), lookups[c[1]], c[2], builtins.Path
		if c[3] != builtin {
			want = abs(c[3])[0]
		}
		x, _ := index(t, version, polyfillsDir, nil)
		if got, ok := find(x, name); !ok || got != want {
			t.Errorf(errPolyfill, version, name, got, want)
		}
	}
}

func TestLongNamesFoldLikeShortOnes(t *testing.T) {
	namespace := strings.Repeat(longSegment, longSegments)
	fsys := rooted(fstest.MapFS{longFile: {Data: []byte(longPrefix + namespace + longSuffix)}})
	x := project.New(nil, token.Latest)
	if err := x.Parse(fsys, abs(longFile)); err != nil {
		t.Fatal(err)
	}
	long := namespace + longClass
	folded := strings.ToLower(namespace) + longConstant
	if pathOf(class(x, strings.ToUpper(long))) != longFile || pathOf(constant(x, folded)) != longFile {
		t.Errorf(errLongName, len(long))
	}
	x.Remove(abs(longFile)[0])
	if pathOf(class(x, long)) != nowhere || pathOf(constant(x, folded)) != nowhere {
		t.Error(errOutlived)
	}
}

func loadOrder(field string) []string {
	if field == nowhere {
		return nil
	}
	return abs(strings.Split(field, orderSeparator)...)
}

func TestConstantsFromWhatRunsFirst(t *testing.T) {
	x, _ := index(t, token.Latest, wordpressDir, nil)
	checkLinks(t, x, wordpressLinks)
	if v, ok := x.ConstantValue(absPath); !ok || v != projectDir+string(filepath.Separator) {
		t.Errorf(errAbsPath, v, ok)
	}
	for _, c := range casefile.Fixed(t, wordpressLookups, 3) {
		x.SetLoadOrder(loadOrder(c[0]))
		if got := pathOf(constant(x, c[1])); got != c[2] {
			t.Errorf(errChosen, c[0], c[1], got, c[2])
		}
		checkLinks(t, x, wordpressLinks)
	}
}

func TestClassesFromRulesAddedAtRunTime(t *testing.T) {
	x, a, _ := indexAutoloaded(t, token.Latest, drupalDir, nil)
	lookups := casefile.Fixed(t, drupalLookups, 3)
	check := func(registered bool, want func([]string) string) {
		t.Helper()
		for _, c := range lookups {
			if got := pathOf(class(x, c[0])); got != want(c) {
				t.Errorf(errRegistered, c[0], registered, got, want(c))
			}
		}
	}
	check(false, func(c []string) string { return c[1] })
	for _, c := range casefile.Fixed(t, drupalModules, 2) {
		if err := a.AddPSR4(c[0], abs(c[1])...); err != nil {
			t.Fatal(err)
		}
	}
	check(true, func(c []string) string { return c[2] })
}
