package drupal

import (
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	classDrupal            = "Drupal"
	classPsrContainer      = "Psr\\Container\\ContainerInterface"
	classSymfonyContainer  = "Symfony\\Component\\DependencyInjection\\ContainerInterface"
	classEntityTypeManager = "Drupal\\Core\\Entity\\EntityTypeManagerInterface"
	classEntityStorage     = "Drupal\\Core\\Entity\\EntityStorageInterface"
	classRevisionStorage   = "Drupal\\Core\\Entity\\RevisionableStorageInterface"
	classQuery             = "Drupal\\Core\\Entity\\Query\\QueryInterface"
	classFieldable         = "Drupal\\Core\\Entity\\FieldableEntityInterface"
	classEntity            = "Drupal\\Core\\Entity\\EntityInterface"
	classContentEntity     = "Drupal\\Core\\Entity\\ContentEntityInterface"
	classFieldItemList     = "Drupal\\Core\\Field\\FieldItemListInterface"
	classFieldItem         = "Drupal\\Core\\Field\\FieldItemInterface"
	methodService          = "service"
	methodGet              = "get"
	methodEntityQuery      = "entityQuery"
	methodGetStorage       = "getStorage"
	methodGetAccessHandler = "getAccessControlHandler"
	methodGetViewBuilder   = "getViewBuilder"
	methodGetListBuilder   = "getListBuilder"
	methodLoad             = "load"
	methodLoadUnchanged    = "loadUnchanged"
	methodLoadRevision     = "loadRevision"
	methodLoadMultiple     = "loadMultiple"
	methodLoadByProperties = "loadByProperties"
	methodCreate           = "create"
	methodGetQuery         = "getQuery"
	methodCount            = "count"
	methodExecute          = "execute"
	noEntity               = -1
	countedQueryArgs       = 2
)

type returnExtension struct {
	callees []analyzer.Callee
	typeOf  func(c analyzer.Call) (types.Type, bool)
}

func (e returnExtension) Callees() []analyzer.Callee { return e.callees }

func (e returnExtension) ReturnType(c analyzer.Call) (types.Type, bool) { return e.typeOf(c) }

type fieldRole uint8

const (
	notField fieldRole = iota
	fieldHost
	fieldValue
)

type resolver struct {
	cb        *codex.Codebase
	site      *Site
	arena     *types.Arena
	services  map[string]types.Type
	byID      map[string]int
	byClass   map[string]int
	byStorage map[string]int
	fields    map[string]fieldRole
}

func Extensions(cb *codex.Codebase, site *Site) analyzer.Extensions {
	r := &resolver{
		cb: cb, site: site, arena: types.NewArena(), services: map[string]types.Type{},
		byID: make(map[string]int, len(site.entities)), byClass: make(map[string]int, len(site.entities)),
		byStorage: map[string]int{}, fields: map[string]fieldRole{},
	}
	for i, e := range site.entities {
		r.byID[e.id] = i
		r.byClass[e.class] = i
	}
	returns := []returnExtension{
		{callees: []analyzer.Callee{{Class: classDrupal, Name: methodService}, {Class: classPsrContainer, Name: methodGet}, {Class: classSymfonyContainer, Name: methodGet}}, typeOf: r.serviceReturn},
		{callees: []analyzer.Callee{{Class: classDrupal, Name: methodEntityQuery}}, typeOf: r.entityQueryReturn},
		{callees: []analyzer.Callee{{Class: classEntityStorage, Name: methodLoad}, {Class: classEntityStorage, Name: methodLoadUnchanged}, {Class: classRevisionStorage, Name: methodLoadRevision}}, typeOf: r.loadReturn},
		{callees: []analyzer.Callee{{Class: classEntityStorage, Name: methodLoadMultiple}, {Class: classEntityStorage, Name: methodLoadByProperties}}, typeOf: r.loadMultipleReturn},
		{callees: []analyzer.Callee{{Class: classEntityStorage, Name: methodCreate}}, typeOf: r.createReturn},
		{callees: []analyzer.Callee{{Class: classEntityStorage, Name: methodGetQuery}}, typeOf: r.getQueryReturn},
		{callees: []analyzer.Callee{{Class: classQuery, Name: methodCount}}, typeOf: r.countReturn},
		{callees: []analyzer.Callee{{Class: classQuery, Name: methodExecute}}, typeOf: r.executeReturn},
	}
	for h, spec := range handlers {
		returns = append(returns, returnExtension{
			callees: []analyzer.Callee{{Class: classEntityTypeManager, Name: spec.method}},
			typeOf:  func(c analyzer.Call) (types.Type, bool) { return r.handlerReturn(c, handler(h)) },
		})
	}
	out := analyzer.Extensions{Properties: []analyzer.PropertiesExtension{r}, ReturnTypes: make([]analyzer.ReturnTypeExtension, 0, len(returns))}
	for _, e := range returns {
		out.ReturnTypes = append(out.ReturnTypes, e)
	}
	return out
}

func literalArg(c analyzer.Call) (string, bool) {
	if len(c.Args) == 0 {
		return token.TextNone, false
	}
	switch t := c.Args[0]; t.Kind() {
	case types.KindStringLit:
		return t.Literal(), true
	case types.KindClassStringLit:
		return t.Class(), true
	}
	return token.TextNone, false
}

func (r *resolver) serviceReturn(c analyzer.Call) (types.Type, bool) {
	id, ok := literalArg(c)
	if !ok {
		return types.Type{}, false
	}
	t := r.service(id)
	if t.IsNil() {
		return types.Type{}, false
	}
	return c.Arena.Import(t), true
}

func (r *resolver) service(id string) types.Type {
	if t, ok := r.services[id]; ok {
		return t
	}
	key := strings.Clone(id)
	r.services[key] = types.Type{}
	t := r.serviceType(id)
	r.services[key] = t
	return t
}

func (r *resolver) serviceType(id string) types.Type {
	s, ok := r.site.services[id]
	if !ok {
		return types.Type{}
	}
	if s.class != token.TextNone {
		return r.named(s.class)
	}
	owner := s.factory.class
	if s.factory.service != token.TextNone {
		via := r.service(s.factory.service)
		if via.IsNil() {
			return types.Type{}
		}
		owner = via.Class()
	}
	k, ok := r.cb.Class(owner)
	if !ok {
		return types.Type{}
	}
	look, ok := k.Method(s.factory.method)
	if !ok {
		return types.Type{}
	}
	return look.Type(r.arena)
}

func (r *resolver) named(class string) types.Type {
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}
	}
	return r.arena.Named(k.Name(), types.Exact)
}

func (r *resolver) entityByID(c analyzer.Call) (entityType, bool) {
	id, ok := literalArg(c)
	if !ok {
		return entityType{}, false
	}
	i, ok := r.byID[id]
	if !ok {
		return entityType{}, false
	}
	return r.site.entities[i], true
}

func (r *resolver) handlerReturn(c analyzer.Call, h handler) (types.Type, bool) {
	e, ok := r.entityByID(c)
	if !ok || e.handlers[h] == token.TextNone {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(e.handlers[h])
	if !ok {
		return types.Type{}, false
	}
	if h != storageHandler {
		return c.Arena.Named(k.Name(), types.Exact), true
	}
	return c.Arena.Named(k.Name(), types.Exact, c.Arena.Named(e.class, types.Exact)), true
}

func (r *resolver) entityQueryReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityByID(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(classQuery, types.Exact, c.Arena.Named(e.class, types.Exact)), true
}

func (r *resolver) entityOf(receiver types.Type) (entityType, bool) {
	if receiver.Kind() != types.KindNamed {
		return entityType{}, false
	}
	if receiver.Len() > 0 {
		i, ok := r.byClass[receiver.At(0).Class()]
		if !ok {
			return entityType{}, false
		}
		return r.site.entities[i], true
	}
	i := r.storageEntity(receiver.Class())
	if i == noEntity {
		return entityType{}, false
	}
	return r.site.entities[i], true
}

func (r *resolver) storageEntity(class string) int {
	if i, ok := r.byStorage[class]; ok {
		return i
	}
	found := noEntity
	for i, e := range r.site.entities {
		k, ok := r.cb.Class(e.handlers[storageHandler])
		if !ok || !k.Extends(class) {
			continue
		}
		if found != noEntity && !strings.EqualFold(r.site.entities[found].class, e.class) {
			found = noEntity
			break
		}
		found = i
	}
	r.byStorage[strings.Clone(class)] = found
	return found
}

func (r *resolver) loadReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(c.Arena.Named(e.class, types.Exact), c.Arena.Null()), true
}

func (r *resolver) loadMultipleReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Array(entityKey(c.Arena, e), c.Arena.Named(e.class, types.Exact), types.MaybeEmpty), true
}

func entityKey(dst *types.Arena, e entityType) types.Type {
	if e.kind == configEntity {
		return dst.String(0)
	}
	return dst.Int()
}

func (r *resolver) createReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(e.class, types.Exact), true
}

func (r *resolver) getQueryReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(classQuery, types.Exact, c.Arena.Named(e.class, types.Exact)), true
}

func (r *resolver) countReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(classQuery, types.Exact, c.Arena.Named(e.class, types.Exact), c.Arena.Int()), true
}

func (r *resolver) executeReturn(c analyzer.Call) (types.Type, bool) {
	e, ok := r.entityOf(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	if c.Receiver.Len() == countedQueryArgs {
		return c.Arena.Int(), true
	}
	return c.Arena.Array(entityKey(c.Arena, e), c.Arena.String(0), types.MaybeEmpty), true
}

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	switch r.fieldRole(x.Class) {
	case fieldHost:
		return dst.Named(classFieldItemList, types.Exact), true
	case fieldValue:
		return dst.Mixed(types.MixedAny), true
	}
	return types.Type{}, false
}

func (r *resolver) fieldRole(k codex.Class) fieldRole {
	role, ok := r.fields[k.Name()]
	if ok {
		return role
	}
	switch {
	case k.Extends(classFieldItemList) || k.Extends(classFieldItem):
		role = fieldValue
	case k.Extends(classFieldable) || k.Extends(classEntity) && r.cb.Extends(classContentEntity, k.Name()):
		role = fieldHost
	}
	r.fields[strings.Clone(k.Name())] = role
	return role
}
