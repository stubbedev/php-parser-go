package composer

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/token"
)

const installedFile = "installed.json"

type Package struct {
	Name  string
	Dir   string
	Extra json.RawMessage
}

type installedPackage struct {
	Name        string          `json:"name"`
	InstallPath string          `json:"install-path"`
	Extra       json.RawMessage `json:"extra"`
}

type installed []installedPackage

func (p *installed) UnmarshalJSON(data []byte) error {
	var current struct {
		Packages []installedPackage `json:"packages"`
	}
	if err := json.Unmarshal(data, &current); err == nil {
		*p = current.Packages
		return nil
	}
	var legacy []installedPackage
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	*p = legacy
	return nil
}

func Installed(fsys fs.FS, vendorDir string) ([]Package, error) {
	dir := filepath.Join(vendorDir, generatedDir)
	name := filepath.Join(dir, installedFile)
	data, err := hostfs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf(errReading, name, err)
	}
	var list installed
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf(errDecoding, name, err)
	}
	packages := make([]Package, len(list))
	for i, p := range list {
		pkgDir := filepath.Join(vendorDir, filepath.FromSlash(p.Name))
		if p.InstallPath != token.TextNone {
			pkgDir = resolve(dir, p.InstallPath)
		}
		packages[i] = Package{Name: p.Name, Dir: pkgDir, Extra: p.Extra}
	}
	return packages, nil
}
