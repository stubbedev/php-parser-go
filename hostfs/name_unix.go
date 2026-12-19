//go:build !windows

package hostfs

import (
	"path/filepath"
	"strings"
)

const (
	root    = string(filepath.Separator)
	rootDir = "."
)

func Name(abs string) string {
	if abs == root {
		return rootDir
	}
	return strings.TrimPrefix(abs, root)
}

func Abs(name string) string {
	if name == rootDir {
		return root
	}
	return root + name
}
