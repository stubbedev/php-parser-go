package hostfs_test

import (
	"errors"
	"fmt"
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
	err = hostfs.Walk(hostfs.OS(), dir, func(abs string, _ bool) bool {
		walked = append(walked, strings.Clone(abs))
		return true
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

func TestWalkMatchesFSWalk(t *testing.T) {
	dir := t.TempDir()
	files := []string{"a.php", "b/c.php", "b/d/e.php", "b/d/f.php", "b/Z.php", "skip/x.php", "z.txt"}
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
	type visited struct {
		path string
		dir  bool
	}
	walk := func(fsys fs.FS, root string) ([]visited, error) {
		var seen []visited
		err := hostfs.Walk(fsys, root, func(abs string, dir bool) bool {
			seen = append(seen, visited{strings.Clone(abs), dir})
			return filepath.Base(abs) != "skip"
		})
		return seen, err
	}
	for _, root := range []string{dir, filepath.Join(dir, "b"), filepath.Join(dir, "a.php"), filepath.Join(dir, "missing")} {
		got, gotErr := walk(hostfs.OS(), root)
		want, wantErr := walk(mapped, root)
		if !slices.Equal(got, want) || errors.Is(gotErr, fs.ErrNotExist) != errors.Is(wantErr, fs.ErrNotExist) {
			t.Errorf("Walk(%q):\n host %v, %v\n fs   %v, %v", root, got, gotErr, want, wantErr)
		}
	}
}

func TestWalkVisitsLinksWithoutFollowing(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "real"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "real", "a.php"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "link")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return e.Name() == "link" }); entries[i].Type()&fs.ModeSymlink == 0 {
		t.Skip("this system's directory listing does not report symbolic links")
	}
	var got []string
	err = hostfs.Walk(hostfs.OS(), dir, func(abs string, dir bool) bool {
		got = append(got, fmt.Sprintf("%s %t", filepath.Base(abs), dir))
		return true
	})
	want := []string{filepath.Base(dir) + " true", "link false", "real true", "a.php false"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Walk = %q, %v; want %q", got, err, want)
	}
}

func TestReaderPaths(t *testing.T) {
	long := t.TempDir()
	for len(long) < 600 {
		long = filepath.Join(long, strings.Repeat("d", 50))
	}
	if err := os.MkdirAll(long, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(long, "a.php")
	if err := os.WriteFile(file, []byte("<?php"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := hostfs.NewReader(hostfs.OS())
	if data, err := r.Read(file); err != nil || string(data) != "<?php" {
		t.Errorf("Read of a %d-byte path = %q, %v", len(file), data, err)
	}
	if _, err := r.Read(file + "\x00.txt"); err == nil {
		t.Error("Read of a path with a NUL byte succeeded")
	}
}
