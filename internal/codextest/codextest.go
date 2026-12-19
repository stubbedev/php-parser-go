package codextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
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
		tb.Cleanup(func() {
			if err := tree.Close(); err != nil {
				tb.Error(err)
			}
		})
		resolved := names.Resolve(tree, string(src))
		index.Set(abs, symbols.Build(tree, string(src), resolved))
		scan := codex.Scan(tree, string(src), resolved)
		cb.Set(abs, scan)
		files = append(files, File{Path: path, Src: string(src), Tree: tree, Names: resolved, Scan: scan})
	}
	return cb, files
}
