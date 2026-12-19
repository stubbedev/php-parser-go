package hostfstest

import (
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/token"
)

const rooted = token.TextPathSeparator

var root = filepath.VolumeName(os.TempDir()) + string(filepath.Separator)

func Path(p string) string {
	return filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, rooted)))
}

func FS(files map[string]*fstest.MapFile) fstest.MapFS {
	out := make(fstest.MapFS, len(files))
	for name, f := range files {
		out[hostfs.Name(Path(name))] = f
	}
	return out
}
