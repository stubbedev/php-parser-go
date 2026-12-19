package cakephp

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	pluralIes      = "ies"
	singularY      = "y"
	pluralEs       = "es"
	pluralS        = "s"
	doubleS        = "ss"
	suffixUs       = "us"
	textUnderscore = string(rune(token.CharUnderscore))
	textBackslash  = string(rune(token.CharBackslash))
	textSlash      = string(rune(token.CharSlash))
	textDot        = string(rune(token.CharDot))
	pluralSses     = "sses"
	pluralXes      = "xes"
	pluralChes     = "ches"
	pluralShes     = "shes"
	pluralUses     = "uses"
)

var esPlurals = [...]string{pluralSses, pluralXes, pluralChes, pluralShes, pluralUses}

func singular(word string) string {
	if stem, ok := strings.CutSuffix(word, pluralIes); ok {
		return stem + singularY
	}
	for _, plural := range esPlurals {
		if strings.HasSuffix(word, plural) {
			return word[:len(word)-len(pluralEs)]
		}
	}
	if strings.HasSuffix(word, doubleS) || strings.HasSuffix(word, suffixUs) {
		return word
	}
	return strings.TrimSuffix(word, pluralS)
}

func underscore(camel string) string {
	var b strings.Builder
	b.Grow(len(camel) + len(camel)/4)
	for i := range len(camel) {
		c := camel[i]
		if c >= token.CharUpperA && c <= token.CharUpperZ {
			if i > 0 {
				b.WriteByte(token.CharUnderscore)
			}
			c = token.LowerASCII(c)
		}
		b.WriteByte(c)
	}
	return b.String()
}

func pluginSplit(name string) (plugin, base string) {
	plugin, base, ok := strings.Cut(name, textDot)
	if !ok {
		return token.TextNone, name
	}
	return plugin, base
}

func shortName(class string) string {
	return class[strings.LastIndexByte(class, token.CharBackslash)+1:]
}
