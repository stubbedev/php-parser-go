package magento

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/internal/xmlattr"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	diFile         = "di.xml"
	attributesFile = "extension_attributes.xml"
	preferenceTag  = "preference"
	extensionTag   = "extension_attributes"
	attributeTag   = "attribute"
	forAttr        = "for"
	typeAttr       = "type"
	codeAttr       = "code"
	xsiSpace       = "xsi"
	objectType     = "object"
	xmlInteger     = "integer"
	xmlBoolean     = "boolean"
	xmlDouble      = "double"
	listSuffix     = "[]"
)

func readConfig(fsys fs.FS, etc string) (config, error) {
	var c config
	err := errors.Join(
		readXML(fsys, filepath.Join(etc, diFile), c.di),
		readXML(fsys, filepath.Join(etc, attributesFile), c.extensionAttributes),
	)
	return c, err
}

func readXML(fsys fs.FS, path string, read func(*xml.Decoder) error) error {
	data, err := hostfs.ReadFile(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return phpfile.ReadError(path, err)
	}
	if err := read(xml.NewDecoder(bytes.NewReader(data))); err != nil {
		return fmt.Errorf(errDecoding, path, err)
	}
	return nil
}

func tokens(d *xml.Decoder, visit func(xml.Token)) error {
	for {
		t, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		visit(t)
	}
}

func (c *config) di(d *xml.Decoder) error {
	object := false
	return tokens(d, func(t xml.Token) {
		switch t := t.(type) {
		case xml.StartElement:
			object = xmlattr.Value(t, xsiSpace, typeAttr) == objectType
			if t.Name.Local == preferenceTag {
				c.preferences = append(c.preferences, preference{of: className(xmlattr.Value(t, token.TextNone, forAttr)), typ: className(xmlattr.Value(t, token.TextNone, typeAttr))})
				c.referenced = append(c.referenced, c.preferences[len(c.preferences)-1].typ)
			}
		case xml.CharData:
			if !object {
				return
			}
			if name := className(string(bytes.TrimSpace(t))); name != token.TextNone {
				c.referenced = append(c.referenced, name)
			}
		case xml.EndElement:
			object = false
		}
	})
}

func (c *config) extensionAttributes(d *xml.Decoder) error {
	return tokens(d, func(t xml.Token) {
		start, ok := t.(xml.StartElement)
		if !ok {
			return
		}
		switch start.Name.Local {
		case extensionTag:
			c.extensions = append(c.extensions, extension{of: className(xmlattr.Value(start, token.TextNone, forAttr))})
		case attributeTag:
			if len(c.extensions) == 0 {
				return
			}
			if a, ok := parseAttribute(xmlattr.Value(start, token.TextNone, codeAttr), xmlattr.Value(start, token.TextNone, typeAttr)); ok {
				e := &c.extensions[len(c.extensions)-1]
				e.attributes = append(e.attributes, a)
			}
		}
	})
}

func className(name string) string { return strings.TrimPrefix(name, token.TextNamespaceSeparator) }

func parseAttribute(code, typ string) (attribute, bool) {
	method := camel(code)
	if method == token.TextNone || typ == token.TextNone {
		return attribute{}, false
	}
	param := string(unicode.ToLower(rune(method[0]))) + method[1:]
	return attribute{method: method, param: param, typ: docType(typ)}, true
}

func camel(code string) string {
	var b strings.Builder
	b.Grow(len(code))
	upper := true
	for _, c := range code {
		if c == token.CharUnderscore {
			upper = true
			continue
		}
		if upper {
			c = unicode.ToUpper(c)
		}
		upper = false
		b.WriteRune(c)
	}
	return b.String()
}

func docType(typ string) string {
	name, list := strings.CutSuffix(className(typ), listSuffix)
	switch folded := strings.ToLower(name); folded {
	case token.TextString, token.TextInt, token.TextBool, token.TextFloat, token.TextMixed, token.TextArray:
		name = folded
	case xmlInteger:
		name = token.TextInt
	case xmlBoolean:
		name = token.TextBool
	case xmlDouble:
		name = token.TextFloat
	default:
		name = token.TextNamespaceSeparator + name
	}
	if list {
		return name + listSuffix
	}
	return name
}
