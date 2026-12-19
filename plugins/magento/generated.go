package magento

import (
	"cmp"
	"fmt"
	"iter"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	factorySuffix            = "Factory"
	proxySuffix              = `\Proxy`
	interceptorSuffix        = `\Interceptor`
	extensionSuffix          = "Extension"
	extensionInterfaceSuffix = extensionSuffix + interfaceSuffix
	searchResultsSuffix      = "SearchResults"
	interfaceSuffix          = "Interface"
	extensionMethod          = "getExtensionAttributes"
	typeSeparators           = "|&?() "
	nullableDoc              = "|null"
	headerTemplate           = "<?php\n\nnamespace %s;\n\n"
	factoryTemplate          = "class %s\n{\n    public function __construct(\\%s $objectManager, string $instanceName = \\%s::class)\n    {\n    }\n\n    public function create(array $data = []): \\%s\n    {\n    }\n"
	subclassTemplate         = "class %s extends \\%s implements \\%s\n{\n"
	implementingTemplate     = "class %s implements \\%s, \\%s\n{\n"
	interfaceTemplate        = "interface %s extends \\%s\n{\n"
	getterTemplate           = "    /**\n     * @return %s%s\n     */\n    public function get%s()"
	setterTemplate           = "    /**\n     * @param %s $%s\n     * @return $this\n     */\n    public function set%s($%s)"
	abstractEnd              = ";\n\n"
	bodyEnd                  = "\n    {\n    }\n\n"
	classEnd                 = "}\n"
)

type kind uint8

const (
	factory kind = iota
	proxy
	interceptor
	extensionInterface
	extensionClass
	searchResults
)

type class struct {
	kind     kind
	name     string
	base     string
	baseKind symbols.ClassKind
}

type baseRule uint8

const (
	anyBase baseRule = iota
	classBase
	extensibleBase
	searchResultsBase
)

type spec struct {
	suffix   string
	declares symbols.ClassKind
	requires string
	base     baseRule
	render   func(app *App, dst []byte, c class, short string) []byte
}

var specs = [...]spec{
	factory:            {suffix: factorySuffix, declares: symbols.Class, base: anyBase, render: renderFactory},
	proxy:              {suffix: proxySuffix, declares: symbols.Class, base: anyBase, render: renderProxy},
	interceptor:        {suffix: interceptorSuffix, declares: symbols.Class, base: classBase, render: renderInterceptor},
	extensionInterface: {suffix: extensionInterfaceSuffix, declares: symbols.Interface, base: extensibleBase, render: renderExtensionInterface},
	extensionClass:     {suffix: extensionSuffix, declares: symbols.Class, requires: interfaceSuffix, base: extensibleBase, render: renderExtension},
	searchResults:      {suffix: searchResultsSuffix, declares: symbols.Class, base: searchResultsBase, render: renderSearchResults},
}

func shapeOf(name string) (kind, string, bool) {
	for k, s := range specs {
		if stem, ok := strings.CutSuffix(name, s.suffix); ok && stem != token.TextNone {
			return kind(k), stem, true
		}
	}
	return 0, token.TextNone, false
}

type Source struct {
	Path string
	Src  string
}

type resolution struct {
	class class
	ok    bool
}

type generator struct {
	index    *project.Index
	resolved map[string]resolution
	seen     map[string]bool
	classes  []class
	key      []byte
}

func (app *App) Generate(index *project.Index, names iter.Seq[string]) []Source {
	g := &generator{index: index, resolved: map[string]resolution{}, seen: map[string]bool{}}
	for name := range names {
		g.enqueue(name)
	}
	slices.SortFunc(g.classes, func(a, b class) int { return cmp.Compare(a.name, b.name) })
	return app.render(g.classes)
}

func (g *generator) enqueue(name string) {
	name = className(name)
	if _, _, ok := shapeOf(name); !ok {
		return
	}
	g.key = token.AppendLowerASCII(g.key[:0], name)
	if g.seen[string(g.key)] {
		return
	}
	g.seen[string(g.key)] = true
	if _, ok := g.index.Class(name); ok {
		return
	}
	c, ok := g.resolve(name)
	if !ok {
		return
	}
	g.classes = append(g.classes, c)
	g.enqueue(c.base)
	if s := specs[c.kind]; s.requires != token.TextNone {
		g.enqueue(c.name + s.requires)
	}
}

func (g *generator) resolve(name string) (class, bool) {
	key := token.ToLowerASCII(name)
	if r, ok := g.resolved[key]; ok {
		return r.class, r.ok
	}
	g.resolved[key] = resolution{}
	k, stem, ok := shapeOf(name)
	if !ok {
		return class{}, false
	}
	base, ok := g.base(specs[k].base, name, stem)
	baseKind, _ := g.kindOf(base)
	r := resolution{class{kind: k, name: strings.Clone(name), base: base, baseKind: baseKind}, ok}
	g.resolved[key] = r
	return r.class, r.ok
}

func (g *generator) kindOf(name string) (symbols.ClassKind, bool) {
	if decl, ok := g.index.Class(name); ok {
		return decl.Symbol.Kind(), true
	}
	c, ok := g.resolve(name)
	return specs[c.kind].declares, ok
}

func (g *generator) base(rule baseRule, name, stem string) (string, bool) {
	switch rule {
	case classBase:
		k, ok := g.kindOf(stem)
		return stem, ok && k == symbols.Class
	case extensibleBase:
		if k, ok := g.kindOf(stem + interfaceSuffix); ok && k == symbols.Interface {
			return stem + interfaceSuffix, true
		}
		_, ok := g.kindOf(stem)
		return stem, ok
	case searchResultsBase:
		k, ok := g.kindOf(name + interfaceSuffix)
		return name + interfaceSuffix, ok && k == symbols.Interface
	default:
		_, ok := g.kindOf(stem)
		return stem, ok
	}
}

func extensionInterfaceOf(name string) string {
	return strings.TrimSuffix(name, interfaceSuffix) + extensionInterfaceSuffix
}

func (app *App) render(classes []class) []Source {
	var buf []byte
	ends := make([]int, len(classes))
	for i, c := range classes {
		at := strings.LastIndexByte(c.name, token.CharBackslash)
		if at >= 0 {
			buf = fmt.Appendf(buf, headerTemplate, c.name[:at])
		}
		buf = specs[c.kind].render(app, buf, c, c.name[at+1:])
		buf = append(buf, classEnd...)
		ends[i] = len(buf)
	}
	all := string(buf)
	out := make([]Source, len(classes))
	start := 0
	for i, c := range classes {
		path := strings.ReplaceAll(c.name, token.TextNamespaceSeparator, token.TextPathSeparator) + token.TextSourceExtension
		out[i] = Source{Path: filepath.Join(app.generated, filepath.FromSlash(path)), Src: all[start:ends[i]]}
		start = ends[i]
	}
	return out
}

func renderFactory(_ *App, dst []byte, c class, short string) []byte {
	return fmt.Appendf(dst, factoryTemplate, short, classObjectManager, c.base, c.base)
}

func renderProxy(_ *App, dst []byte, c class, short string) []byte {
	if c.baseKind == symbols.Interface {
		return fmt.Appendf(dst, implementingTemplate, short, c.base, classNoninterceptable)
	}
	return fmt.Appendf(dst, subclassTemplate, short, c.base, classNoninterceptable)
}

func renderInterceptor(_ *App, dst []byte, c class, short string) []byte {
	return fmt.Appendf(dst, subclassTemplate, short, c.base, classInterceptor)
}

func renderSearchResults(_ *App, dst []byte, c class, short string) []byte {
	return fmt.Appendf(dst, subclassTemplate, short, classSearchResults, c.base)
}

func renderExtensionInterface(app *App, dst []byte, c class, short string) []byte {
	dst = fmt.Appendf(dst, interfaceTemplate, short, classExtensionAttrs)
	return app.accessors(dst, c.base, abstractEnd)
}

func renderExtension(app *App, dst []byte, c class, short string) []byte {
	dst = fmt.Appendf(dst, subclassTemplate, short, classSimpleObject, c.name+interfaceSuffix)
	return app.accessors(dst, c.base, bodyEnd)
}

func (app *App) accessors(dst []byte, base, end string) []byte {
	attributes := app.attributes[token.ToLowerASCII(base)]
	for _, a := range attributes {
		dst = append(fmt.Appendf(dst, getterTemplate, a.typ, nullableDoc, a.method), end...)
		dst = append(fmt.Appendf(dst, setterTemplate, a.typ, a.param, a.method, a.param), end...)
	}
	if len(attributes) == 0 {
		return dst
	}
	return dst[:len(dst)-1]
}

func (app *App) Referenced(index *project.Index, sources []string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, name := range app.referenced {
			if !yield(name) {
				return
			}
		}
		for _, path := range sources {
			t, ok := index.Table(path)
			if !ok {
				continue
			}
			for c := range t.Classes() {
				if !referencedBy(c, yield) {
					return
				}
			}
		}
	}
}

func referencedBy(c symbols.ClassSymbol, yield func(string) bool) bool {
	for m := range c.Members() {
		if m.Kind() != symbols.Method {
			continue
		}
		name := m.Name()
		if c.Kind() == symbols.Interface && token.EqualFoldASCII(name, extensionMethod) && !yield(extensionInterfaceOf(c.Name())) {
			return false
		}
		if !token.EqualFoldASCII(name, token.TextConstructor) {
			continue
		}
		for p := range m.Params() {
			if !classesIn(p.Type(), yield) {
				return false
			}
		}
	}
	return true
}

func classesIn(typ string, yield func(string) bool) bool {
	for typ != token.TextNone {
		end := strings.IndexAny(typ, typeSeparators)
		if end < 0 {
			end = len(typ)
		}
		name := className(typ[:end])
		if _, _, ok := shapeOf(name); ok && !yield(name) {
			return false
		}
		typ = typ[min(end+1, len(typ)):]
	}
	return true
}
