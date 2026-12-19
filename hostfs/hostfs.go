package hostfs

import (
	"io/fs"
	"os"
	"path/filepath"
)

type host struct{}

func OS() fs.FS { return host{} }

func (host) Open(name string) (fs.File, error) {
	abs, err := absOf("open", name)
	if err != nil {
		return nil, err
	}
	return os.Open(abs) //nolint:gosec // opening any host path is what this file system is for
}

func (host) ReadFile(name string) ([]byte, error) {
	abs, err := absOf("read", name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(abs) //nolint:gosec // reading any host path is what this file system is for
}

func (host) ReadDir(name string) ([]fs.DirEntry, error) {
	abs, err := absOf("readdir", name)
	if err != nil {
		return nil, err
	}
	return os.ReadDir(abs)
}

func (host) Stat(name string) (fs.FileInfo, error) {
	abs, err := absOf("stat", name)
	if err != nil {
		return nil, err
	}
	return os.Stat(abs)
}

func absOf(op, name string) (string, error) {
	if !fs.ValidPath(name) {
		return "", &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	return Abs(name), nil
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

func OnVolumeOf(p, ref string) string {
	if filepath.VolumeName(p) == "" {
		p = filepath.VolumeName(ref) + p
	}
	return filepath.Clean(p)
}
