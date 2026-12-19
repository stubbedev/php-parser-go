package doctrine

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/stubbedev/php-parser-go/internal/xmlattr"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	xmlExtension        = ".xml"
	xmlEntity           = "entity"
	xmlDocument         = "document"
	xmlMappedSuperclass = "mapped-superclass"
	xmlID               = "id"
	xmlField            = "field"
	xmlManyToOne        = "many-to-one"
	xmlOneToOne         = "one-to-one"
	xmlOneToMany        = "one-to-many"
	xmlManyToMany       = "many-to-many"
	xmlReferenceOne     = "reference-one"
	xmlEmbedOne         = "embed-one"
	xmlReferenceMany    = "reference-many"
	xmlEmbedMany        = "embed-many"
	xmlName             = "name"
	xmlFieldName        = "field-name"
	xmlFieldAttr        = "field"
	xmlType             = "type"
	xmlNullable         = "nullable"
	xmlEnumType         = "enum-type"
	xmlRepositoryClass  = "repository-class"
	xmlODMRoot          = "doctrine-mongo-mapping"
)

var xmlElements = map[string]roleKind{
	xmlEntity: roleEntity, xmlDocument: roleEntity, xmlMappedSuperclass: roleSuperclass,
	xmlID: roleID, xmlField: roleColumn,
	xmlManyToOne: roleToOne, xmlOneToOne: roleToOne, xmlReferenceOne: roleToOne, xmlEmbedOne: roleToOne,
	xmlOneToMany: roleToMany, xmlManyToMany: roleToMany, xmlReferenceMany: roleToMany, xmlEmbedMany: roleToMany,
}

func (m *Mapping) readXML(path, src string) error {
	d := xml.NewDecoder(strings.NewReader(src))
	var current entity
	kind := orm
	depth, at := 0, -1
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return phpfile.ParseError(path, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 && t.Name.Local == xmlODMRoot {
				kind = odm
			}
			role, known := xmlElements[t.Name.Local]
			switch {
			case !known:
			case role == roleEntity || role == roleSuperclass:
				class := xmlattr.Value(t, token.TextNone, xmlName)
				current = entity{
					class: class, manager: kind, superclass: role == roleSuperclass,
					repository: qualifyClass(namespaceOf(class), xmlattr.Value(t, token.TextNone, xmlRepositoryClass)),
				}
				at = depth
			case at >= 0 && depth == at+1:
				current.fields = append(current.fields, readXMLField(t, role, namespaceOf(current.class)))
			}
		case xml.EndElement:
			if depth == at {
				m.add(current)
				current, at = entity{}, -1
			}
			depth--
		}
	}
}

func readXMLField(t xml.StartElement, kind roleKind, namespace string) field {
	f := field{name: xmlattr.Value(t, token.TextNone, xmlName), typ: constRef{name: xmlattr.Value(t, token.TextNone, xmlType)}, nullable: xmlattr.Value(t, token.TextNone, xmlNullable) == token.TextTrue}
	switch kind {
	case roleID:
		if f.name == token.TextNone {
			f.name = xmlattr.Value(t, token.TextNone, xmlFieldName)
		}
		if f.name == token.TextNone {
			f.name = xmlID
		}
		if f.typ.name == token.TextNone {
			f.typ.name = idType
		}
	case roleColumn:
		if f.name == token.TextNone {
			f.name = xmlattr.Value(t, token.TextNone, xmlFieldName)
		}
		f.enum = qualifyClass(namespace, xmlattr.Value(t, token.TextNone, xmlEnumType))
	case roleToOne, roleToMany:
		f.link = toOne
		if kind == roleToMany {
			f.link = toMany
		}
		f.name = xmlattr.Value(t, token.TextNone, xmlFieldAttr)
	}
	return f
}
