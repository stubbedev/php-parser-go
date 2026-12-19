package hostfs_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/php-parser-go/hostfs"
)

func TestOS(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.php")
	if err := os.WriteFile(file, []byte("<?php"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := hostfs.ReadFile(hostfs.OS(), file)
	if err != nil || string(data) != "<?php" {
		t.Errorf("ReadFile(%q) = %q, %v", file, data, err)
	}
	if !hostfs.IsDir(hostfs.OS(), dir) || hostfs.IsDir(hostfs.OS(), file) {
		t.Errorf("IsDir(%q) and IsDir(%q) disagree with the host", dir, file)
	}
	var walked []string
	err = hostfs.WalkDir(hostfs.OS(), dir, func(abs string, _ os.DirEntry, err error) error {
		walked = append(walked, abs)
		return err
	})
	if err != nil || !slices.Equal(walked, []string{dir, file}) {
		t.Errorf("walked %q, %v", walked, err)
	}
	if _, err := hostfs.OS().Open("../x"); err == nil {
		t.Error("opened an invalid name")
	}
}

func TestOnVolumeOf(t *testing.T) {
	ref := filepath.Join(t.TempDir(), "a.php")
	rooted := string(filepath.Separator) + filepath.Join("etc", "x.php")
	want := filepath.Join(filepath.VolumeName(ref)+string(filepath.Separator), "etc", "x.php")
	if got := hostfs.OnVolumeOf(rooted, ref); got != want {
		t.Errorf("OnVolumeOf(%q, %q) = %q, want %q", rooted, ref, got, want)
	}
	if got := hostfs.OnVolumeOf(ref, ref); got != ref {
		t.Errorf("OnVolumeOf(%q, itself) = %q", ref, got)
	}
}

func TestReader(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat("<?php echo 1;\n", 10000)
	files := map[string]string{"big.php": big, "small.php": "<?php"}
	mapped := fstest.MapFS{}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		mapped[hostfs.Name(filepath.Join(dir, name))] = &fstest.MapFile{Data: []byte(src)}
	}
	for _, fsys := range []fs.FS{hostfs.OS(), mapped} {
		r := hostfs.NewReader(fsys)
		for _, name := range []string{"big.php", "small.php", "big.php"} {
			data, err := r.Read(filepath.Join(dir, name))
			if err != nil || string(data) != files[name] {
				t.Errorf("%T: Read(%s) = %d bytes, %v; want %d bytes", fsys, name, len(data), err, len(files[name]))
			}
		}
		if _, err := r.Read(filepath.Join(dir, "missing.php")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%T: missing file: %v", fsys, err)
		}
	}
}

func TestWalkDirMatchesFSWalk(t *testing.T) {
	dir := t.TempDir()
	files := []string{"a.php", "b/c.php", "b/d/e.php", "b/d/f.php", "skip/x.php", "stop/1.txt", "stop/2.txt", "z.txt"}
	mapped := fstest.MapFS{}
	for _, f := range files {
		abs := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		mapped[hostfs.Name(abs)] = &fstest.MapFile{}
	}
	walk := func(fsys fs.FS, root string) ([]string, error) {
		var seen []string
		err := hostfs.WalkDir(fsys, root, func(abs string, d fs.DirEntry, err error) error {
			seen = append(seen, abs)
			switch {
			case err != nil:
				return err
			case d.IsDir() && d.Name() == "skip":
				return fs.SkipDir
			case d.Name() == "1.txt":
				return fs.SkipDir
			}
			return nil
		})
		return seen, err
	}
	for _, root := range []string{dir, filepath.Join(dir, "b"), filepath.Join(dir, "a.php"), filepath.Join(dir, "missing")} {
		got, gotErr := walk(hostfs.OS(), root)
		want, wantErr := walk(mapped, root)
		if !slices.Equal(got, want) || errors.Is(gotErr, fs.ErrNotExist) != errors.Is(wantErr, fs.ErrNotExist) {
			t.Errorf("WalkDir(%q):\n host %q, %v\n fs   %q, %v", root, got, gotErr, want, wantErr)
		}
	}
}
