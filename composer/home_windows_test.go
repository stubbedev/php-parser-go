package composer_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/composer"
)

func TestHome(t *testing.T) {
	checkLocations(t, []location{
		{"appdata", withGlobal("/Users/u/AppData/Roaming/Composer/config.json", `{"config": {"vendor-dir": "roaming"}}`), map[string]string{"APPDATA": "/Users/u/AppData/Roaming"}, "roaming", composer.Manifest, ""},
		{"user profile", withGlobal("/unused/config.json", "{}", `{"config": {"vendor-dir": "~/deps"}}`), map[string]string{"USERPROFILE": "/Users/u"}, "/Users/u/deps", composer.Manifest, ""},
		{"home alias", withGlobal("/unused/config.json", "{}", `{"config": {"vendor-dir": "$HOME/deps"}}`), map[string]string{"USERPROFILE": "/Users/u"}, "/Users/u/deps", composer.Manifest, ""},
		{"percent", withGlobal("/unused/config.json", "{}", `{"config": {"vendor-dir": "%SHARED%\\deps"}}`), map[string]string{"SHARED": "/srv"}, "/srv/deps", composer.Manifest, ""},
		{"backslashes", withGlobal("/unused/config.json", "{}", `{"config": {"vendor-dir": "lib\\deps"}}`), nil, "lib/deps", composer.Manifest, ""},
	})
}
