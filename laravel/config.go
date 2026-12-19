package laravel

import (
	"path/filepath"

	"github.com/stubbedev/php-parser-go/composer"
)

func ConfigPaths(autoload *composer.Autoload, frameworkDir, name string) [2]string {
	return [...]string{filepath.Join(autoload.Dir(), configDir, name), filepath.Join(frameworkDir, configDir, name)}
}
