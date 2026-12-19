package main

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	memberSep    = string(rune(token.CharColon)) + string(rune(token.CharColon))
	publicMethod = token.TextPublic + space + token.TextFunction + space
)

type base struct {
	functions map[string]codex.Member
	classes   map[string]codex.ClassLike
}

func newBase(files ...*codex.File) base {
	b := base{functions: map[string]codex.Member{}, classes: map[string]codex.ClassLike{}}
	for _, f := range files {
		for m := range f.Functions() {
			if key := strings.ToLower(m.Name()); b.functions[key].File() == nil {
				b.functions[key] = m
			}
		}
		for c := range f.Classes() {
			if key := strings.ToLower(c.Name()); b.classes[key].File() == nil {
				b.classes[key] = c
			}
		}
	}
	return b
}

func declaredMember(c codex.ClassLike, kind symbols.MemberKind, name string) (codex.Member, bool) {
	for m := range c.Members() {
		if m.Kind() == kind && m.Origin() == codex.Declared && strings.EqualFold(m.Name(), name) {
			return m, true
		}
	}
	return codex.Member{}, false
}

type overlayStats struct {
	functions, methods, properties, classDocs, missing int
}

func useful(tags []tag) bool {
	return slices.ContainsFunc(tags, func(t tag) bool { return !t.dropped && t.role != roleHead })
}

func live(tags []tag) bool {
	return slices.ContainsFunc(tags, func(t tag) bool { return !t.dropped })
}

func prune(decls []*decl, stats *overlayStats) []*decl {
	return slices.DeleteFunc(decls, func(d *decl) bool {
		if d.fn != nil {
			if !useful(d.fn.tags) {
				return true
			}
			stats.functions++
			return false
		}
		c := d.class
		c.methods = slices.DeleteFunc(c.methods, func(m callable) bool { return !useful(m.tags) })
		c.members = slices.DeleteFunc(c.members, func(m member) bool { return !live(m.tags) })
		stats.methods += len(c.methods)
		stats.properties += len(c.members)
		if live(c.tags) {
			stats.classDocs++
		}
		return len(c.methods) == 0 && len(c.members) == 0 && !live(c.tags)
	})
}

type overlays struct {
	base    base
	fm      functionMap
	groups  groups
	used    map[string]bool
	classes map[string]*decl
	decls   []*decl
	stats   overlayStats
}

func buildOverlays(b base, fm functionMap, g groups, stubs []*decl) ([]*decl, overlayStats) {
	o := &overlays{base: b, fm: fm, groups: g, used: map[string]bool{}, classes: map[string]*decl{}}
	for _, d := range stubs {
		switch {
		case d.fn != nil:
			o.function(d.key, d.fn)
		case d.class != nil:
			o.class(d.key, d.class)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(fm)) {
		if o.used[key] {
			continue
		}
		class, method, isMethod := strings.Cut(key, memberSep)
		if !isMethod {
			o.function(key, nil)
			continue
		}
		cl, ok := o.base.classes[class]
		if !ok {
			o.stats.missing++
			continue
		}
		o.method(cl, method, nil)
	}
	decls := slices.Collect(maps.Values(o.classes))
	decls = append(decls, o.decls...)
	slices.SortFunc(decls, func(a, b *decl) int { return cmp.Or(strings.Compare(a.group, b.group), strings.Compare(a.key, b.key)) })
	return decls, o.stats
}

func (o *overlays) function(key string, stub *callable) {
	m, ok := o.base.functions[key]
	if !ok {
		o.stats.missing++
		return
	}
	c := o.callable(m, key, stub, token.TextFunction+space)
	if len(c.tags) == 0 {
		return
	}
	name := m.Name()
	o.decls = append(o.decls, &decl{namespace: namespaceOf(name), key: key, group: o.groups.function(key), fn: &c})
}

func (o *overlays) class(key string, stub *class) {
	cl, ok := o.base.classes[key]
	if !ok {
		o.stats.missing++
		return
	}
	d := o.classDecl(cl)
	if len(d.class.tags) == 0 {
		d.class.tags = headTags(stub.tags)
	}
	for i := range stub.methods {
		o.method(cl, strings.ToLower(stub.methods[i].name), &stub.methods[i])
	}
	for _, m := range stub.members {
		if m.kind != symbols.Property || len(m.tags) == 0 {
			continue
		}
		if _, ok := declaredMember(cl, symbols.Property, m.name); ok {
			d.class.members = append(d.class.members, member{kind: symbols.Property, name: m.name, text: token.TextPublic + space + variable + m.name + statementEnd, tags: m.tags})
		}
	}
}

func headTags(tags []tag) []tag {
	return slices.DeleteFunc(slices.Clone(tags), func(t tag) bool { return t.role != roleHead })
}

func (o *overlays) classDecl(cl codex.ClassLike) *decl {
	key := strings.ToLower(cl.Name())
	if d, ok := o.classes[key]; ok {
		return d
	}
	header := cl.Kind().String() + space + lexer.LastSegment(cl.Name())
	d := &decl{namespace: namespaceOf(cl.Name()), key: key, group: o.groups.class(key), class: &class{header: header}}
	o.classes[key] = d
	return d
}

func (o *overlays) method(cl codex.ClassLike, name string, stub *callable) {
	m, ok := declaredMember(cl, symbols.Method, name)
	if !ok {
		o.stats.missing++
		return
	}
	key := strings.ToLower(cl.Name()) + memberSep + name
	c := o.callable(m, key, stub, publicMethod)
	if len(c.tags) == 0 {
		return
	}
	if cl.Kind() == symbols.Interface {
		c.tail = statementEnd
	}
	d := o.classDecl(cl)
	if slices.ContainsFunc(d.class.methods, func(have callable) bool { return strings.EqualFold(have.name, c.name) }) {
		return
	}
	d.class.methods = append(d.class.methods, c)
}

func (o *overlays) callable(m codex.Member, key string, stub *callable, head string) callable {
	c := callable{name: m.Name(), head: head + lexer.LastSegment(m.Name()), tail: emptyBody, base: m}
	for p := range m.Params() {
		next := param{name: p.Name(), text: variable + p.Name(), variadic: p.Flags()&symbols.Variadic != 0}
		if next.variadic {
			next.text = token.TextEllipsis + next.text
		}
		if p.Flags()&symbols.ByRef != 0 {
			next.text = ampersand + next.text
		}
		c.params = append(c.params, next)
	}
	if stub != nil {
		c.tags = stubTags(stub, c.params)
	}
	entry, ok := o.fm[key]
	o.used[key] = true
	if !ok {
		return c
	}
	fmParams := make([]param, len(entry.params))
	for i, p := range entry.params {
		fmParams[i] = param{name: p.name, variadic: p.variadic}
	}
	for i, at := range match(fmParams, c.params) {
		p := entry.params[i]
		r, name := roleParam, phpdoc.TagParam.String()
		if p.out {
			r, name = roleOut, phpdoc.TagParamOut.String()
		}
		if at >= 0 && p.typ != token.TextNone && !c.has(r, at) {
			c.tags = append(c.tags, tag{role: r, index: at, name: name, text: qualifyGlobal(p.typ)})
		}
	}
	if entry.returns != token.TextNone && !c.has(roleReturn, 0) {
		c.tags = append(c.tags, tag{role: roleReturn, name: phpdoc.TagReturn.String(), text: qualifyGlobal(entry.returns)})
	}
	return c
}

func stubTags(stub *callable, params []param) []tag {
	at := match(stub.params, params)
	var from, to []string
	for i, b := range at {
		if b >= 0 && stub.params[i].name != params[b].name {
			from, to = append(from, stub.params[i].name), append(to, params[b].name)
		}
	}
	var out []tag
	for _, t := range stub.tags {
		if t.role == roleParam || t.role == roleOut {
			if at[t.index] < 0 {
				continue
			}
			t.index = at[t.index]
		}
		t.text = renameVariables(t.text, from, to)
		out = append(out, t)
	}
	return out
}

func (c *callable) has(r role, index int) bool {
	return slices.ContainsFunc(c.tags, func(t tag) bool { return t.role == r && t.index == index })
}

func match(from, to []param) []int {
	out := make([]int, len(from))
	for i, p := range from {
		out[i] = i
		if len(from) == len(to) {
			continue
		}
		out[i] = slices.IndexFunc(to, func(t param) bool { return strings.EqualFold(t.name, p.name) })
		if out[i] < 0 && i < len(to) && !p.variadic && !to[i].variadic {
			out[i] = i
		}
	}
	return out
}

func namespaceOf(name string) string {
	if namespace, _, ok := strings.CutLast(name, nsSep); ok {
		return namespace
	}
	return token.TextNone
}

func qualifyGlobal(typ string) string {
	src := token.TextDocCommentStart + space + string(rune(token.CharAt)) + phpdoc.TagReturn.String() + space
	start := len(src)
	src += typ + space + token.TextBlockCommentEnd
	var doc phpdoc.Doc
	doc.Parse(src, ast.Span{Start: 0, End: uint32(len(src))})
	if len(doc.Errors) > 0 {
		return typ
	}
	text := docText{src: src, doc: &doc, resolve: globalName}
	return text.qualify(ast.Span{Start: uint32(start), End: uint32(start + len(typ))})
}

func globalName(name string, _ uint32) string { return name }
