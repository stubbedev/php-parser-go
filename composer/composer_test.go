package composer_test

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/composer"
)

func env(vars map[string]string) composer.Env {
	return func(name string) (string, bool) {
		v, ok := vars[name]
		return v, ok
	}
}

var noEnv = env(nil)

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func load(t *testing.T, fsys fs.FS, e composer.Env) *composer.Autoload {
	t.Helper()
	a, err := composer.Load(fsys, e)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func check(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) && (len(got) > 0 || len(want) > 0) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

const manifest = `{
	"autoload": {
		"psr-4": {"App\\": "src/", "App\\Http\\": ["http/", "src/Http"], "": "fallback/"},
		"psr-0": {"Legacy_": "lib/", "Old\\": "old/"},
		"classmap": ["database/", "Kernel.php"],
		"files": ["helpers.php"]
	},
	"autoload-dev": {
		"psr-4": {"App\\Tests\\": "tests/"},
		"files": ["tests/helpers.php"]
	}
}`

func TestManifest(t *testing.T) {
	a := load(t, fstest.MapFS{"composer.json": file(manifest)}, noEnv)
	if a.Source() != composer.Manifest || a.VendorDir() != "vendor" || a.Authoritative() {
		t.Errorf("source %s, vendor %s, authoritative %t", a.Source(), a.VendorDir(), a.Authoritative())
	}
	for class, want := range map[string][]string{
		`App\Http\Kernel`:     {"http/Kernel.php", "src/Http/Kernel.php", "src/Http/Kernel.php", `fallback/App/Http/Kernel.php`},
		`App\Tests\UserTest`:  {"tests/UserTest.php", "src/Tests/UserTest.php", "fallback/App/Tests/UserTest.php"},
		`Legacy_Foo_Bar`:      {"fallback/Legacy_Foo_Bar.php", "lib/Legacy/Foo/Bar.php"},
		`Old\Name_Space\A_B`:  {`fallback/Old/Name_Space/A_B.php`, "old/Old/Name_Space/A/B.php"},
		`Other\Thing`:         {"fallback/Other/Thing.php"},
		`NoNamespace`:         {"fallback/NoNamespace.php"},
		`App\Models\User`:     {"src/Models/User.php", "fallback/App/Models/User.php"},
		`App\Http\Sub\Action`: {"http/Sub/Action.php", "src/Http/Sub/Action.php", "src/Http/Sub/Action.php", "fallback/App/Http/Sub/Action.php"},
	} {
		check(t, class, slices.Collect(a.Candidates(class)), want)
	}
	check(t, "files", a.Files(), []string{"helpers.php", "tests/helpers.php"})
	check(t, "roots", a.Roots(), []string{"Kernel.php", "database", "fallback", "helpers.php", "http", "lib", "old", "src", "tests"})
	for file, want := range map[string][]string{
		"src/Http/Kernel.php":    {`App\Http\Kernel`},
		"http/Kernel.php":        {`App\Http\Kernel`},
		"src/my-file.php":        nil,
		"src/Models/User.txt":    nil,
		"tests/UserTest.php":     {`App\Tests\UserTest`},
		"lib/Legacy/Foo/Bar.php": {`Legacy_Foo_Bar`},
		"old/Old/A/B.php":        {`Old\A\B`, `Old\A_B`},
		"fallback/X/Y.php":       {`X\Y`},
	} {
		check(t, file, a.ClassesAt(file), want)
	}
}

func TestLocations(t *testing.T) {
	const generatedPSR4 = "<?php\n$vendorDir = dirname(__DIR__);\n$baseDir = dirname($vendorDir);\nreturn array('App\\\\' => array($baseDir . '/src'));\n"
	for _, c := range []struct {
		name   string
		fsys   fstest.MapFS
		env    map[string]string
		vendor string
		source composer.Source
		first  string
	}{
		{"default", fstest.MapFS{"composer.json": file(manifest)}, nil, "vendor", composer.Manifest, "src/A.php"},
		{"config", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "lib/deps/"}}`)}, nil, "lib/deps", composer.Manifest, ""},
		{"env vendor", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "deps"}}`)}, map[string]string{"COMPOSER_VENDOR_DIR": "other"}, "other", composer.Manifest, ""},
		{"env manifest", fstest.MapFS{"sub/app.json": file(manifest)}, map[string]string{"COMPOSER": "sub/app.json"}, "sub/vendor", composer.Manifest, "sub/src/A.php"},
		{"generated", generatedFS("vendor", generatedPSR4, ""), nil, "vendor", composer.Generated, "src/A.php"},
		{"generated elsewhere", generatedFS("lib/deps", generatedPSR4, `{"config": {"vendor-dir": "lib/deps"}}`), nil, "lib/deps", composer.Generated, "lib/src/A.php"},
	} {
		a := load(t, c.fsys, env(c.env))
		first, _ := firstOf(a, `App\A`)
		if a.VendorDir() != c.vendor || a.Source() != c.source || first != c.first {
			t.Errorf("%s: vendor %s, source %s, first %q", c.name, a.VendorDir(), a.Source(), first)
		}
	}
}

func firstOf(a *composer.Autoload, class string) (string, bool) {
	for c := range a.Candidates(class) {
		return c, true
	}
	return "", false
}

func generatedFS(vendor, psr4, manifest string) fstest.MapFS {
	if manifest == "" {
		manifest = "{}"
	}
	const empty = "<?php\n$vendorDir = dirname(__DIR__);\n$baseDir = dirname($vendorDir);\nreturn array();\n"
	dir := vendor + "/composer/"
	return fstest.MapFS{
		"composer.json":                 file(manifest),
		dir + "autoload_psr4.php":       file(psr4),
		dir + "autoload_namespaces.php": file(empty),
		dir + "autoload_classmap.php":   file(empty),
		dir + "autoload_files.php":      file(empty),
		dir + "autoload_real.php":       file("<?php class Init { static function getLoader() {} }"),
	}
}

func TestGenerated(t *testing.T) {
	const prologue = "<?php\n\n// @generated by Composer\n\n$vendorDir = dirname(__DIR__);\n$baseDir = dirname($vendorDir);\n\nreturn array(\n"
	fsys := generatedFS("vendor", prologue+`    'App\\' => array($baseDir . '/app', $vendorDir . '/acme/app/src'),
    'Acme\\' => array($vendorDir . '/acme/lib/src'),
    '' => array($baseDir . '/fallback'),
);`, "")
	fsys["vendor/composer/autoload_namespaces.php"] = file(prologue + `    'Twig_' => array($vendorDir . '/twig/twig/lib'),
);`)
	fsys["vendor/composer/autoload_classmap.php"] = file(prologue + `    'Attribute' => $vendorDir . '/symfony/polyfill-php80/Resources/stubs/Attribute.php',
    'App\\Kernel' => $baseDir . '/app/Kernel.php',
    'Composer\\InstalledVersions' => $vendorDir . '/composer/InstalledVersions.php',
);`)
	fsys["vendor/composer/autoload_files.php"] = file(prologue + `    '0e6d7bf4a5811bfa5cf40c5ccd6fae6a' => $vendorDir . '/symfony/polyfill-mbstring/bootstrap.php',
    'a4a119a56e50fbb293281d9a48007e0e' => $baseDir . '/app/helpers.php',
);`)
	a := load(t, fsys, noEnv)
	check(t, "kernel", slices.Collect(a.Candidates(`App\Kernel`)), []string{"app/Kernel.php"})
	check(t, "user", slices.Collect(a.Candidates(`App\User`)), []string{"app/User.php", "vendor/acme/app/src/User.php", "fallback/App/User.php"})
	check(t, "twig", slices.Collect(a.Candidates(`Twig_Environment`)), []string{"fallback/Twig_Environment.php", "vendor/twig/twig/lib/Twig/Environment.php"})
	check(t, "files", a.Files(), []string{"vendor/symfony/polyfill-mbstring/bootstrap.php", "app/helpers.php"})
	check(t, "roots", a.Roots(), []string{
		"app", "fallback", "vendor/acme/app/src", "vendor/acme/lib/src", "vendor/composer/InstalledVersions.php",
		"vendor/symfony/polyfill-mbstring/bootstrap.php", "vendor/symfony/polyfill-php80/Resources/stubs/Attribute.php", "vendor/twig/twig/lib",
	})
	check(t, "classes at", a.ClassesAt("app/Kernel.php"), []string{`App\Kernel`})

	fsys["vendor/composer/autoload_real.php"] = file("<?php class Init { static function getLoader() {\n$loader->setClassMapAuthoritative(true);\n} }")
	a = load(t, fsys, noEnv)
	if !a.Authoritative() {
		t.Error("not authoritative")
	}
	check(t, "authoritative kernel", slices.Collect(a.Candidates(`App\Kernel`)), []string{"app/Kernel.php"})
	check(t, "authoritative user", slices.Collect(a.Candidates(`App\User`)), nil)
}

func TestLoadFails(t *testing.T) {
	broken := generatedFS("vendor", "<?php return 1;", "")
	partial := generatedFS("vendor", "<?php return array();", "")
	delete(partial, "vendor/composer/autoload_files.php")
	dynamic := generatedFS("vendor", "<?php return array('A\\\\' => array(getenv('X')));", "")
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
		env  map[string]string
		want error
	}{
		{"no manifest", fstest.MapFS{}, nil, fs.ErrNotExist},
		{"other manifest missing", fstest.MapFS{"composer.json": file("{}")}, map[string]string{"COMPOSER": "x.json"}, fs.ErrNotExist},
		{"not a map", broken, nil, composer.ErrFormat},
		{"dynamic entry", dynamic, nil, composer.ErrFormat},
		{"partly generated", partial, nil, fs.ErrNotExist},
	} {
		if _, err := composer.Load(c.fsys, env(c.env)); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
		env  map[string]string
	}{
		{"invalid json", fstest.MapFS{"composer.json": file("{")}, nil},
		{"vendor outside", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "../vendor"}}`)}, nil},
		{"absolute vendor", fstest.MapFS{"composer.json": file("{}")}, map[string]string{"COMPOSER_VENDOR_DIR": "/opt/vendor"}},
		{"bad psr-4", fstest.MapFS{"composer.json": file(`{"autoload": {"psr-4": {"A\\": 1}}}`)}, nil},
	} {
		if _, err := composer.Load(c.fsys, env(c.env)); err == nil {
			t.Errorf("%s: loaded", c.name)
		}
	}
}
