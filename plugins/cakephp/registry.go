package cakephp

import (
	"strings"

	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	cakeNamespace   = "Cake"
	dirModelTable   = `Model\Table`
	dirModelBehave  = `Model\Behavior`
	dirORMBehavior  = `ORM\Behavior`
	dirComponent    = `Controller\Component`
	dirHelper       = `View\Helper`
	dirModelEntity  = `Model\Entity`
	dirController   = `\Controller`
	suffixTable     = "Table"
	suffixBehavior  = "Behavior"
	suffixComponent = "Component"
	suffixHelper    = "Helper"
	suffixControl   = "Controller"
)

type registry uint8

const (
	tables registry = iota
	behaviors
	components
	helpers
	entities
)

type layout struct {
	dirs   []string
	suffix string
}

var layouts = [...]layout{
	tables:     {[]string{dirModelTable}, suffixTable},
	behaviors:  {[]string{dirModelBehave, dirORMBehavior}, suffixBehavior},
	components: {[]string{dirComponent}, suffixComponent},
	helpers:    {[]string{dirHelper}, suffixHelper},
	entities:   {[]string{dirModelEntity}, token.TextNone},
}

type registered struct {
	in   registry
	name string
}

func (r *resolver) lookup(in registry, name string) (string, bool) {
	key := registered{in, name}
	class, ok := r.names[key]
	if !ok {
		class = strings.Clone(r.find(in, name))
		key.name = strings.Clone(name)
		r.names[key] = class
	}
	return class, class != token.TextNone
}

func (r *resolver) find(in registry, name string) string {
	if strings.Contains(name, token.TextNamespaceSeparator) {
		return r.existing(name)
	}
	plugin, base := pluginSplit(name)
	prefixes := [...]string{r.app.namespace, cakeNamespace}
	candidates := prefixes[:]
	if plugin != token.TextNone {
		prefixes[0] = strings.ReplaceAll(plugin, textSlash, token.TextNamespaceSeparator)
		candidates = prefixes[:1]
	}
	l := layouts[in]
	for _, dir := range l.dirs {
		for _, prefix := range candidates {
			if class := r.existing(prefix + token.TextNamespaceSeparator + dir + token.TextNamespaceSeparator + base + l.suffix); class != token.TextNone {
				return class
			}
		}
	}
	return token.TextNone
}

func (r *resolver) existing(name string) string {
	class, _ := extension.Canonical(r.cb, name)
	return class
}
