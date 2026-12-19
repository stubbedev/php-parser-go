package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	functionMapPrefix   = "resources/functionMap"
	functionMapBase     = functionMapPrefix + phpExtension
	functionMapDelta    = functionMapPrefix + "_php%sdelta" + phpExtension
	deltaNew            = "new"
	deltaOld            = "old"
	alternativeMarker   = "'"
	writeOnlyPrefix     = "w_"
	readWritePrefix     = "rw_"
	readOnlyPrefix      = "r_"
	optionalSuffix      = "="
	errMissingFile      = "%s %s has no %s"
	errMapValue         = "%s does not return a constant array"
	errMapEntry         = "%s: entry %q is not a signature"
	errMapSignature     = "%s: entry %q: %w"
	errMapParam         = "parameter %s => %s is not a name and a type"
	msgNoReturn         = "no return type"
	errParseFunctionMap = "parsing %s: %w"
)

var errNoReturn = errors.New(msgNoReturn)

type mapParam struct {
	name     string
	typ      string
	byRef    bool
	out      bool
	variadic bool
}

type mapEntry struct {
	returns string
	params  []mapParam
}

type functionMap map[string]mapEntry

func readFunctionMap(files archive) (functionMap, error) {
	base, err := evalFile(files, functionMapBase)
	if err != nil {
		return nil, err
	}
	m, overloaded := functionMap{}, map[string]bool{}
	if err := m.add(functionMapBase, base, overloaded); err != nil {
		return nil, err
	}
	for v := token.PHP74; v <= target; v++ {
		name := fmt.Sprintf(functionMapDelta, strings.ReplaceAll(v.String(), versionDot, token.TextNone))
		delta, err := evalFile(files, name)
		if err != nil {
			return nil, err
		}
		if old, ok := delta.Lookup(deltaOld); ok {
			for _, item := range old.Items() {
				key, ok := item.Key.Text()
				if !ok {
					return nil, fmt.Errorf(errMapEntry, name, item.Key.Kind())
				}
				delete(m, strings.ToLower(key))
			}
		}
		added, ok := delta.Lookup(deltaNew)
		if !ok {
			return nil, fmt.Errorf(errMapValue, name)
		}
		if err := m.add(name, added, overloaded); err != nil {
			return nil, err
		}
	}
	for name := range overloaded {
		delete(m, name)
	}
	return m, nil
}

func evalFile(files archive, name string) (consteval.Value, error) {
	src, ok := files[name]
	if !ok {
		return consteval.Value{}, fmt.Errorf(errMissingFile, phpstan.repo, phpstan.version, name)
	}
	var value consteval.Value
	var found bool
	err := parser.Inspect(string(src), target, func(tree *ast.File) {
		value, found = consteval.Returned(tree, string(src), names.Resolve(tree, string(src)))
	})
	if err != nil {
		return consteval.Value{}, fmt.Errorf(errParseFunctionMap, name, err)
	}
	if !found || value.Kind() != consteval.Array {
		return consteval.Value{}, fmt.Errorf(errMapValue, name)
	}
	return value, nil
}

func (m functionMap) add(file string, entries consteval.Value, overloaded map[string]bool) error {
	for _, item := range entries.Items() {
		key, ok := item.Key.Text()
		if !ok || item.Value.Kind() != consteval.Array {
			return fmt.Errorf(errMapEntry, file, key)
		}
		if name, _, alternative := strings.Cut(key, alternativeMarker); alternative {
			overloaded[strings.ToLower(name)] = true
			continue
		}
		entry, err := readEntry(item.Value)
		if err != nil {
			return fmt.Errorf(errMapSignature, file, key, err)
		}
		m[strings.ToLower(key)] = entry
	}
	return nil
}

func readEntry(v consteval.Value) (mapEntry, error) {
	items := v.Items()
	if len(items) == 0 {
		return mapEntry{}, errNoReturn
	}
	returns, ok := items[0].Value.Text()
	if !ok {
		return mapEntry{}, errNoReturn
	}
	e := mapEntry{returns: returns, params: make([]mapParam, 0, len(items)-1)}
	for _, item := range items[1:] {
		name, ok := item.Key.Text()
		typ, okType := item.Value.Text()
		if !ok || !okType {
			return mapEntry{}, fmt.Errorf(errMapParam, item.Key.Kind(), item.Value.Kind())
		}
		e.params = append(e.params, readMapParam(name, typ))
	}
	return e, nil
}

func readMapParam(name, typ string) mapParam {
	p := mapParam{typ: typ}
	name = strings.TrimSuffix(name, optionalSuffix)
	name, p.byRef = strings.CutPrefix(name, string(rune(token.CharAmpersand)))
	name, p.variadic = strings.CutPrefix(name, token.TextEllipsis)
	if p.byRef {
		name, p.out = strings.CutPrefix(name, writeOnlyPrefix)
		name = strings.TrimPrefix(strings.TrimPrefix(name, readWritePrefix), readOnlyPrefix)
	}
	p.name = name
	return p
}
