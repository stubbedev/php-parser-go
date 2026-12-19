package drupal

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	servicesKey    = "services"
	classKey       = "class"
	aliasKey       = "alias"
	parentKey      = "parent"
	factoryKey     = "factory"
	staticCall     = "::"
	serviceCall    = ":"
	itemPrefix     = "- "
	itemMarker     = "-"
	commentStart   = " #"
	nullValue      = "~"
	parameterMark  = "%"
	maxAliasDepth  = 16
	escapedQuote   = "''"
	singleQuote    = string(rune(token.CharSingleQuote))
	escapedSlash   = `\\`
	escapedDouble  = `\"`
	doubleQuote    = string(rune(token.CharDoubleQuote))
	serviceRefMark = string(rune(token.CharAt))
)

var doubleQuoted = strings.NewReplacer(escapedSlash, sep, escapedDouble, doubleQuote)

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
	if s.class == token.TextNone && s.factory.method == token.TextNone && strings.Contains(id, sep) {
		s.class = strings.TrimPrefix(id, sep)
	}
	if s.class == token.TextNone && s.factory.method == token.TextNone {
		return service{}, false
	}
	return service{class: s.class, factory: s.factory}, true
}

type yamlLine struct {
	indent int
	key    string
	value  string
	item   bool
}

func parseYAMLLine(line string) (yamlLine, bool) {
	line = strings.TrimRight(line, token.TextCRLF)
	content := strings.TrimLeft(line, string(rune(token.CharSpace)))
	if content == token.TextNone || content[0] == token.CharHash {
		return yamlLine{}, false
	}
	l := yamlLine{indent: len(line) - len(content)}
	if content == itemMarker || strings.HasPrefix(content, itemPrefix) {
		l.item, l.value = true, scalar(strings.TrimPrefix(content, itemMarker))
		return l, true
	}
	at := keyEnd(content)
	if at < 0 {
		return yamlLine{}, false
	}
	l.key, l.value = unquote(content[:at]), scalar(content[at+1:])
	return l, true
}

func keyEnd(s string) int {
	var quote byte
	for i := range len(s) {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == token.CharSingleQuote || c == token.CharDoubleQuote:
			quote = c
		case c == token.CharColon && (i+1 == len(s) || s[i+1] == token.CharSpace):
			return i
		}
	}
	return -1
}

func scalar(s string) string {
	s = strings.TrimSpace(s)
	if s == token.TextNone || s[0] == token.CharLeftBracket || s[0] == token.CharLeftBrace {
		return s
	}
	if s[0] == token.CharSingleQuote || s[0] == token.CharDoubleQuote {
		return s[:closingQuote(s)+1]
	}
	if at := strings.Index(s, commentStart); at >= 0 {
		s = strings.TrimSpace(s[:at])
	}
	return s
}

func closingQuote(s string) int {
	q := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == token.CharBackslash && q == token.CharDoubleQuote:
			i++
		case s[i] == q && q == token.CharSingleQuote && i+1 < len(s) && s[i+1] == q:
			i++
		case s[i] == q:
			return i
		}
	}
	return len(s) - 1
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return s
	}
	switch {
	case s[0] == token.CharSingleQuote && s[len(s)-1] == token.CharSingleQuote:
		return strings.ReplaceAll(s[1:len(s)-1], escapedQuote, singleQuote)
	case s[0] == token.CharDoubleQuote && s[len(s)-1] == token.CharDoubleQuote:
		return doubleQuoted.Replace(s[1 : len(s)-1])
	}
	return s
}

func splitFlow(s string) []string {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return nil
	}
	s = s[1 : len(s)-1]
	var parts []string
	var quote byte
	depth, start := 0, 0
	for i := range len(s) {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == token.CharSingleQuote || c == token.CharDoubleQuote:
			quote = c
		case c == token.CharLeftBracket || c == token.CharLeftBrace:
			depth++
		case c == token.CharRightBracket || c == token.CharRightBrace:
			depth--
		case c == token.CharComma && depth == 0:
			parts = append(parts, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	if rest := strings.TrimSpace(s[start:]); rest != token.TextNone {
		parts = append(parts, rest)
	}
	return parts
}

type serviceParser struct {
	out          map[string]service
	inServices   bool
	idIndent     int
	propIndent   int
	id           string
	current      service
	factoryItems []string
	inFactory    bool
}

func parseServices(src string, out map[string]service) {
	p := serviceParser{out: out}
	for line := range strings.Lines(src) {
		l, ok := parseYAMLLine(line)
		if ok {
			p.line(l)
		}
	}
	p.flush()
}

func (p *serviceParser) line(l yamlLine) {
	if l.indent == 0 {
		p.flush()
		p.inServices = !l.item && l.key == servicesKey
		p.idIndent = 0
		return
	}
	if !p.inServices {
		return
	}
	if p.idIndent == 0 {
		p.idIndent = l.indent
	}
	switch {
	case l.indent == p.idIndent && !l.item:
		p.flush()
		p.start(l.key, l.value)
	case l.indent < p.idIndent || p.id == token.TextNone:
	case p.inFactory && l.item:
		p.factoryItems = append(p.factoryItems, l.value)
	case !l.item && (p.propIndent == 0 || l.indent == p.propIndent):
		p.propIndent = l.indent
		p.property(l.key, l.value)
	}
}

func (p *serviceParser) start(id, value string) {
	if strings.HasPrefix(id, string(rune(token.CharUnderscore))) {
		return
	}
	p.id = id
	switch target := unquote(value); {
	case strings.HasPrefix(target, serviceRefMark):
		p.current.alias = target[len(serviceRefMark):]
	case value != token.TextNone && value[0] == token.CharLeftBrace:
		for _, pair := range splitFlow(value) {
			if at := keyEnd(pair); at >= 0 {
				p.property(unquote(pair[:at]), strings.TrimSpace(pair[at+1:]))
			}
		}
	}
}

func (p *serviceParser) property(key, value string) {
	p.endFactory()
	switch key {
	case classKey:
		if class := unquote(value); class != nullValue && !strings.HasPrefix(class, parameterMark) {
			p.current.class = strings.TrimPrefix(class, sep)
		}
	case aliasKey:
		p.current.alias = strings.TrimPrefix(unquote(value), serviceRefMark)
	case parentKey:
		p.current.parent = strings.TrimPrefix(unquote(value), serviceRefMark)
	case factoryKey:
		if value == token.TextNone {
			p.inFactory = true
			return
		}
		if value[0] == token.CharLeftBracket {
			p.current.factory = factoryOf(splitFlow(value))
			return
		}
		p.current.factory = factoryText(unquote(value))
	}
}

func factoryOf(items []string) factory {
	if len(items) != 2 {
		return factory{}
	}
	target, method := unquote(items[0]), unquote(items[1])
	if strings.HasPrefix(target, serviceRefMark) {
		return factory{service: target[len(serviceRefMark):], method: method}
	}
	return factory{class: strings.TrimPrefix(target, sep), method: method}
}

func factoryText(s string) factory {
	if class, method, ok := strings.Cut(s, staticCall); ok {
		return factory{class: strings.TrimPrefix(class, sep), method: method}
	}
	if svc, method, ok := strings.Cut(s, serviceCall); ok {
		return factory{service: strings.TrimPrefix(svc, serviceRefMark), method: method}
	}
	return factory{}
}

func (p *serviceParser) endFactory() {
	if p.inFactory {
		p.current.factory = factoryOf(p.factoryItems)
	}
	p.inFactory, p.factoryItems = false, p.factoryItems[:0]
}

func (p *serviceParser) flush() {
	p.endFactory()
	if p.id != token.TextNone {
		p.out[p.id] = p.current
	}
	p.id, p.current, p.propIndent = token.TextNone, service{}, 0
}
