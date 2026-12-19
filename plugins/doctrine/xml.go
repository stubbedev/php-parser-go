package doctrine

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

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
			return fmt.Errorf(errParsing, path, err)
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
				class := attr(t, xmlName)
				current = entity{
					class: class, manager: kind, superclass: role == roleSuperclass,
					repository: qualifyClass(namespaceOf(class), attr(t, xmlRepositoryClass)),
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
	f := field{name: attr(t, xmlName), typ: constRef{name: attr(t, xmlType)}, nullable: attr(t, xmlNullable) == token.TextTrue}
	switch kind {
	case roleID:
		if f.name == token.TextNone {
			f.name = attr(t, xmlFieldName)
		}
		if f.name == token.TextNone {
			f.name = xmlID
		}
		if f.typ.name == token.TextNone {
			f.typ.name = idType
		}
	case roleColumn:
		if f.name == token.TextNone {
			f.name = attr(t, xmlFieldName)
		}
		f.enum = qualifyClass(namespace, attr(t, xmlEnumType))
	case roleToOne, roleToMany:
		f.link = toOne
		if kind == roleToMany {
			f.link = toMany
		}
		f.name = attr(t, xmlFieldAttr)
	}
	return f
}

func attr(t xml.StartElement, name string) string {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return token.TextNone
}
