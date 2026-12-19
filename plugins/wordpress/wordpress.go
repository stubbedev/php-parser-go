package wordpress

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/plugins/wordpress/internal/stubfile"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

//go:generate go run ./gen

//go:embed stubs
var stubs embed.FS

const (
	Scheme      = "wordpress://"
	coreMarker  = "wp-includes/plugin.php"
	wooMarker   = "includes/class-woocommerce.php"
	cliMarker   = "php/class-wp-cli.php"
	gzExtension = ".gz"
	noopFile    = "wp-admin/includes/noop.php"
	scriptsFile = "wp-admin/load-scripts.php"
	stylesFile  = "wp-admin/load-styles.php"
	setupFile   = "wp-admin/setup-config.php"
	sampleFile  = "wp-config-sample.php"
)

var standalone = [...]string{
	token.TextPathSeparator + noopFile, token.TextPathSeparator + scriptsFile, token.TextPathSeparator + stylesFile,
	token.TextPathSeparator + setupFile, token.TextPathSeparator + sampleFile,
}

type Packages uint8

const (
	Core Packages = 1 << iota
	WooCommerce
	WPCLI
)

type pkg struct {
	pkg    Packages
	marker string
	files  []string
}

var packages = [...]pkg{
	{Core, token.TextPathSeparator + coreMarker, []string{stubfile.Core, stubfile.Constants}},
	{WooCommerce, token.TextPathSeparator + wooMarker, []string{stubfile.WooCommerce}},
	{WPCLI, token.TextPathSeparator + cliMarker, []string{stubfile.WPCLI}},
}

type Stub struct {
	Path   string
	Source string
}

type Site struct {
	present  Packages
	excluded []string
	hooks    map[string]types.Type
	arena    *types.Arena
}

func Discover(fsys fs.FS, sources []string) (*Site, error) {
	s := &Site{hooks: map[string]types.Type{}, arena: types.NewArena()}
	var h hookScanner
	for _, p := range sources {
		slashed := filepath.ToSlash(p)
		for _, k := range packages {
			if strings.HasSuffix(slashed, k.marker) {
				s.present |= k.pkg
			}
		}
		for _, suffix := range standalone {
			if strings.HasSuffix(slashed, suffix) {
				s.excluded = append(s.excluded, p)
			}
		}
		src, err := hostfs.ReadString(fsys, p)
		if err != nil {
			return nil, phpfile.ReadError(p, err)
		}
		if err := h.scan(s, p, src); err != nil {
			return nil, err
		}
	}
	s.arena.Freeze()
	return s, nil
}

func (s *Site) Excludes() []string { return s.excluded }

func (s *Site) Stubs(want Packages) ([]Stub, error) {
	var out []Stub
	for _, k := range packages {
		if want&k.pkg == 0 || s.present&k.pkg != 0 {
			continue
		}
		for _, name := range k.files {
			src, err := embedded(name)
			if err != nil {
				return nil, err
			}
			out = append(out, Stub{Path: Scheme + strings.TrimSuffix(name, gzExtension), Source: src})
		}
	}
	return out, nil
}

func embedded(name string) (string, error) {
	src, err := genfile.PHP(stubs, path.Join(stubfile.Dir, name))
	if err != nil {
		return token.TextNone, fmt.Errorf(errEmbedded, name, err)
	}
	return src, nil
}

func mustEmbedded(name string) string {
	src, err := embedded(name)
	if err != nil {
		panic(err)
	}
	return src
}
