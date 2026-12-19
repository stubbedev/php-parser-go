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
	"slices"
	"strings"
	"time"

	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	wordpressRepo      = "php-stubs/wordpress-stubs"
	wordpressVersion   = "v7.2.0"
	wordpressSHA256    = "d3db83a1607da175d16307bdaa20c1ee1ccede170fd0dc83f3c7083e4040822d"
	woocommerceRepo    = "php-stubs/woocommerce-stubs"
	woocommerceVersion = "v11.4.1"
	woocommerceSHA256  = "4d4aec086e6ead91da288875b95070d39d94914f82fd52d5e9243098e0f4f05a"
	wpcliRepo          = "php-stubs/wp-cli-stubs"
	wpcliVersion       = "v3.0.0"
	wpcliSHA256        = "1007dd6e06a386c056c762640d68d2b7ef77e58fccca37689df62f1c0a57d2a8"
	extensionRepo      = "szepeviktor/phpstan-wordpress"
	extensionVersion   = "v2.0.3"
	extensionSHA256    = "8b67719421134e74774c9360b905161c64ec34776cf335275e5f1e5132b03d7c"
	mitLicense         = "MIT"
	wordpressStubs     = "wordpress-stubs.php"
	woocommerceStubs   = "woocommerce-stubs.php"
	woocommercePackage = "woocommerce-packages-stubs.php"
	wpcliStubs         = "wp-cli-stubs.php"
	wpcliCommands      = "wp-cli-commands-stubs.php"
	wpcliI18n          = "wp-cli-i18n-stubs.php"
	wpcliTools         = "wp-cli-tools-stubs.php"
	bootstrapFile      = "bootstrap.php"
	extensionConfig    = "extension.neon"
	licenseFile        = "LICENSE"
	archiveURL         = "https://codeload.github.com/%s/tar.gz/refs/tags/%s"
	archiveName        = "%s-%s.tar.gz"
	fetchTimeout       = 5 * time.Minute
	maxArchiveBytes    = 64 << 20
	dirMode            = 0o750
	errFetch           = "fetching %s: %w"
	errStatus          = "fetching %s: %s"
	errChecksum        = "%s %s has SHA-256 %s, want %s"
	errArchive         = "reading the %s %s archive: %w"
	errCacheRead       = "reading the cached %s: %w"
	errCreate          = "creating %s: %w"
	errTooLarge        = "%s is larger than %d bytes"
	errMissing         = "the %s %s archive has no %s"
)

type source struct {
	repo    string
	version string
	sum     string
	license string
	files   []string
}

var (
	wordpress   = source{wordpressRepo, wordpressVersion, wordpressSHA256, mitLicense, []string{wordpressStubs}}
	woocommerce = source{woocommerceRepo, woocommerceVersion, woocommerceSHA256, mitLicense, []string{woocommerceStubs, woocommercePackage}}
	wpcli       = source{wpcliRepo, wpcliVersion, wpcliSHA256, mitLicense, []string{wpcliStubs, wpcliCommands, wpcliI18n, wpcliTools}}
	extension   = source{extensionRepo, extensionVersion, extensionSHA256, mitLicense, []string{bootstrapFile, extensionConfig}}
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
	files, err := untar(data, func(name string) bool { return name == licenseFile || slices.Contains(s.files, name) })
	if err != nil {
		return nil, fmt.Errorf(errArchive, s.repo, s.version, err)
	}
	for _, name := range append([]string{licenseFile}, s.files...) {
		if _, ok := files[name]; !ok {
			return nil, fmt.Errorf(errMissing, s.repo, s.version, name)
		}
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
