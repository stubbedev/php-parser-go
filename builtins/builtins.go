package builtins

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

//go:generate go run ./gen

const (
	Path           = "php://builtins.php"
	Syntax         = token.Latest
	stubsDir       = "stubs"
	extensionsGlob = stubsDir + "/extensions/*" + stubExtension
	stubExtension  = ".php.gz"
	errParse       = "parsing the embedded PHP %s %s: %v"
	errRead        = "reading the embedded PHP %s stubs: %v"
)

//go:embed stubs
var stubs embed.FS

type release struct {
	version    string
	extensions string
}

type cachedTable struct {
	once  sync.Once
	table *symbols.Table
}

func (t *cachedTable) fill(build func() *symbols.Table) *symbols.Table {
	t.once.Do(func() { t.table = build() })
	return t.table
}

var tables [token.Latest + 1]cachedTable

var extensionStubs = sync.OnceValue(func() []string {
	files, err := fs.Glob(stubs, extensionsGlob)
	if err != nil {
		panic(fmt.Sprintf(errRead, Syntax, err))
	}
	return files
})

func reflectionStubs(v token.Version) string { return path.Join(stubsDir, v.String()+stubExtension) }

func read(v token.Version, files ...string) string {
	src, err := genfile.PHP(stubs, files...)
	if err != nil {
		panic(fmt.Sprintf(errRead, v, err))
	}
	return src
}

func Source(v token.Version) string {
	extensions := extensionStubs()
	files := make([]string, 0, len(extensions)+1)
	return read(v, append(append(files, reflectionStubs(v)), extensions...)...)
}

func Reflection(v token.Version) string { return read(v, reflectionStubs(v)) }

func inspect(v token.Version, use func(tree *ast.File, src string, resolved *names.Table)) {
	src := Source(v)
	err := parser.Inspect(src, Syntax, func(tree *ast.File) { use(tree, src, names.Resolve(tree, src)) })
	if err != nil {
		panic(fmt.Sprintf(errParse, v, Path, err))
	}
}

func Inspect(v token.Version, use func(tree *ast.File, src string, resolved *names.Table)) {
	inspect(v, func(tree *ast.File, src string, resolved *names.Table) {
		tables[v].fill(func() *symbols.Table { return symbols.Build(tree, src, resolved) })
		use(tree, src, resolved)
	})
}

func Table(v token.Version) *symbols.Table {
	return tables[v].fill(func() *symbols.Table {
		var t *symbols.Table
		inspect(v, func(tree *ast.File, src string, resolved *names.Table) { t = symbols.Build(tree, src, resolved) })
		return t
	})
}

func Release(v token.Version) string { return releases[v].version }

func Extensions(v token.Version) []string {
	return strings.Split(releases[v].extensions, extensionSeparator)
}
