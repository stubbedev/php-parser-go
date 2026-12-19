package xmlattr

import (
	"encoding/xml"

	"github.com/stubbedev/php-parser-go/token"
)

func Value(t xml.StartElement, space, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local && a.Name.Space == space {
			return a.Value
		}
	}
	return token.TextNone
}
