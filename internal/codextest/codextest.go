package codextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	sourceGlob = "*.php"
	errNoFiles = "no PHP files in %s"
)

type File struct {
	Path  string
	Src   string
	Tree  *ast.File
	Names *names.Table
	Scan  *codex.File
}

func Load(tb testing.TB, dir string) (*codex.Codebase, []File) {
	tb.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, sourceGlob))
	if err != nil || len(paths) == 0 {
		tb.Fatalf(errNoFiles, dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		tb.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			tb.Error(err)
		}
	}()
	index := project.New(nil, token.Latest)
	cb := codex.New(index, token.Latest)
	files := make([]File, 0, len(paths))
	for _, path := range paths {
		src, err := root.ReadFile(filepath.Base(path))
		if err != nil {
			tb.Fatal(err)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			tb.Fatal(err)
		}
		tree, err := parser.Parse(string(src), token.Latest)
		if err != nil {
			tb.Fatal(err)
		}
		tb.Cleanup(func() { closeTree(tb, tree) })
		resolved := names.Resolve(tree, string(src))
		index.Set(abs, symbols.Build(tree, string(src), resolved))
		scan := codex.Scan(tree, string(src), resolved)
		cb.Set(abs, scan)
		files = append(files, File{Path: path, Src: string(src), Tree: tree, Names: resolved, Scan: scan})
	}
	return cb, files
}

func LoadComposer(tb testing.TB, root string, dirs []string, version token.Version) (*codex.Codebase, []File) {
	tb.Helper()
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		tb.Fatal(err)
	}
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	analysed := map[string]bool{}
	for _, dir := range dirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, token.TextSourceExtension) {
				analysed[path] = true
			}
			return err
		})
		if err != nil {
			tb.Fatal(err)
		}
	}
	for path := range analysed {
		sources = append(sources, path)
	}
	slices.Sort(sources)
	sources = slices.Compact(sources)
	index := project.New(autoload, version)
	cb := codex.New(index, version)
	files := make([]File, 0, len(analysed))
	for _, path := range sources {
		data, err := os.ReadFile(path) //nolint:gosec
		if err != nil {
			tb.Fatal(err)
		}
		src := string(data)
		tree, err := parser.Parse(src, version)
		if err != nil {
			tb.Fatal(err)
		}
		resolved := names.Resolve(tree, src)
		index.Set(path, symbols.Build(tree, src, resolved))
		scan := codex.Scan(tree, src, resolved)
		cb.Set(path, scan)
		if !analysed[path] {
			closeTree(tb, tree)
			continue
		}
		tb.Cleanup(func() { closeTree(tb, tree) })
		files = append(files, File{Path: path, Src: src, Tree: tree, Names: resolved, Scan: scan})
	}
	return cb, files
}

func closeTree(tb testing.TB, tree *ast.File) {
	tb.Helper()
	if err := tree.Close(); err != nil {
		tb.Error(err)
	}
}

func noEnv(string) (string, bool) { return token.TextNone, false }
