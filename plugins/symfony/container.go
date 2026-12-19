package symfony

import (
	"html"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	elemParameters = "parameters"
	elemServices   = "services"
	elemTag        = "tag"
	attrKey        = "key"
	attrType       = "type"
	attrID         = "id"
	attrClass      = "class"
	attrAlias      = "alias"
	attrAbstract   = "abstract"
	attrName       = "name"
	attrHandles    = "handles"
	attrMethod     = "method"
	typeCollection = "collection"
	typeString     = "string"
	typeBinary     = "binary"
	handlerTag     = "messenger.message_handler"
)

func (app *App) readContainer(src string, aliases map[string]string) {
	s := xmlScanner{src: src}
	for t := s.next(); t.kind != xmlEOF; t = s.next() {
		if t.kind != xmlStart || t.empty {
			continue
		}
		switch t.name {
		case elemParameters:
			app.readParameters(&s)
		case elemServices:
			app.readServices(&s, aliases)
		}
	}
}

func (app *App) readParameters(s *xmlScanner) {
	for t := s.next(); t.kind == xmlStart; t = s.next() {
		key, _ := attr(t.attrs, attrKey)
		app.setParameter(key, app.parameterValue(s, t))
	}
}

func (app *App) parameterValue(s *xmlScanner, t xmlToken) types.Type {
	kind, _ := attr(t.attrs, attrType)
	if kind == typeCollection {
		return app.collection(s, t)
	}
	text := token.TextNone
	if !t.empty {
		end := s.next()
		if end.kind != xmlEnd {
			s.skipElement(end)
			s.skipElement(t)
			return types.Type{}
		}
		text = html.UnescapeString(end.text)
	}
	switch kind {
	case token.TextNone:
		return phpized(app.arena, text)
	case typeString, typeBinary:
		return app.arena.StringLit(text)
	}
	return types.Type{}
}

func (app *App) collection(s *xmlScanner, t xmlToken) types.Type {
	if t.empty {
		return shape(app.arena, nil, true)
	}
	var entries []entry
	list := true
	for child := s.next(); child.kind == xmlStart; child = s.next() {
		key, keyed := attr(child.attrs, attrKey)
		value := app.parameterValue(s, child)
		if value.IsNil() {
			s.skipElement(t)
			return types.Type{}
		}
		list = list && !keyed
		entries = append(entries, entry{key, value})
	}
	return shape(app.arena, entries, list)
}

func (app *App) readServices(s *xmlScanner, aliases map[string]string) {
	for t := s.next(); t.kind == xmlStart; t = s.next() {
		id, _ := attr(t.attrs, attrID)
		if abstract, _ := attr(t.attrs, attrAbstract); abstract == token.TextTrue {
			s.skipElement(t)
			continue
		}
		if target, ok := attr(t.attrs, attrAlias); ok {
			aliases[strings.Clone(id)] = strings.Clone(target)
			s.skipElement(t)
			continue
		}
		class, ok := attr(t.attrs, attrClass)
		if !ok {
			class = id
		}
		app.services[strings.Clone(id)] = strings.Clone(class)
		if !t.empty {
			app.readTags(s, class)
		}
	}
}

func (app *App) readTags(s *xmlScanner, class string) {
	for t := s.next(); t.kind == xmlStart; t = s.next() {
		if name, _ := attr(t.attrs, attrName); t.name == elemTag && name == handlerTag {
			h := handler{class: strings.Clone(class)}
			if handles, ok := attr(t.attrs, attrHandles); ok {
				h.message = strings.Clone(handles)
			}
			if method, ok := attr(t.attrs, attrMethod); ok {
				h.method = strings.Clone(method)
			}
			app.handlers = append(app.handlers, h)
		}
		s.skipElement(t)
	}
}
