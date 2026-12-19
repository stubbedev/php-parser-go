package genfile

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	LicenseFile     = "LICENSE"
	archiveURL      = "https://codeload.github.com/%s/tar.gz/refs/tags/%s"
	archiveName     = "%s-%s.tar.gz"
	fetchTimeout    = 5 * time.Minute
	maxArchiveBytes = 64 << 20
	dirMode         = 0o750
	errFetch        = "fetching %s: %w"
	errStatus       = "fetching %s: %s"
	errChecksum     = "%s %s has SHA-256 %s, want %s"
	errArchive      = "reading the %s %s archive: %w"
	errCacheRead    = "reading the cached %s: %w"
	errCreate       = "creating %s: %w"
	errRemove       = "removing the stale %s: %w"
	errList         = "listing %s: %w"
	reportFile      = "%s %d bytes\n"
	errTooLarge     = "%s is larger than %d bytes"
	errMissing      = "%s %s has no %s"
	errCompress     = "compressing %s: %w"
	cacheFlag       = "cache"
	cacheUsage      = "directory holding the upstream archives; they are downloaded into it when missing"
)

type Archive struct {
	Repo    string
	Version string
	SHA256  string
	License string
}

type Files map[string][]byte

func mkdirAll(dir string) error {
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return fmt.Errorf(errCreate, dir, err)
	}
	return nil
}

func CacheFlag() *string { return flag.String(cacheFlag, token.TextNone, cacheUsage) }

func Compress(sources map[string]string, suffix string) (Files, error) {
	out := make(Files, len(sources))
	for name, src := range sources {
		data, err := Gzip([]byte(src))
		if err != nil {
			return nil, fmt.Errorf(errCompress, name, err)
		}
		out[name+suffix] = data
	}
	return out, nil
}

func WriteDir(dir string, files Files, log io.Writer) error {
	if err := mkdirAll(dir); err != nil {
		return err
	}
	existing, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf(errList, dir, err)
	}
	for _, e := range existing {
		if _, keep := files[e.Name()]; !keep {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return fmt.Errorf(errRemove, e.Name(), err)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		path := filepath.Join(dir, name)
		if err := Write(path, files[name]); err != nil {
			return err
		}
		fmt.Fprintf(log, reportFile, path, len(files[name]))
	}
	return nil
}

func (a Archive) Missing(name string) error { return fmt.Errorf(errMissing, a.Repo, a.Version, name) }

func (a Archive) url() string { return fmt.Sprintf(archiveURL, a.Repo, a.Version) }

func (a Archive) fileName() string { return fmt.Sprintf(archiveName, path.Base(a.Repo), a.Version) }

func (a Archive) Load(ctx context.Context, cacheDir string, keep func(rel string) bool) (Files, error) {
	data, err := a.bytes(ctx, cacheDir)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != a.SHA256 {
		return nil, fmt.Errorf(errChecksum, a.Repo, a.Version, got, a.SHA256)
	}
	files, err := untar(data, keep)
	if err != nil {
		return nil, fmt.Errorf(errArchive, a.Repo, a.Version, err)
	}
	return files, nil
}

func (a Archive) bytes(ctx context.Context, cacheDir string) (_ []byte, err error) {
	if cacheDir == token.TextNone {
		return a.fetch(ctx)
	}
	if err := mkdirAll(cacheDir); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(cacheDir)
	if err != nil {
		return nil, fmt.Errorf(errCacheRead, cacheDir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	data, err := root.ReadFile(a.fileName())
	if err == nil {
		return data, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf(errCacheRead, a.fileName(), err)
	}
	if data, err = a.fetch(ctx); err != nil {
		return nil, err
	}
	return data, Write(filepath.Join(cacheDir, a.fileName()), data)
}

func (a Archive) fetch(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.url(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf(errFetch, a.url(), err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(errFetch, a.url(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(errStatus, a.url(), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf(errFetch, a.url(), err)
	}
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf(errTooLarge, a.url(), maxArchiveBytes)
	}
	return data, nil
}

func untar(data []byte, keep func(string) bool) (_ Files, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, zr.Close()) }()
	files := Files{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, rel, ok := strings.Cut(h.Name, token.TextPathSeparator)
		if !ok || !keep(rel) {
			continue
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[rel] = body
	}
}
