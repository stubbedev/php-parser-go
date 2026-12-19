package consteval

import (
	"path"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	separator  = token.TextPathSeparator
	currentDir = token.TextCurrentDir
	parentDir  = token.TextParentDir
)

func dirname(v Value, levels int64) (Value, bool) {
	for range levels {
		switch v.kind {
		case ThisFile:
			v = pathValue(currentDir)
		case Path:
			v = pathValue(path.Join(v.text, parentDir))
		case String:
			v = stringValue(dirnameText(v.text))
		default:
			return Value{}, false
		}
	}
	return v, true
}

func dirnameText(s string) string {
	if s == token.TextNone {
		return token.TextNone
	}
	end := trimSeparators(s, len(s))
	if end == 0 {
		return separator
	}
	end = strings.LastIndex(s[:end], separator) + 1
	if end == 0 {
		return currentDir
	}
	end = trimSeparators(s, end)
	if end == 0 {
		return separator
	}
	return s[:end]
}

func trimSeparators(s string, end int) int {
	for end > 0 && s[end-1] == separator[0] {
		end--
	}
	return end
}

func appendToPath(dir, suffix string) (Value, bool) {
	if suffix == token.TextNone {
		return pathValue(dir), true
	}
	if !strings.HasPrefix(suffix, separator) && !takesName(dir) {
		return Value{}, false
	}
	joined := path.Clean(dir + suffix)
	if strings.HasSuffix(suffix, separator) {
		joined += separator
	}
	return pathValue(joined), true
}

func takesName(p string) bool {
	if strings.HasSuffix(p, separator) {
		return true
	}
	last := p[strings.LastIndex(p, separator)+1:]
	return last != currentDir && last != parentDir
}
