package codextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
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

func (f File) Input() analyzer.Input {
	return analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}
}

type Builder struct {
	Index    *project.Index
	Codebase *codex.Codebase
	tb       testing.TB
	version  token.Version
}

func NewBuilder(tb testing.TB, autoload *composer.Autoload, version token.Version) *Builder {
	index := project.New(autoload, version)
	return &Builder{Index: index, Codebase: codex.New(index, version), tb: tb, version: version}
}

func (b *Builder) Add(path, src string) File {
	b.tb.Helper()
	f := b.parse(path, src)
	b.tb.Cleanup(func() { closeTree(b.tb, f.Tree) })
	return f
}

func (b *Builder) Declare(path, src string) {
	b.tb.Helper()
	closeTree(b.tb, b.parse(path, src).Tree)
}

func (b *Builder) Read(paths []string, analysed func(path string) bool) []File {
	b.tb.Helper()
	var files []File
	for _, path := range paths {
		data, err := os.ReadFile(path) //nolint:gosec
		if err != nil {
			b.tb.Fatal(err)
		}
		if !analysed(path) {
			b.Declare(path, string(data))
			continue
		}
		files = append(files, b.Add(path, string(data)))
	}
	return files
}

func (b *Builder) parse(path, src string) File {
	b.tb.Helper()
	tree, err := parser.Parse(src, b.version)
	if err != nil {
		b.tb.Fatal(err)
	}
	resolved := names.Resolve(tree, src)
	b.Index.Set(path, symbols.Build(tree, src, resolved))
	scan := codex.Scan(tree, src, resolved)
	b.Codebase.Set(path, scan)
	return File{Path: path, Src: src, Tree: tree, Names: resolved, Scan: scan}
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
	b := NewBuilder(tb, nil, token.Latest)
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
		f := b.Add(abs, string(src))
		f.Path = path
		files = append(files, f)
	}
	return b.Codebase, files
}

type Project struct {
	Root     string
	FS       fs.FS
	Autoload *composer.Autoload
	Sources  []string
}

func Composer(tb testing.TB, dir string) Project {
	tb.Helper()
	root, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	fsys := hostfs.OS()
	autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: noEnv}, root)
	if err != nil {
		tb.Fatal(err)
	}
	sources, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload}.Sources()
	if err != nil {
		tb.Fatal(err)
	}
	return Project{Root: root, FS: fsys, Autoload: autoload, Sources: sources}
}

func (p Project) Load(tb testing.TB, version token.Version, dirs []string, files ...string) (*codex.Codebase, []File) {
	tb.Helper()
	analysed := make(map[string]bool, len(files))
	for _, path := range files {
		analysed[path] = true
	}
	for _, dir := range dirs {
		for _, path := range Sources(tb, filepath.Join(p.Root, dir)) {
			analysed[path] = true
		}
	}
	sources := slices.Concat(p.Sources, files)
	for path := range analysed {
		sources = append(sources, path)
	}
	slices.Sort(sources)
	b := NewBuilder(tb, p.Autoload, version)
	return b.Codebase, b.Read(slices.Compact(sources), func(path string) bool { return analysed[path] })
}

func Sources(tb testing.TB, dir string) []string {
	tb.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, token.TextSourceExtension) {
			out = append(out, path)
		}
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	slices.Sort(out)
	return out
}

func LoadComposer(tb testing.TB, root string, dirs []string, version token.Version) (*codex.Codebase, []File) {
	tb.Helper()
	return Composer(tb, root).Load(tb, version, dirs)
}

func closeTree(tb testing.TB, tree *ast.File) {
	tb.Helper()
	if err := tree.Close(); err != nil {
		tb.Error(err)
	}
}

func noEnv(string) (string, bool) { return token.TextNone, false }
