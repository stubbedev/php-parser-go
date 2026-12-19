//go:build !windows

package composer_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/composer"
)

func TestHome(t *testing.T) {
	checkLocations(t, []location{
		{"global xdg", withGlobal("/home/u/.config/composer/config.json", `{"config": {"vendor-dir": "xdg"}}`), map[string]string{"HOME": "/home/u"}, "xdg", composer.Manifest, ""},
		{"global xdg env", withGlobal("/cfg/composer/config.json", `{"config": {"vendor-dir": "xdg-env"}}`), map[string]string{"HOME": "/home/u", "XDG_CONFIG_HOME": "/cfg"}, "xdg-env", composer.Manifest, ""},
		{"global legacy", withGlobal("/home/u/.composer/config.json", `{"config": {"vendor-dir": "legacy"}}`), map[string]string{"HOME": "/home/u"}, "legacy", composer.Manifest, ""},
		{"no home", withGlobal("/home/u/.composer/config.json", `{"config": {"vendor-dir": "legacy"}}`), nil, "vendor", composer.Manifest, ""},
	})
}
