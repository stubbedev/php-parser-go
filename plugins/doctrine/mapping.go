package doctrine

import (
	"io/fs"
	"strings"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

type manager uint8

const (
	orm manager = iota
	odm
)

type link uint8

const (
	scalarField link = iota
	toOne
	toMany
)

type constRef struct {
	class, name string
}

type field struct {
	name     string
	typ      constRef
	enum     string
	link     link
	nullable bool
}

type entity struct {
	class      string
	repository string
	manager    manager
	superclass bool
	fields     []field
}

type Mapping struct {
	entities []entity
}

func Discover(fsys fs.FS, sources []string) (*Mapping, error) {
	m := &Mapping{}
	for _, path := range sources {
		if err := m.read(fsys, path); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (m *Mapping) read(fsys fs.FS, path string) error {
	src, err := hostfs.ReadString(fsys, path)
	if err != nil {
		return phpfile.ReadError(path, err)
	}
	if hostfs.HasSuffix(path, xmlExtension) {
		return m.readXML(path, src)
	}
	if !declaresMapping(src) {
		return nil
	}
	return m.readSource(path, src)
}

var classMarkers = [...]string{markerEntity, markerMappedSuperclass, markerDocument}

func declaresMapping(src string) bool {
	if !strings.Contains(src, nsORMNeedle) && !strings.Contains(src, nsODMNeedle) {
		return false
	}
	for _, marker := range classMarkers {
		for i := 0; ; {
			at := strings.Index(src[i:], marker)
			if at < 0 {
				break
			}
			at += i
			if markerStart(src, at) {
				return true
			}
			i = at + len(marker)
		}
	}
	return false
}

func markerStart(src string, at int) bool {
	for at > 0 && nameByte(src[at-1]) {
		at--
	}
	for at > 0 && src[at-1] == token.CharSpace {
		at--
	}
	if at == 0 {
		return false
	}
	switch src[at-1] {
	case token.CharAt, token.CharLeftBracket, token.CharComma:
		return true
	}
	return false
}

func (m *Mapping) add(e entity) {
	if e.class == token.TextNone {
		return
	}
	m.entities = append(m.entities, e)
}

func qualifyClass(namespace, class string) string {
	if class == token.TextNone {
		return token.TextNone
	}
	return qualify(namespace, class)
}

func namespaceOf(class string) string {
	namespace, _, found := strings.CutLast(class, token.TextNamespaceSeparator)
	if !found {
		return token.TextNone
	}
	return namespace
}

func qualify(namespace, class string) string {
	if namespace == token.TextNone || strings.Contains(class, token.TextNamespaceSeparator) {
		return strings.TrimPrefix(class, token.TextNamespaceSeparator)
	}
	return namespace + token.TextNamespaceSeparator + class
}
