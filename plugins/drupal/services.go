package drupal

import (
	"strings"

	"github.com/stubbedev/php-parser-go/internal/yaml"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	parentKey     = "parent"
	factoryKey    = "factory"
	serviceCall   = ":"
	maxAliasDepth = 16
	factoryParts  = 2
)

type factory struct {
	service string
	class   string
	method  string
}

type service struct {
	class   string
	alias   string
	parent  string
	factory factory
}

func readServices(files reader, paths []string) (map[string]service, error) {
	services := map[string]service{}
	for _, path := range paths {
		src, err := files.read(path)
		if err != nil {
			return nil, err
		}
		parseServices(strings.Clone(src), services)
	}
	for id := range services {
		if s, ok := resolveService(services, id, 0); ok {
			services[id] = s
			continue
		}
		delete(services, id)
	}
	return services, nil
}

func resolveService(raw map[string]service, id string, depth int) (service, bool) {
	s, ok := raw[id]
	if !ok || depth > maxAliasDepth {
		return service{}, false
	}
	if s.alias != token.TextNone {
		return resolveService(raw, s.alias, depth+1)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone && s.parent != token.TextNone {
		return resolveService(raw, s.parent, depth+1)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone && strings.Contains(id, token.TextNamespaceSeparator) {
		s.class = strings.TrimPrefix(id, token.TextNamespaceSeparator)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone {
		return service{}, false
	}
	return service{class: s.class, factory: s.factory}, true
}

func parseServices(src string, out map[string]service) {
	services, ok := yaml.Parse(src).Get(extension.ServicesKey)
	if !ok {
		return
	}
	for _, it := range services.Items {
		if !strings.HasPrefix(it.Key, extension.PrivateServicePrefix) {
			out[it.Key] = serviceOf(it.Value)
		}
	}
}

func serviceOf(def yaml.Node) service {
	switch def.Kind {
	case yaml.Plain, yaml.Quoted:
		if target, ok := strings.CutPrefix(def.Text, extension.ServiceReference); ok {
			return service{alias: target}
		}
	case yaml.Map:
		var s service
		for _, it := range def.Items {
			s.set(it.Key, it.Value)
		}
		return s
	}
	return service{}
}

func (s *service) set(key string, value yaml.Node) {
	switch key {
	case extension.ServiceClassKey:
		if class := value.Text; class != token.TextNone && !strings.HasPrefix(class, extension.ParameterMark) {
			s.class = strings.TrimPrefix(class, token.TextNamespaceSeparator)
		}
	case extension.ServiceAliasKey:
		s.alias = strings.TrimPrefix(value.Text, extension.ServiceReference)
	case parentKey:
		s.parent = strings.TrimPrefix(value.Text, extension.ServiceReference)
	case factoryKey:
		if value.Kind == yaml.Seq {
			s.factory = factoryOf(value.Items)
			return
		}
		s.factory = factoryText(value.Text)
	}
}

func factoryOf(items []yaml.Item) factory {
	if len(items) != factoryParts {
		return factory{}
	}
	target, method := items[0].Value.Text, items[1].Value.Text
	if service, ok := strings.CutPrefix(target, extension.ServiceReference); ok {
		return factory{service: service, method: method}
	}
	return factory{class: strings.TrimPrefix(target, token.TextNamespaceSeparator), method: method}
}

func factoryText(s string) factory {
	if class, method, ok := strings.Cut(s, token.TextDoubleColon); ok {
		return factory{class: strings.TrimPrefix(class, token.TextNamespaceSeparator), method: method}
	}
	if svc, method, ok := strings.Cut(s, serviceCall); ok {
		return factory{service: strings.TrimPrefix(svc, extension.ServiceReference), method: method}
	}
	return factory{}
}
