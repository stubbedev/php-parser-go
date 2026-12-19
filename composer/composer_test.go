package composer_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/hostfstest"
)

var projectDir = hostfstest.Path("proj")

func host(fsys fstest.MapFS, vars map[string]string) composer.Host {
	files := make(fstest.MapFS, len(fsys))
	for name, f := range fsys {
		files[hostfs.Name(abs(name))] = f
	}
	return composer.Host{FS: files, LookupEnv: func(name string) (string, bool) {
		v, ok := vars[name]
		if strings.HasPrefix(v, "/") {
			v = hostfstest.Path(v)
		}
		return v, ok
	}}
}

func abs(p string) string {
	switch {
	case p == "":
		return ""
	case strings.HasPrefix(p, "/"):
		return hostfstest.Path(p)
	}
	return hostfstest.Path("proj/" + p)
}

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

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
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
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
	a := load(t, fstest.MapFS{"composer.json": file(manifest)}, nil)
	if a.Source() != composer.Manifest || a.VendorDir() != abs("vendor") || a.Authoritative() {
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
		checkPaths(t, class, slices.Collect(a.Candidates(class)), want)
	}
	checkPaths(t, "files", a.Files(), []string{"helpers.php", "tests/helpers.php"})
	checkPaths(t, "roots", a.Roots(), []string{"Kernel.php", "database", "fallback", "helpers.php", "http", "lib", "old", "src", "tests"})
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
		check(t, file, a.ClassesAt(abs(file)), want)
	}
}

type location struct {
	name   string
	fsys   fstest.MapFS
	env    map[string]string
	vendor string
	source composer.Source
	first  string
}

func checkLocations(t *testing.T, cases []location) {
	t.Helper()
	for _, c := range cases {
		a := load(t, c.fsys, c.env)
		first, _ := firstOf(a, `App\A`)
		if a.VendorDir() != abs(c.vendor) || a.Source() != c.source || first != abs(c.first) {
			t.Errorf("%s: vendor %s, source %s, first %q", c.name, a.VendorDir(), a.Source(), first)
		}
	}
}

func TestLocations(t *testing.T) {
	const generatedPSR4 = "<?php\n$vendorDir = dirname(__DIR__);\n$baseDir = dirname($vendorDir);\nreturn array('App\\\\' => array($baseDir . '/src'));\n"
	checkLocations(t, []location{
		{"default", fstest.MapFS{"composer.json": file(manifest)}, nil, "vendor", composer.Manifest, "src/A.php"},
		{"config", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "lib/deps/"}}`)}, nil, "lib/deps", composer.Manifest, ""},
		{"env vendor", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "deps"}}`)}, map[string]string{"COMPOSER_VENDOR_DIR": "other"}, "other", composer.Manifest, ""},
		{"env manifest", fstest.MapFS{"sub/app.json": file(manifest)}, map[string]string{"COMPOSER": "sub/app.json"}, "sub/vendor", composer.Manifest, "sub/src/A.php"},
		{"generated", generatedFS("vendor", generatedPSR4, ""), nil, "vendor", composer.Generated, "src/A.php"},
		{"generated elsewhere", generatedFS("lib/deps", generatedPSR4, `{"config": {"vendor-dir": "lib/deps"}}`), nil, "lib/deps", composer.Generated, "lib/src/A.php"},
		{"outside the project", generatedFS("/shared/vendor", generatedPSR4, `{"config": {"vendor-dir": "../shared/vendor"}}`), nil, "/shared/vendor", composer.Generated, "/shared/src/A.php"},
		{"absolute", generatedFS("/opt/vendor", generatedPSR4, ""), map[string]string{"COMPOSER_VENDOR_DIR": "/opt/vendor"}, "/opt/vendor", composer.Generated, "/opt/src/A.php"},
		{"home", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "~/deps"}}`)}, map[string]string{"HOME": "/home/u"}, "/home/u/deps", composer.Manifest, ""},
		{"unset env var", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "$UNSET/deps"}}`)}, nil, "/deps", composer.Manifest, ""},
		{"env var", fstest.MapFS{"composer.json": file(`{"config": {"vendor-dir": "$SHARED/deps"}}`)}, map[string]string{"SHARED": "/srv"}, "/srv/deps", composer.Manifest, ""},
		{"global env", withGlobal("/c/config.json", `{"config": {"vendor-dir": "{$home}/deps"}}`), map[string]string{"COMPOSER_HOME": "/c"}, "/c/deps", composer.Manifest, ""},
		{"project over global", withGlobal("/c/config.json", `{"config": {"vendor-dir": "global"}}`, `{"config": {"vendor-dir": "local"}}`), map[string]string{"COMPOSER_HOME": "/c"}, "local", composer.Manifest, ""},
	})
}

func withGlobal(config, global string, project ...string) fstest.MapFS {
	manifest := "{}"
	if len(project) > 0 {
		manifest = project[0]
	}
	return fstest.MapFS{"composer.json": file(manifest), config: file(global)}
}

func TestIncludePaths(t *testing.T) {
	a := load(t, fstest.MapFS{"composer.json": file(`{"include-path": ["lib/", "/usr/share/php"]}`)}, nil)
	checkPaths(t, "manifest", a.IncludePaths(), []string{"lib", "/usr/share/php"})
	fsys := generatedFS("vendor", "<?php return array();", "")
	fsys["vendor/composer/include_paths.php"] = file("<?php $vendorDir = dirname(__DIR__); return array($vendorDir . '/pear/pear');")
	checkPaths(t, "generated", load(t, fsys, nil).IncludePaths(), []string{"vendor/pear/pear"})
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
	a := load(t, fsys, nil)
	checkPaths(t, "kernel", slices.Collect(a.Candidates(`App\Kernel`)), []string{"app/Kernel.php"})
	checkPaths(t, "user", slices.Collect(a.Candidates(`App\User`)), []string{"app/User.php", "vendor/acme/app/src/User.php", "fallback/App/User.php"})
	checkPaths(t, "twig", slices.Collect(a.Candidates(`Twig_Environment`)), []string{"fallback/Twig_Environment.php", "vendor/twig/twig/lib/Twig/Environment.php"})
	checkPaths(t, "files", a.Files(), []string{"vendor/symfony/polyfill-mbstring/bootstrap.php", "app/helpers.php"})
	checkPaths(t, "roots", a.Roots(), []string{
		"app", "fallback", "vendor/acme/app/src", "vendor/acme/lib/src", "vendor/composer/InstalledVersions.php",
		"vendor/symfony/polyfill-mbstring/bootstrap.php", "vendor/symfony/polyfill-php80/Resources/stubs/Attribute.php", "vendor/twig/twig/lib",
	})
	check(t, "classes at", a.ClassesAt(abs("app/Kernel.php")), []string{`App\Kernel`})

	fsys["vendor/composer/autoload_real.php"] = file("<?php class Init { static function getLoader() {\n$loader->setClassMapAuthoritative(true);\n} }")
	a = load(t, fsys, nil)
	if !a.Authoritative() {
		t.Error("not authoritative")
	}
	checkPaths(t, "authoritative kernel", slices.Collect(a.Candidates(`App\Kernel`)), []string{"app/Kernel.php"})
	checkPaths(t, "authoritative user", slices.Collect(a.Candidates(`App\User`)), nil)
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
		if _, err := composer.Load(host(c.fsys, c.env), projectDir); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	for _, c := range []struct {
		name string
		fsys fstest.MapFS
		env  map[string]string
	}{
		{"invalid json", fstest.MapFS{"composer.json": file("{")}, nil},
		{"bad global config", withGlobal("/c/config.json", "{"), map[string]string{"COMPOSER_HOME": "/c"}},
		{"bad psr-4", fstest.MapFS{"composer.json": file(`{"autoload": {"psr-4": {"A\\": 1}}}`)}, nil},
	} {
		if _, err := composer.Load(host(c.fsys, c.env), projectDir); err == nil {
			t.Errorf("%s: loaded", c.name)
		}
	}
	if _, err := composer.Load(host(fstest.MapFS{"composer.json": file("{}")}, nil), filepath.Join("relative", "proj")); err == nil {
		t.Error("loaded a relative project dir")
	}
}

func TestInstalled(t *testing.T) {
	for name, data := range map[string]string{
		"composer 2": `{"packages": [{"name": "acme/a", "install-path": "../acme/a", "extra": {"x": 1}}, {"name": "acme/b", "install-path": "/opt/b"}], "dev": true}`,
		"composer 1": `[{"name": "acme/a", "extra": {"x": 1}}, {"name": "acme/b", "install-path": "/opt/b"}]`,
	} {
		h := host(fstest.MapFS{"vendor/composer/installed.json": file(data)}, nil)
		got, err := composer.Installed(h.FS, abs("vendor"))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := []composer.Package{{Name: "acme/a", Dir: abs("vendor/acme/a"), Extra: []byte(`{"x": 1}`)}, {Name: "acme/b", Dir: abs("/opt/b")}}
		if len(got) != len(want) || got[0].Name != want[0].Name || got[0].Dir != want[0].Dir || string(got[0].Extra) != string(want[0].Extra) || got[1].Dir != want[1].Dir {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	if _, err := composer.Installed(host(fstest.MapFS{}, nil).FS, abs("vendor")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing installed.json: %v", err)
	}
	a := load(t, fstest.MapFS{"composer.json": file(`{"extra": {"laravel": {"dont-discover": ["*"]}}}`)}, nil)
	if string(a.Extra()) != `{"laravel": {"dont-discover": ["*"]}}` {
		t.Errorf("extra %s", a.Extra())
	}
}
