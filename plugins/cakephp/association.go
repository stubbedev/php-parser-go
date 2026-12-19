package cakephp

import (
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	belongsToMethod     = "belongsTo"
	hasOneMethod        = "hasOne"
	hasManyMethod       = "hasMany"
	belongsToManyMethod = "belongsToMany"
)

type associationKind struct {
	method string
	class  string
	many   bool
}

var associationKinds = [...]associationKind{
	{belongsToMethod, classBelongsTo, false},
	{hasOneMethod, classHasOne, false},
	{hasManyMethod, classHasMany, true},
	{belongsToManyMethod, classBelongsToMany, true},
}

type association struct {
	kind     *associationKind
	alias    string
	target   string
	property string
}

func associationKindOf(method string) (*associationKind, bool) {
	for i := range associationKinds {
		if strings.EqualFold(associationKinds[i].method, method) {
			return &associationKinds[i], true
		}
	}
	return nil, false
}

func newAssociation(kind *associationKind, name, className, property string) association {
	_, alias := pluginSplit(name)
	if className == token.TextNone {
		className = name
	}
	if property == token.TextNone {
		property = alias
		if !kind.many {
			property = singular(alias)
		}
		property = underscore(property)
	}
	return association{kind: kind, alias: strings.Clone(alias), target: strings.Clone(className), property: strings.Clone(property)}
}
