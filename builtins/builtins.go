package builtins

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/internal/genfile"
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

var tables [token.Latest + 1]func() *symbols.Table

func init() {
	for v := range tables {
		tables[v] = sync.OnceValue(func() *symbols.Table {
			version := token.Version(v)
			t, err := symbols.Parse(Source(version), Syntax)
			if err != nil {
				panic(fmt.Sprintf(errParse, version, Path, err))
			}
			return t
		})
	}
}

var extensionStubs = sync.OnceValue(func() []string {
	names, err := fs.Glob(stubs, extensionsGlob)
	if err != nil {
		panic(fmt.Sprintf(errRead, Syntax, err))
	}
	return names
})

func reflectionStubs(v token.Version) string { return path.Join(stubsDir, v.String()+stubExtension) }

func read(v token.Version, names ...string) string {
	src, err := genfile.PHP(stubs, names...)
	if err != nil {
		panic(fmt.Sprintf(errRead, v, err))
	}
	return src
}

func Source(v token.Version) string {
	extensions := extensionStubs()
	names := make([]string, 0, len(extensions)+1)
	return read(v, append(append(names, reflectionStubs(v)), extensions...)...)
}

func Reflection(v token.Version) string { return read(v, reflectionStubs(v)) }

func Table(v token.Version) *symbols.Table { return tables[v]() }

func Release(v token.Version) string { return releases[v].version }

func Extensions(v token.Version) []string {
	return strings.Split(releases[v].extensions, extensionSeparator)
}
