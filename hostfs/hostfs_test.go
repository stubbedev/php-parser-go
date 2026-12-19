package hostfs_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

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
