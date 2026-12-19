package project_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/internal/hostfstest"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func noEnv(string) (string, bool) { return "", false }

const projectName = "proj/"

var projectDir = hostfstest.Path(projectName)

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

var app = fstest.MapFS{
	"composer.json":            file(`{"autoload": {"psr-4": {"App\\": "src/"}, "files": ["polyfill.php", "helpers.php"]}}`),
	"src/User.php":             file(`<?php namespace App; class User {}`),
	"src/Misplaced.php":        file(`<?php namespace App; class Other {}`),
	"lib/one.php":              file(`<?php class Dup {}`),
	"lib/two.php":              file(`<?php class Dup {}`),
	"lib/conditional.php":      file(`<?php if (PHP_VERSION_ID > 80000) { class Cond {} } else { class Cond {} }`),
	"polyfill.php":             file(`<?php if (!function_exists('str_x')) { function str_x() {} } const POLY = 1;`),
	"stubs.php":                file(`<?php function str_x() {}`),
	"helpers.php":              file(`<?php function helper() {} require_once __DIR__ . '/lib/inc.php'; define('App\Version', 1);`),
	"lib/inc.php":              file(`<?php require 'sibling.php'; require './cwd.php'; require $x; require 'missing.php'; function inc() {}`),
	"lib/sibling.php":          file(`<?php`),
	"aliases.php":              file(`<?php class_alias(\App\User::class, 'UserAlias'); class_alias('UserAlias', 'UserAlias2'); class_alias('Loop1', 'Loop2'); class_alias('Loop2', 'Loop1');`),
	"vendor/acme/pkg/Pkg.php":  file(`<?php class Pkg {}`),
	"storage/cache/cached.php": file(`<?php class Cached {}`),
	"notes.txt":                file(`not php`),
}

func index(t *testing.T, version token.Version, fsys fstest.MapFS, excludes []string) (*project.Index, []string) {
	t.Helper()
	root := rooted(fsys)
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
	return x, files
}

func pathOf[S any](d project.Decl[S], ok bool) string {
	if !ok {
		return "none"
	}
	return filepath.ToSlash(strings.TrimPrefix(d.Path, projectDir+string(filepath.Separator)))
}

func TestIndex(t *testing.T) {
	x, files := index(t, token.Latest, app, []string{"storage"})
	wantFiles := []string{
		"aliases.php", "helpers.php", "lib/conditional.php", "lib/inc.php", "lib/one.php", "lib/sibling.php",
		"lib/two.php", "polyfill.php", "src/Misplaced.php", "src/User.php", "stubs.php",
	}
	if !slices.Equal(files, abs(wantFiles...)) || x.Len() != len(wantFiles) {
		t.Errorf("sources %q, indexed %d", files, x.Len())
	}
	for _, c := range []struct {
		what, got, want string
	}{
		{"class", pathOf(x.Class(`App\User`)), "src/User.php"},
		{"class folded", pathOf(x.Class(`\app\USER`)), "src/User.php"},
		{"misplaced class", pathOf(x.Class(`App\Other`)), "src/Misplaced.php"},
		{"duplicate class", pathOf(x.Class("Dup")), "none"},
		{"conditional class", pathOf(x.Class("Cond")), "lib/conditional.php"},
		{"alias", pathOf(x.Class("UserAlias")), "src/User.php"},
		{"alias of alias", pathOf(x.Class("UserAlias2")), "src/User.php"},
		{"alias cycle", pathOf(x.Class("Loop1")), "none"},
		{"missing class", pathOf(x.Class("Nope")), "none"},
		{"excluded class", pathOf(x.Class("Cached")), "none"},
		{"vendor outside the autoloader", pathOf(x.Class("Pkg")), "none"},
		{"polyfilled function", pathOf(x.Function("str_x")), "polyfill.php"},
		{"function", pathOf(x.Function(`\helper`)), "helpers.php"},
		{"included function", pathOf(x.Function("INC")), "lib/inc.php"},
		{"defined constant", pathOf(x.Constant(`App\Version`)), "helpers.php"},
		{"constant namespace folds", pathOf(x.Constant(`app\Version`)), "helpers.php"},
		{"constant name does not", pathOf(x.Constant(`App\VERSION`)), "none"},
		{"global constant", pathOf(x.Constant("POLY")), "polyfill.php"},
	} {
		if c.got != c.want {
			t.Errorf("%s: %s, want %s", c.what, c.got, c.want)
		}
	}
	if got, ok := x.AutoloadFile(`App\User`); !ok || got != abs("src/User.php")[0] {
		t.Errorf("autoload file of App\\User: %q %t", got, ok)
	}
	if got, ok := x.AutoloadFile(`App\Other`); ok {
		t.Errorf("autoload file of App\\Other: %q", got)
	}
	if n := len(x.Classes("dup")); n != 2 {
		t.Errorf("%d declarations of Dup", n)
	}
	if n := len(x.Aliases("useralias")); n != 1 {
		t.Errorf("%d aliases named UserAlias", n)
	}
	check := func(what string, got, want []string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	check("includes of helpers", x.Includes(abs("helpers.php")[0]), abs("lib/inc.php"))
	check("includes of inc", x.Includes(abs("lib/inc.php")[0]), abs("lib/sibling.php"))
	check("included by", x.IncludedBy(abs("lib/inc.php")[0]), abs("helpers.php"))

	x.Remove(abs("lib/two.php")[0])
	check("after remove", []string{pathOf(x.Class("Dup"))}, []string{"lib/one.php"})
	changed := rooted(fstest.MapFS{"helpers.php": file(`<?php function helper2() {}`)})
	if err := x.Parse(changed, abs("helpers.php")); err != nil {
		t.Fatal(err)
	}
	check("after update", []string{pathOf(x.Function("helper")), pathOf(x.Function("helper2"))}, []string{"none", "helpers.php"})
	check("included by after update", x.IncludedBy(abs("lib/inc.php")[0]), nil)
}

func TestWithoutComposer(t *testing.T) {
	fsys := rooted(fstest.MapFS{"a.php": file(`<?php class A {}`), "vendor/b.php": file(`<?php class B {}`)})
	files, err := project.Workspace{FS: fsys, Dir: projectDir}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	x := project.New(nil, token.Latest)
	if err := x.Parse(fsys, files); err != nil {
		t.Fatal(err)
	}
	if pathOf(x.Class("B")) != "vendor/b.php" {
		t.Errorf("sources %q", files)
	}
	if _, ok := x.AutoloadFile("A"); ok {
		t.Error("autoload file without Composer")
	}
}

func TestParseReportsUnreadableFiles(t *testing.T) {
	x := project.New(nil, token.Latest)
	err := x.Parse(rooted(fstest.MapFS{"a.php": file(`<?php class A {}`)}), abs("a.php", "gone.php"))
	if err == nil || pathOf(x.Class("A")) != "a.php" {
		t.Errorf("error %v, A in %s", err, pathOf(x.Class("A")))
	}
}

func TestVendorOutsideTheProject(t *testing.T) {
	const prologue = "<?php $vendorDir = dirname(__DIR__); return array("
	fsys := hostfstest.FS(map[string]*fstest.MapFile{
		"proj/composer.json": file(`{"config": {"vendor-dir": "../shared/vendor"}}`),
		"proj/app.php":       file(`<?php new Acme\Thing;`),
		"shared/vendor/composer/autoload_psr4.php":       file(prologue + `'Acme\\' => array($vendorDir . '/acme/src'));`),
		"shared/vendor/composer/autoload_namespaces.php": file(prologue + ");"),
		"shared/vendor/composer/autoload_classmap.php":   file(prologue + ");"),
		"shared/vendor/composer/autoload_files.php":      file(prologue + ");"),
		"shared/vendor/composer/autoload_real.php":       file("<?php"),
		"shared/vendor/acme/src/Thing.php":               file(`<?php namespace Acme; class Thing {}`),
		"shared/vendor/acme/tests/ThingTest.php":         file(`<?php class ThingTest {}`),
	})
	a, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	files, err := project.Workspace{FS: fsys, Dir: projectDir, Autoload: a}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{hostfstest.Path("proj/app.php"), hostfstest.Path("shared/vendor/acme/src/Thing.php")}
	if !slices.Equal(files, want) {
		t.Errorf("sources %q, want %q", files, want)
	}
	x := project.New(a, token.Latest)
	if err := x.Parse(fsys, files); err != nil {
		t.Fatal(err)
	}
	if d, ok := x.Class(`Acme\Thing`); !ok || d.Path != want[1] {
		t.Errorf("Acme\\Thing in %q", d.Path)
	}
}

func TestIncludesThroughConstants(t *testing.T) {
	x, _ := index(t, token.Latest, fstest.MapFS{
		"composer.json":                     file(`{"include-path": ["lib/pear"]}`),
		"wp-config.php":                     file(`<?php define('ABSPATH', __DIR__ . '/'); require_once ABSPATH . 'wp-settings.php';`),
		"wp-settings.php":                   file(`<?php define('WPINC', 'wp-includes'); require ABSPATH . WPINC . '/load.php'; require_once './relative.php'; require 'from-include-path.php'; require LOOP . '/x.php';`),
		"wp-includes/load.php":              file(`<?php function wp_load() {}`),
		"relative.php":                      file(`<?php`),
		"lib/pear/from-include-path.php":    file(`<?php`),
		"loop.php":                          file(`<?php namespace N; const LOOP = \LOOP2; define('LOOP2', LOOP . 'x');`),
		"wp-content/plugins/p/plugin.php":   file(`<?php require_once ABSPATH . WPINC . '/load.php'; include './relative.php';`),
		"wp-content/plugins/p/relative.php": file(`<?php`),
		"bin/console.php":                   file(`<?php require './config/console.php'; require './bin/helper.php';`),
		"bin/helper.php":                    file(`<?php`),
		"config/console.php":                file(`<?php`),
	}, nil)
	check := func(what string, got, want []string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	if v, ok := x.ConstantValue("ABSPATH"); !ok || v != projectDir+string(filepath.Separator) {
		t.Errorf("ABSPATH = %q, %t", v, ok)
	}
	if v, ok := x.ConstantValue(`N\LOOP`); ok {
		t.Errorf("a cycle of constants gives %q", v)
	}
	check("config", x.Includes(abs("wp-config.php")[0]), abs("wp-settings.php"))
	check("settings", x.Includes(abs("wp-settings.php")[0]), abs("wp-includes/load.php", "relative.php", "lib/pear/from-include-path.php"))
	check("plugin", x.Includes(abs("wp-content/plugins/p/plugin.php")[0]), abs("wp-includes/load.php", "wp-content/plugins/p/relative.php"))
	check("run from the project root", x.Includes(abs("bin/console.php")[0]), abs("config/console.php", "bin/helper.php"))
	check("load included by", x.IncludedBy(abs("wp-includes/load.php")[0]), abs("wp-content/plugins/p/plugin.php", "wp-settings.php"))
}

func TestBuiltinsWinOverPolyfills(t *testing.T) {
	polyfills := fstest.MapFS{
		"composer.json":           file(`{"autoload": {"classmap": ["polyfill"], "files": ["polyfill/functions.php"]}}`),
		"polyfill/Stringable.php": file(`<?php interface Stringable {}`),
		"polyfill/functions.php":  file(`<?php function str_contains($h, $n) {} const PHP_EOL = "\n"; function app_helper() {}`),
	}
	polyfill := abs("polyfill/functions.php")[0]
	class := func(x *project.Index, name string) (string, bool) { d, ok := x.Class(name); return d.Path, ok }
	function := func(x *project.Index, name string) (string, bool) { d, ok := x.Function(name); return d.Path, ok }
	constant := func(x *project.Index, name string) (string, bool) { d, ok := x.Constant(name); return d.Path, ok }
	for _, c := range []struct {
		version token.Version
		find    func(*project.Index, string) (string, bool)
		name    string
		want    string
	}{
		{token.Latest, class, "Stringable", builtins.Path},
		{token.PHP74, class, "Stringable", abs("polyfill/Stringable.php")[0]},
		{token.Latest, function, `\STR_CONTAINS`, builtins.Path},
		{token.PHP74, function, "str_contains", polyfill},
		{token.PHP74, constant, "PHP_EOL", builtins.Path},
		{token.Latest, function, "app_helper", polyfill},
	} {
		x, _ := index(t, c.version, polyfills, nil)
		if got, ok := c.find(x, c.name); !ok || got != c.want {
			t.Errorf("PHP %s: %s in %q, want %q", c.version, c.name, got, c.want)
		}
	}
}

func TestLongNamesFoldLikeShortOnes(t *testing.T) {
	namespace := strings.Repeat(`Segment\`, 40)
	fsys := rooted(fstest.MapFS{"long.php": file(`<?php namespace ` + namespace + `Last; class Long {} const VALUE = 1;`)})
	x := project.New(nil, token.Latest)
	if err := x.Parse(fsys, abs("long.php")); err != nil {
		t.Fatal(err)
	}
	class := namespace + `Last\Long`
	constant := strings.ToLower(namespace) + `last\VALUE`
	if pathOf(x.Class(strings.ToUpper(class))) != "long.php" || pathOf(x.Constant(constant)) != "long.php" {
		t.Errorf("a %d-byte class or constant name was not found", len(class))
	}
	x.Remove(abs("long.php")[0])
	if pathOf(x.Class(class)) != "none" || pathOf(x.Constant(constant)) != "none" {
		t.Error("a long name outlived its file")
	}
}
