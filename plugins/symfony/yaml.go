package symfony

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/internal/yaml"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	keyParameters = "parameters"
	keyResource   = "resource"
	keyAbstract   = "abstract"
	keyTags       = "tags"
	keyName       = "name"
)

func (app *App) readServicesYAML(path, src string, aliases map[string]string) error {
	doc := yaml.Parse(src)
	if doc.Kind != yaml.Map && doc.Kind != yaml.Null {
		return fmt.Errorf(errYAML, path)
	}
	if params, ok := doc.Get(keyParameters); ok {
		for _, p := range params.Items {
			app.setParameter(p.Key, app.yamlValue(p.Value))
		}
	}
	services, ok := doc.Get(extension.ServicesKey)
	if !ok {
		return nil
	}
	for _, s := range services.Items {
		app.yamlService(strings.Clone(s.Key), s.Value, aliases)
	}
	return nil
}

func (app *App) yamlService(id string, def yaml.Node, aliases map[string]string) {
	if strings.HasPrefix(id, extension.PrivateServicePrefix) {
		return
	}
	if strings.HasSuffix(id, token.TextNamespaceSeparator) {
		if _, ok := def.Get(keyResource); ok {
			app.autowired = append(app.autowired, id)
		}
		return
	}
	switch def.Kind {
	case yaml.Null:
		app.services[id] = id
	case yaml.Plain, yaml.Quoted:
		if target, ok := strings.CutPrefix(def.Text, extension.ServiceReference); ok {
			aliases[id] = strings.Clone(strings.TrimPrefix(target, aliasOptionalTag))
		}
	case yaml.Map:
		if abstract, ok := def.Get(keyAbstract); ok && abstract.Text == token.TextTrue {
			return
		}
		if alias, ok := def.Get(extension.ServiceAliasKey); ok && alias.Text != token.TextNone {
			aliases[id] = strings.Clone(alias.Text)
			return
		}
		class := id
		if c, ok := def.Get(extension.ServiceClassKey); ok && c.Text != token.TextNone {
			class = strings.Clone(c.Text)
		}
		app.services[id] = class
		if tags, ok := def.Get(keyTags); ok {
			app.yamlTags(class, tags)
		}
	}
}

func (app *App) yamlValue(n yaml.Node) types.Type {
	switch n.Kind {
	case yaml.Null:
		return app.arena.Null()
	case yaml.Plain:
		return phpized(app.arena, n.Text)
	case yaml.Quoted:
		return textValue(app.arena, n.Text)
	case yaml.Map, yaml.Seq:
		entries := make([]entry, len(n.Items))
		for i, it := range n.Items {
			value := app.yamlValue(it.Value)
			if value.IsNil() {
				return types.Type{}
			}
			entries[i] = entry{key: it.Key, value: value}
		}
		return shape(app.arena, entries, n.Kind == yaml.Seq)
	}
	return types.Type{}
}

func (app *App) yamlTags(class string, tags yaml.Node) {
	for _, it := range tags.Items {
		tag := it.Value
		name := tag.Text
		if tag.Kind == yaml.Map {
			n, _ := tag.Get(keyName)
			name = n.Text
		}
		if name != handlerTag {
			continue
		}
		h := handler{class: class}
		if handles, ok := tag.Get(attrHandles); ok {
			h.message = strings.Clone(handles.Text)
		}
		if method, ok := tag.Get(attrMethod); ok {
			h.method = strings.Clone(method.Text)
		}
		app.handlers = append(app.handlers, h)
	}
}
