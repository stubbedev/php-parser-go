package laravel_test

import (
	"errors"
	"io/fs"
	"maps"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/hostfstest"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	frameworkConfig = `<?php
use Illuminate\Support\Facades\Facade;
return [
    'name' => env('APP_NAME', 'Laravel'),
    'aliases' => Facade::defaultAliases()->merge([
        'Example' => App\Facades\Example::class,
    ])->toArray(),
];`
	facade = `<?php
namespace Illuminate\Support\Facades;

use Illuminate\Support\Collection;

abstract class Facade
{
    public static function defaultAliases()
    {
        return new Collection([
            'App' => App::class,
            'Redis' => Redis::class,
        ]);
    }
}`
	composerJSON = `{"autoload": {"psr-4": {"Illuminate\\": "vendor/laravel/framework/src/Illuminate/"}}%s}`
	installed    = `{"packages": [
        {"name": "laravel/framework", "install-path": "../laravel/framework"},
        {"name": "acme/a", "install-path": "../acme/a", "extra": {"laravel": {"aliases": {"A": "Acme\\A"}, "dont-discover": ["acme/c"]}}},
        {"name": "acme/b", "install-path": "../acme/b", "extra": {"laravel": {"aliases": {"B": "Acme\\B"}}}},
        {"name": "acme/c", "install-path": "../acme/c", "extra": {"laravel": {"aliases": {"C": "Acme\\C"}}}},
        {"name": "acme/d", "install-path": "../acme/d", "extra": []},
        {"name": "acme/e", "install-path": "../acme/e", "extra": {"laravel": []}}
    ]}`
)

var defaults = laravel.Aliases{
	"App": `Illuminate\Support\Facades\App`, "Redis": `Illuminate\Support\Facades\Redis`, "Example": `App\Facades\Example`,
	"A": `Acme\A`, "B": `Acme\B`,
}

func fixture(files map[string]string, rootExtra string) fstest.MapFS {
	fsys := fstest.MapFS{
		"proj/composer.json":                                                      {Data: []byte(strings.Replace(composerJSON, "%s", rootExtra, 1))},
		"proj/vendor/composer/installed.json":                                     {Data: []byte(installed)},
		"proj/vendor/laravel/framework/config/app.php":                            {Data: []byte(frameworkConfig)},
		"proj/vendor/laravel/framework/src/Illuminate/Support/Facades/Facade.php": {Data: []byte(facade)},
	}
	for name, src := range files {
		if src == "" {
			delete(fsys, "proj/"+name)
			continue
		}
		fsys["proj/"+name] = &fstest.MapFile{Data: []byte(src)}
	}
	return hostfstest.FS(fsys)
}

func discover(fsys fstest.MapFS) (laravel.Aliases, error) {
	host := composer.Host{FS: fsys, LookupEnv: func(string) (string, bool) { return "", false }}
	a, err := composer.Load(host, hostfstest.Path("proj"))
	if err != nil {
		return nil, err
	}
	return laravel.Discover(fsys, a)
}

func with(changes laravel.Aliases, removed ...string) laravel.Aliases {
	want := maps.Clone(defaults)
	maps.Copy(want, changes)
	for _, alias := range removed {
		delete(want, alias)
	}
	return want
}

func TestDiscover(t *testing.T) {
	for _, c := range []struct {
		name      string
		files     map[string]string
		rootExtra string
		want      laravel.Aliases
		err       error
	}{
		{name: "framework config", want: defaults},
		{
			name:  "app config without aliases",
			files: map[string]string{"config/app.php": `<?php return ['name' => env('APP_NAME')];`},
			want:  defaults,
		},
		{
			name:  "app config with an array",
			files: map[string]string{"config/app.php": `<?php return ['aliases' => ['Str' => Illuminate\Support\Str::class, 'Log' => '\Illuminate\Support\Facades\Log']];`},
			want:  laravel.Aliases{"Str": `Illuminate\Support\Str`, "Log": `Illuminate\Support\Facades\Log`, "A": `Acme\A`, "B": `Acme\B`},
		},
		{
			name: "app config with collect and except",
			files: map[string]string{"config/app.php": `<?php
use Illuminate\Support\Facades\Facade;
return ['aliases' => collect(Facade::defaultAliases()->all())->except(['Redis'])->merge(['Str' => 'Illuminate\Support\Str'])->toArray()];`},
			want: laravel.Aliases{"App": `Illuminate\Support\Facades\App`, "Str": `Illuminate\Support\Str`, "A": `Acme\A`, "B": `Acme\B`},
		},
		{name: "root ignores a package", rootExtra: `, "extra": {"laravel": {"dont-discover": ["acme/b"]}}`, want: with(nil, "B")},
		{name: "root ignores every package", rootExtra: `, "extra": {"laravel": {"dont-discover": ["*"]}}`, want: with(nil, "A", "B")},
		{
			name:  "aliases made at run time",
			files: map[string]string{"config/app.php": `<?php return ['aliases' => array_merge($base, [])];`},
			err:   laravel.ErrNotStatic,
		},
		{
			name:  "no Facade class",
			files: map[string]string{"vendor/laravel/framework/src/Illuminate/Support/Facades/Facade.php": ""},
			err:   fs.ErrNotExist,
		},
		{
			name:  "no framework",
			files: map[string]string{"vendor/composer/installed.json": `{"packages": []}`},
			err:   laravel.ErrNotLaravel,
		},
	} {
		got, err := discover(fixture(c.files, c.rootExtra))
		if c.err != nil {
			if !errors.Is(err, c.err) {
				t.Errorf("%s: error %v, want %v", c.name, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("%s:\n got %v\nwant %v", c.name, got, c.want)
		}
	}
}

func TestSourceDeclaresEveryAlias(t *testing.T) {
	aliases := laravel.Aliases{"Quote'd": `Back\Slash`, "App": `Illuminate\Support\Facades\App`}
	table, err := symbols.Parse(aliases.Source(), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	got := laravel.Aliases{}
	for a := range table.Aliases() {
		got[a.Name()] = a.Original()
	}
	if !maps.Equal(got, aliases) {
		t.Errorf("declared %v, want %v", got, aliases)
	}
}

func TestCorpusFacadesResolve(t *testing.T) {
	phpref.Corpus(t)
	fsys := hostfs.OS()
	a, err := composer.Load(composer.Host{FS: fsys, LookupEnv: func(string) (string, bool) { return "", false }}, phpref.CorpusDir())
	if err != nil {
		t.Fatal(err)
	}
	aliases, err := laravel.Discover(fsys, a)
	if err != nil {
		t.Fatal(err)
	}
	table, err := symbols.Parse(aliases.Source(), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	x := project.New(a, token.Latest)
	x.Set(laravel.Path, table)
	for facade := range a.Candidates(`Illuminate\Support\Facades\Route`) {
		err := x.Parse(fsys, []string{facade})
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	if d, ok := x.Class("Route"); !ok || d.Symbol.Name() != `Illuminate\Support\Facades\Route` {
		t.Errorf("Route resolves to %+v, %v", d, ok)
	}
}
