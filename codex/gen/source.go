package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	phpstanRepo     = "phpstan/phpstan-src"
	phpstanVersion  = "2.4.0"
	phpstanSHA256   = "984f3458ba8ae5c0af75fab49ae37936cb57fbcd18efb5eefedbae2563a2e473"
	phpstanLicense  = "MIT"
	stormRepo       = "JetBrains/phpstorm-stubs"
	stormVersion    = "v2026.3.1"
	stormSHA256     = "bc314b51f35ac93d741d2d6ab076514554a2a53462f67eb7b02955f1171d1762"
	stormLicense    = "Apache-2.0"
	archiveURL      = "https://codeload.github.com/%s/tar.gz/refs/tags/%s"
	archiveName     = "%s-%s.tar.gz"
	fetchTimeout    = 5 * time.Minute
	maxArchiveBytes = 64 << 20
	licenseFile     = "LICENSE"
	errFetch        = "fetching %s: %w"
	errStatus       = "fetching %s: %s"
	errChecksum     = "%s %s has SHA-256 %s, want %s"
	errArchive      = "reading the %s %s archive: %w"
	errCacheRead    = "reading the cached %s: %w"
	errTooLarge     = "%s is larger than %d bytes"
)

type source struct {
	repo    string
	version string
	sum     string
	license string
	keep    func(path string) bool
}

var (
	phpstan = source{repo: phpstanRepo, version: phpstanVersion, sum: phpstanSHA256, license: phpstanLicense, keep: keepPHPStan}
	storm   = source{repo: stormRepo, version: stormVersion, sum: stormSHA256, license: stormLicense, keep: keepStorm}
)

func (s source) url() string { return fmt.Sprintf(archiveURL, s.repo, s.version) }

func (s source) fileName() string { return fmt.Sprintf(archiveName, path.Base(s.repo), s.version) }

type archive map[string][]byte

func (s source) load(ctx context.Context, cacheDir string) (archive, error) {
	data, err := s.bytes(ctx, cacheDir)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != s.sum {
		return nil, fmt.Errorf(errChecksum, s.repo, s.version, got, s.sum)
	}
	files, err := untar(data, s.keep)
	if err != nil {
		return nil, fmt.Errorf(errArchive, s.repo, s.version, err)
	}
	return files, nil
}

func (s source) bytes(ctx context.Context, cacheDir string) (_ []byte, err error) {
	if cacheDir == token.TextNone {
		return s.fetch(ctx)
	}
	if err := os.MkdirAll(cacheDir, dirMode); err != nil {
		return nil, fmt.Errorf(errCreate, cacheDir, err)
	}
	root, err := os.OpenRoot(cacheDir)
	if err != nil {
		return nil, fmt.Errorf(errCacheRead, cacheDir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	data, err := root.ReadFile(s.fileName())
	if err == nil {
		return data, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf(errCacheRead, s.fileName(), err)
	}
	if data, err = s.fetch(ctx); err != nil {
		return nil, err
	}
	return data, genfile.Write(filepath.Join(cacheDir, s.fileName()), data)
}

func (s source) fetch(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf(errFetch, s.url(), err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(errFetch, s.url(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(errStatus, s.url(), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf(errFetch, s.url(), err)
	}
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf(errTooLarge, s.url(), maxArchiveBytes)
	}
	return data, nil
}

func untar(data []byte, keep func(string) bool) (_ archive, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, zr.Close()) }()
	files := archive{}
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
