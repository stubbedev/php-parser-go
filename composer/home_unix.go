//go:build !windows

package composer

import (
	"path/filepath"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	xdgConfigEnv   = "XDG_CONFIG_HOME"
	xdgConfigDir   = ".config"
	xdgComposerDir = "composer"
	legacyHomeDir  = ".composer"
)

func (l loader) userDir() (string, bool) { return l.env(userHomeEnv) }

func (l loader) envValue(name string) string {
	v, _ := l.env(name)
	return v
}

func (l loader) defaultHome() (string, bool) {
	user, ok := l.userDir()
	if !ok {
		return token.TextNone, false
	}
	xdg, ok := l.env(xdgConfigEnv)
	if !ok {
		xdg = filepath.Join(user, xdgConfigDir)
	}
	for _, dir := range []string{filepath.Join(xdg, xdgComposerDir), filepath.Join(user, legacyHomeDir)} {
		if hostfs.IsDir(l.host.FS, dir) {
			return dir, true
		}
	}
	return token.TextNone, false
}
