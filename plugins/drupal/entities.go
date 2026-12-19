package drupal

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	entityNeedle         = "EntityType("
	contentAttribute     = "Drupal\\Core\\Entity\\Attribute\\ContentEntityType"
	configAttribute      = "Drupal\\Core\\Entity\\Attribute\\ConfigEntityType"
	contentAnnotation    = "@ContentEntityType("
	configAnnotation     = "@ConfigEntityType("
	idKey                = "id"
	handlersKey          = "handlers"
	storageKey           = "storage"
	accessKey            = "access"
	viewBuilderKey       = "view_builder"
	listBuilderKey       = "list_builder"
	contentStorage       = "Drupal\\Core\\Entity\\Sql\\SqlContentEntityStorage"
	configStorage        = "Drupal\\Core\\Config\\Entity\\ConfigEntityStorage"
	defaultAccess        = "Drupal\\Core\\Entity\\EntityAccessControlHandler"
	annotationAssignment = token.CharEquals
)

type entityKind uint8

const (
	contentEntity entityKind = iota
	configEntity
)

const numKinds = 2

type entityKindSpec struct {
	attribute  string
	annotation string
}

var entityKinds = [numKinds]entityKindSpec{
	contentEntity: {attribute: contentAttribute, annotation: contentAnnotation},
	configEntity:  {attribute: configAttribute, annotation: configAnnotation},
}

type handler uint8

const (
	storageHandler handler = iota
	accessHandler
	viewBuilderHandler
	listBuilderHandler
	numHandlers
)

type handlerSpec struct {
	key      string
	method   string
	defaults [numKinds]string
}

var handlers = [numHandlers]handlerSpec{
	storageHandler:     {key: storageKey, method: methodGetStorage, defaults: [numKinds]string{contentEntity: contentStorage, configEntity: configStorage}},
	accessHandler:      {key: accessKey, method: methodGetAccessHandler, defaults: [numKinds]string{contentEntity: defaultAccess, configEntity: defaultAccess}},
	viewBuilderHandler: {key: viewBuilderKey, method: methodGetViewBuilder},
	listBuilderHandler: {key: listBuilderKey, method: methodGetListBuilder},
}

func handlerOf(key string) (handler, bool) {
	for h, spec := range handlers {
		if spec.key == key {
			return handler(h), true
		}
	}
	return 0, false
}

type entityType struct {
	id       string
	class    string
	handlers [numHandlers]string
	kind     entityKind
}

func (e *entityType) setHandler(key, class string) {
	if h, ok := handlerOf(key); ok && class != token.TextNone {
		e.handlers[h] = strings.Clone(strings.TrimPrefix(class, sep))
	}
}

func readEntityTypes(files reader, paths []string) ([]entityType, error) {
	var out []entityType
	for _, path := range paths {
		src, err := files.read(path)
		if err != nil {
			return nil, err
		}
		if !strings.Contains(src, entityNeedle) {
			continue
		}
		err = parser.Inspect(src, token.Latest, func(tree *ast.File) {
			table := names.Resolve(tree, src)
			ast.Walk(tree.Program().Node(), func(n ast.Node) bool {
				decl, ok := ast.As[ast.ClassDecl](n)
				if !ok {
					return true
				}
				if r, ok := table.Lookup(decl.Name().ID()); ok {
					if e, ok := declaredEntityType(decl, src, table); ok {
						e.class = strings.Clone(r.Name)
						out = append(out, e)
					}
				}
				return false
			})
		})
		if err != nil {
			return nil, fmt.Errorf(errParsing, path, err)
		}
	}
	return out, nil
}

func declaredEntityType(decl ast.ClassDecl, src string, table *names.Table) (entityType, bool) {
	for _, group := range decl.Attrs().All() {
		for _, attr := range group.Attrs().All() {
			if e, ok := attributeEntityType(attr, src, table); ok {
				return e, true
			}
		}
	}
	return annotationEntityType(decl.Doc().Text(src))
}

func attributeEntityType(attr ast.Attribute, src string, table *names.Table) (entityType, bool) {
	r, ok := table.Lookup(attr.Name().ID())
	if !ok {
		return entityType{}, false
	}
	kind, ok := entityKindOf(func(spec entityKindSpec) bool { return spec.attribute == r.Name })
	if !ok {
		return entityType{}, false
	}
	e := entityType{kind: kind}
	eval := consteval.New(src, table)
	for _, arg := range attr.Args().Args().All() {
		if arg.Name().IsNil() {
			continue
		}
		switch arg.Name().Span().Text(src) {
		case idKey:
			if v, ok := eval.Eval(arg.Value()); ok {
				id, _ := v.Text()
				e.id = strings.Clone(id)
			}
		case handlersKey:
			list, ok := ast.As[ast.Array](arg.Value())
			if !ok {
				continue
			}
			for _, item := range list.Items().All() {
				if item.IsNil() || item.Key().IsNil() {
					continue
				}
				key, keyed := eval.Eval(item.Key())
				class, valued := eval.Eval(item.Value())
				if keyed && valued {
					k, _ := key.Text()
					c, _ := class.Text()
					e.setHandler(k, c)
				}
			}
		}
	}
	return e.complete()
}

func (e entityType) complete() (entityType, bool) {
	for h, spec := range handlers {
		if e.handlers[h] == token.TextNone {
			e.handlers[h] = spec.defaults[e.kind]
		}
	}
	return e, e.id != token.TextNone
}

func annotationEntityType(doc string) (entityType, bool) {
	at := -1
	kind, ok := entityKindOf(func(spec entityKindSpec) bool {
		at = strings.Index(doc, spec.annotation)
		return at >= 0
	})
	if !ok {
		return entityType{}, false
	}
	e := entityType{kind: kind}
	readAnnotation(doc[at+len(entityKinds[kind].annotation):], func(path []string, key, value string) {
		switch {
		case len(path) == 0 && key == idKey:
			e.id = strings.Clone(value)
		case len(path) == 1 && path[0] == handlersKey:
			e.setHandler(key, value)
		}
	})
	return e.complete()
}

func entityKindOf(match func(entityKindSpec) bool) (entityKind, bool) {
	for kind, spec := range entityKinds {
		if match(spec) {
			return entityKind(kind), true
		}
	}
	return 0, false
}

func readAnnotation(body string, visit func(path []string, key, value string)) {
	var path []string
	var key, pending string
	assigned := false
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c == token.CharDoubleQuote:
			end := strings.IndexByte(body[i+1:], token.CharDoubleQuote)
			if end < 0 {
				return
			}
			text := body[i+1 : i+1+end]
			i += end + 1
			if assigned {
				visit(path, key, text)
				assigned = false
				continue
			}
			pending = text
		case c == annotationAssignment:
			key, pending, assigned = pending, token.TextNone, true
		case c == token.CharLeftBrace || c == token.CharLeftParen:
			path = append(path, key)
			if !assigned {
				path[len(path)-1] = token.TextNone
			}
			key, pending, assigned = token.TextNone, token.TextNone, false
		case c == token.CharRightBrace || c == token.CharRightParen:
			if len(path) == 0 {
				return
			}
			path = path[:len(path)-1]
		case isWordByte(c):
			start := i
			for i+1 < len(body) && isWordByte(body[i+1]) {
				i++
			}
			if assigned {
				assigned = false
				continue
			}
			pending = body[start : i+1]
		}
	}
}

func isWordByte(c byte) bool {
	return c == token.CharAt || c == token.CharBackslash || isIdentByte(c)
}

func isIdentByte(c byte) bool {
	return c == token.CharUnderscore || c >= token.CharLowerA && c <= token.CharLowerZ ||
		c >= token.CharUpperA && c <= token.CharUpperZ || c >= token.CharDigitZero && c <= token.CharDigitNine
}
