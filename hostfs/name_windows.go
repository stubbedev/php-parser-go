package hostfs

import (
	"path"
	"path/filepath"
	"strings"
)

const (
	uncPrefix  = `\\`
	uncElement = "UNC"
	slash      = "/"
	volumeRoot = `\`
)

func Name(abs string) string {
	volume := filepath.VolumeName(abs)
	rest := filepath.ToSlash(abs[len(volume):])
	if share, ok := strings.CutPrefix(volume, uncPrefix); ok {
		volume = path.Join(uncElement, filepath.ToSlash(share))
	}
	return path.Join(volume, strings.TrimPrefix(rest, slash))
}

func Abs(name string) string {
	first, rest, _ := strings.Cut(name, slash)
	if first == uncElement {
		return uncPrefix + filepath.FromSlash(rest)
	}
	return filepath.Join(first+volumeRoot, filepath.FromSlash(rest))
}
