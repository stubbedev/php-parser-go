package laravel_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/hostfstest"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	projectName      = "proj"
	projectFixture   = "testdata/project"
	replacementsDir  = "testdata/replacements"
	discoverCases    = "discover.txt"
	sourceAliasCases = "source_aliases.txt"
	notStatic        = "not-static"
	notExist         = "not-exist"
	notLaravel       = "not-laravel"
	routeFacade      = `Illuminate\Support\Facades\Route`
	routeAlias       = "Route"
	errFixture       = "reading fixture %s: %v"
	errDiscover      = "%s: error %v, want %v"
	errFailed        = "%s: %v"
	errAliases       = "%s:\n got %v\nwant %v"
	errDeclared      = "declared %v, want %v"
	errRoute         = "Route resolves to %+v, %v"
)

var wantErrors = map[string]error{
	token.TextNone: nil,
	notStatic:      phpfile.ErrNotStatic,
	notExist:       fs.ErrNotExist,
	notLaravel:     laravel.ErrNotLaravel,
}

func readFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf(errFixture, name, err)
	}
	return data
}

func fixture(t *testing.T, replaced, replacement string) fstest.MapFS {
	t.Helper()
	files := map[string]*fstest.MapFile{}
	err := fs.WalkDir(os.DirFS(projectFixture), token.TextCurrentDir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[path.Join(projectName, name)] = &fstest.MapFile{Data: readFile(t, filepath.Join(projectFixture, filepath.FromSlash(name)))}
		return nil
	})
	if err != nil {
		t.Fatalf(errFixture, projectFixture, err)
	}
	switch {
	case replaced == token.TextNone:
	case replacement == token.TextNone:
		delete(files, path.Join(projectName, replaced))
	default:
		files[path.Join(projectName, replaced)] = &fstest.MapFile{Data: readFile(t, filepath.Join(replacementsDir, replacement))}
	}
	return hostfstest.FS(files)
}

func pairs(fields []string) laravel.Aliases {
	aliases := laravel.Aliases{}
	for i := 0; i < len(fields); i += 2 {
		aliases[fields[i]] = fields[i+1]
	}
	return aliases
}

func discover(fsys fstest.MapFS) (laravel.Aliases, error) {
	host := composer.Host{FS: fsys, LookupEnv: func(string) (string, bool) { return token.TextNone, false }}
	a, err := composer.Load(host, hostfstest.Path(projectName))
	if err != nil {
		return nil, err
	}
	return laravel.Discover(fsys, a)
}

func TestDiscover(t *testing.T) {
	for _, c := range casefile.Read(t, discoverCases) {
		name, want, wantErr := c[0], pairs(c[4:]), wantErrors[c[3]]
		got, err := discover(fixture(t, c[1], c[2]))
		if wantErr != nil {
			if !errors.Is(err, wantErr) {
				t.Errorf(errDiscover, name, err, wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf(errFailed, name, err)
			continue
		}
		if !maps.Equal(got, want) {
			t.Errorf(errAliases, name, got, want)
		}
	}
}

func TestSourceDeclaresEveryAlias(t *testing.T) {
	aliases := laravel.Aliases{}
	for _, c := range casefile.Fixed(t, sourceAliasCases, 2) {
		aliases[c[0]] = c[1]
	}
	table, err := symbols.Parse(aliases.Source(), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	got := laravel.Aliases{}
	for a := range table.Aliases() {
		got[a.Name()] = a.Original()
	}
	if !maps.Equal(got, aliases) {
		t.Errorf(errDeclared, got, aliases)
	}
}

func TestCorpusFacadesResolve(t *testing.T) {
	phpref.Corpus(t)
	fsys := hostfs.OS()
	a, err := composer.Load(composer.Host{FS: fsys, LookupEnv: func(string) (string, bool) { return token.TextNone, false }}, phpref.CorpusDir())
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
	for facade := range a.Candidates(routeFacade) {
		err := x.Parse(fsys, []string{facade})
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	if d, ok := x.Class(routeAlias); !ok || d.Symbol.Name() != routeFacade {
		t.Errorf(errRoute, d, ok)
	}
}
