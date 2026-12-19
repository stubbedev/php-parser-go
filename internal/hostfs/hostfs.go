package hostfs

import (
	"io/fs"
	"path"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

func Name(abs string) string {
	if abs == token.TextPathSeparator {
		return token.TextCurrentDir
	}
	return strings.TrimPrefix(abs, token.TextPathSeparator)
}

func Abs(name string) string {
	return path.Join(token.TextPathSeparator, name)
}

func ReadFile(fsys fs.FS, abs string) ([]byte, error) { return fs.ReadFile(fsys, Name(abs)) }

func IsDir(fsys fs.FS, abs string) bool {
	info, err := fs.Stat(fsys, Name(abs))
	return err == nil && info.IsDir()
}

func WalkDir(fsys fs.FS, abs string, visit func(abs string, d fs.DirEntry, err error) error) error {
	return fs.WalkDir(fsys, Name(abs), func(name string, d fs.DirEntry, err error) error {
		return visit(Abs(name), d, err)
	})
}
