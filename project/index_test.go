package project_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func noEnv(string) (string, bool) { return "", false }

const projectDir = "/proj"

func rooted(fsys fstest.MapFS) fstest.MapFS {
	out := fstest.MapFS{}
	for name, f := range fsys {
		out[projectDir[1:]+"/"+name] = f
	}
	return out
}

func abs(paths ...string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = projectDir + "/" + p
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

func index(t *testing.T, fsys fstest.MapFS, excludes []string) (*project.Index, []string) {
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
	x := project.New(a)
	if err := x.Parse(root, files, token.Latest); err != nil {
		t.Fatal(err)
	}
	return x, files
}

func pathOf[S any](d project.Decl[S], ok bool) string {
	if !ok {
		return "none"
	}
	return strings.TrimPrefix(d.Path, projectDir+"/")
}

func TestIndex(t *testing.T) {
	x, files := index(t, app, []string{"storage"})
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
	if err := x.Parse(changed, abs("helpers.php"), token.Latest); err != nil {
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
	x := project.New(nil)
	if err := x.Parse(fsys, files, token.Latest); err != nil {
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
	x := project.New(nil)
	err := x.Parse(rooted(fstest.MapFS{"a.php": file(`<?php class A {}`)}), abs("a.php", "gone.php"), token.Latest)
	if err == nil || pathOf(x.Class("A")) != "a.php" {
		t.Errorf("error %v, A in %s", err, pathOf(x.Class("A")))
	}
}

func TestVendorOutsideTheProject(t *testing.T) {
	const prologue = "<?php $vendorDir = dirname(__DIR__); return array("
	fsys := fstest.MapFS{
		"proj/composer.json": file(`{"config": {"vendor-dir": "../shared/vendor"}}`),
		"proj/app.php":       file(`<?php new Acme\Thing;`),
		"shared/vendor/composer/autoload_psr4.php":       file(prologue + `'Acme\\' => array($vendorDir . '/acme/src'));`),
		"shared/vendor/composer/autoload_namespaces.php": file(prologue + ");"),
		"shared/vendor/composer/autoload_classmap.php":   file(prologue + ");"),
		"shared/vendor/composer/autoload_files.php":      file(prologue + ");"),
		"shared/vendor/composer/autoload_real.php":       file("<?php"),
		"shared/vendor/acme/src/Thing.php":               file(`<?php namespace Acme; class Thing {}`),
		"shared/vendor/acme/tests/ThingTest.php":         file(`<?php class ThingTest {}`),
	}
	a, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	files, err := project.Workspace{FS: fsys, Dir: projectDir, Autoload: a}.Sources()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/proj/app.php", "/shared/vendor/acme/src/Thing.php"}
	if !slices.Equal(files, want) {
		t.Errorf("sources %q, want %q", files, want)
	}
	x := project.New(a)
	if err := x.Parse(fsys, files, token.Latest); err != nil {
		t.Fatal(err)
	}
	if d, ok := x.Class(`Acme\Thing`); !ok || d.Path != want[1] {
		t.Errorf("Acme\\Thing in %q", d.Path)
	}
}

func TestIncludesThroughConstants(t *testing.T) {
	x, _ := index(t, fstest.MapFS{
		"composer.json":                     file(`{"include-path": ["lib/pear"]}`),
		"wp-config.php":                     file(`<?php define('ABSPATH', __DIR__ . '/'); require_once ABSPATH . 'wp-settings.php';`),
		"wp-settings.php":                   file(`<?php define('WPINC', 'wp-includes'); require ABSPATH . WPINC . '/load.php'; require_once './relative.php'; require 'from-include-path.php'; require LOOP . '/x.php';`),
		"wp-includes/load.php":              file(`<?php function wp_load() {}`),
		"relative.php":                      file(`<?php`),
		"lib/pear/from-include-path.php":    file(`<?php`),
		"loop.php":                          file(`<?php namespace N; const LOOP = \LOOP2; define('LOOP2', LOOP . 'x');`),
		"wp-content/plugins/p/plugin.php":   file(`<?php require_once ABSPATH . WPINC . '/load.php'; include './relative.php';`),
		"wp-content/plugins/p/relative.php": file(`<?php`),
	}, nil)
	check := func(what string, got, want []string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	if v, ok := x.ConstantValue("ABSPATH"); !ok || v != projectDir+"/" {
		t.Errorf("ABSPATH = %q, %t", v, ok)
	}
	if v, ok := x.ConstantValue(`N\LOOP`); ok {
		t.Errorf("a cycle of constants gives %q", v)
	}
	check("config", x.Includes(abs("wp-config.php")[0]), abs("wp-settings.php"))
	check("settings", x.Includes(abs("wp-settings.php")[0]), abs("wp-includes/load.php", "relative.php", "lib/pear/from-include-path.php"))
	check("plugin", x.Includes(abs("wp-content/plugins/p/plugin.php")[0]), abs("wp-includes/load.php", "wp-content/plugins/p/relative.php"))
	check("load included by", x.IncludedBy(abs("wp-includes/load.php")[0]), abs("wp-content/plugins/p/plugin.php", "wp-settings.php"))
}

func TestBuiltinsWinOverPolyfills(t *testing.T) {
	x, _ := index(t, fstest.MapFS{
		"composer.json":           file(`{"autoload": {"classmap": ["polyfill"], "files": ["polyfill/functions.php"]}}`),
		"polyfill/Stringable.php": file(`<?php interface Stringable {}`),
		"polyfill/functions.php":  file(`<?php function str_contains($h, $n) {} const PHP_EOL = "\n"; function app_helper() {}`),
	}, nil)
	for _, c := range []struct {
		what string
		got  func() (string, bool)
		want string
	}{
		{"class", func() (string, bool) { d, ok := x.Class("Stringable"); return d.Path, ok }, builtins.Path},
		{"function", func() (string, bool) { d, ok := x.Function(`\STR_CONTAINS`); return d.Path, ok }, builtins.Path},
		{"constant", func() (string, bool) { d, ok := x.Constant("PHP_EOL"); return d.Path, ok }, builtins.Path},
		{"user function", func() (string, bool) { d, ok := x.Function("app_helper"); return d.Path, ok }, abs("polyfill/functions.php")[0]},
	} {
		if got, ok := c.got(); !ok || got != c.want {
			t.Errorf("%s in %q, want %q", c.what, got, c.want)
		}
	}
}
