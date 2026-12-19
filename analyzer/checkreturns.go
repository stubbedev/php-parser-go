package analyzer

import (
	"slices"

	"github.com/stubbedev/php-parser-go/types"
)

const (
	functionStrReplace          = "str_replace"
	functionStrIReplace         = "str_ireplace"
	functionPregReplace         = "preg_replace"
	functionPregReplaceCallback = "preg_replace_callback"
	functionHrtime              = "hrtime"
)

type replaced struct {
	name    string
	subject int
}

var replacements = [...]replaced{
	{functionStrReplace, 2},
	{functionStrIReplace, 2},
	{functionPregReplace, 2},
	{functionPregReplaceCallback, 2},
}

type replacing struct{}

func (replacing) Callees() []Callee {
	out := make([]Callee, len(replacements))
	for i, r := range replacements {
		out[i] = Callee{Name: r.name}
	}
	return out
}

func (replacing) ReturnType(c Call) (types.Type, bool) {
	at := -1
	for _, r := range replacements {
		if r.name == c.Callee.Name {
			at = r.subject
		}
	}
	if at < 0 || at >= len(c.Args) || isUnknown(c.Args[at]) {
		return types.Type{}, false
	}
	ar, subject := c.Arena, c.Args[at]
	var buf [4]types.Type
	parts := buf[:0]
	for i := range subject.NumAtoms() {
		switch atom := subject.Atom(i); {
		case isArray(atom):
			parts = append(parts, ar.Array(replacedKey(ar, atom), ar.String(0), types.MaybeEmpty))
		case atom.Kind() != types.KindNull:
			parts = append(parts, ar.String(0))
		}
		if len(parts) == len(buf)-1 {
			return types.Type{}, false
		}
	}
	for i := range c.Returns.NumAtoms() {
		if atom := c.Returns.Atom(i); atom.Kind() == types.KindNull {
			parts = append(parts, atom)
			break
		}
	}
	if len(parts) == 0 {
		return types.Type{}, false
	}
	return ar.Union(parts...), true
}

func replacedKey(ar *types.Arena, array types.Type) types.Type {
	switch array.Kind() {
	case types.KindArray:
		return array.Key()
	case types.KindList:
		return ar.IntRange(types.Range{HasMin: true})
	}
	return ar.ArrayKey()
}

type hrtime struct{}

func (hrtime) Callees() []Callee { return []Callee{{Name: functionHrtime}} }

func (hrtime) ReturnType(c Call) (types.Type, bool) {
	ar := c.Arena
	if len(c.Args) == 0 || c.Args[0].Kind() == types.KindFalse {
		items := []types.Type{ar.ShapeItem(ar.IntLit(0), ar.Int(), false), ar.ShapeItem(ar.IntLit(1), ar.Int(), false)}
		return ar.Shape(types.ShapeSpec{Items: items, List: true}), true
	}
	if c.Args[0].Kind() == types.KindTrue {
		return ar.Union(ar.Int(), ar.Float()), true
	}
	return types.Type{}, false
}

func withBuiltins(e Extensions) Extensions {
	e.ReturnTypes = slices.Concat(e.ReturnTypes, []ReturnTypeExtension{replacing{}, hrtime{}})
	return e
}
