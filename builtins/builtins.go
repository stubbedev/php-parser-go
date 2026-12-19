package builtins

import (
	"bytes"
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

//go:generate go run ./gen

const (
	Path          = "php://builtins.php"
	stubsDir      = "stubs"
	stubExtension = ".php.gz"
	errParse      = "parsing the embedded PHP %s %s: %v"
	errRead       = "reading the embedded %s: %v"
	errDecompress = "decompressing the embedded %s: %v"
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
			t, err := symbols.Parse(Source(version), version)
			if err != nil {
				panic(fmt.Sprintf(errParse, version, Path, err))
			}
			return t
		})
	}
}

func Source(v token.Version) string {
	name := path.Join(stubsDir, v.String()+stubExtension)
	compressed, err := stubs.ReadFile(name)
	if err != nil {
		panic(fmt.Sprintf(errRead, name, err))
	}
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		panic(fmt.Sprintf(errDecompress, name, err))
	}
	src, err := io.ReadAll(r)
	if err != nil {
		panic(fmt.Sprintf(errDecompress, name, err))
	}
	return string(src)
}

func Table(v token.Version) *symbols.Table { return tables[v]() }

func Release(v token.Version) string { return releases[v].version }

func Extensions(v token.Version) []string {
	return strings.Split(releases[v].extensions, extensionSeparator)
}
