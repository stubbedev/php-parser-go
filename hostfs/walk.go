package hostfs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type WalkFunc func(abs string, d fs.DirEntry, err error) error

func WalkDir(fsys fs.FS, abs string, visit WalkFunc) error {
	if _, ok := fsys.(host); !ok {
		return fs.WalkDir(fsys, Name(abs), func(name string, d fs.DirEntry, err error) error {
			return visit(Abs(name), d, err)
		})
	}
	info, err := os.Stat(abs)
	if err != nil {
		err = visit(abs, nil, err)
	} else {
		err = walkHost(abs, fs.FileInfoToDirEntry(info), visit)
	}
	if errors.Is(err, fs.SkipDir) || errors.Is(err, fs.SkipAll) {
		return nil
	}
	return err
}

func walkHost(abs string, d fs.DirEntry, visit WalkFunc) error {
	if err := visit(abs, d, nil); err != nil || !d.IsDir() {
		if errors.Is(err, fs.SkipDir) && d.IsDir() {
			return nil
		}
		return err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		if err := visit(abs, d, err); err != nil {
			if errors.Is(err, fs.SkipDir) {
				return nil
			}
			return err
		}
	}
	prefix := abs
	if !strings.HasSuffix(abs, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	for _, e := range entries {
		if err := walkHost(prefix+e.Name(), e, visit); err != nil {
			if errors.Is(err, fs.SkipDir) {
				break
			}
			return err
		}
	}
	return nil
}
