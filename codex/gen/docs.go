package main

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	lineTrim = string(rune(token.CharSpace)) + string(rune(token.CharTab))
)

func (r *reader) tags(at ast.Span, params []param) []tag {
	if at.End == at.Start {
		return nil
	}
	r.doc.Parse(r.src, at)
	for i := range r.doc.Tags {
		t := &r.doc.Tags[i]
		switch t.Kind {
		case phpdoc.TagTemplate, phpdoc.TagTypeAlias:
			r.templates = append(r.templates, t.Ident.Text(r.src))
		case phpdoc.TagImportType:
			local := t.Ident
			if t.Alias.End > t.Alias.Start {
				local = t.Alias
			}
			r.templates = append(r.templates, local.Text(r.src))
		}
	}
	var out []tag
	for i := range r.doc.Tags {
		t := &r.doc.Tags[i]
		if t.Kind == phpdoc.TagOther {
			continue
		}
		next := tag{role: tagRoles[t.Kind], name: t.Name.Text(r.src)}
		end := t.Span.End
		if t.Description.End > t.Description.Start {
			end = t.Description.Start
		}
		switch next.role {
		case roleParam, roleOut:
			name := strings.TrimPrefix(t.Variable.Text(r.src), variable)
			next.index = slices.IndexFunc(params, func(p param) bool { return p.name == name })
			if t.Type.IsNil() || next.index < 0 {
				continue
			}
			end = t.Variable.Start
		case roleReturn:
			if t.Type.IsNil() {
				continue
			}
		}
		next.text = r.qualify(ast.Span{Start: t.Name.End, End: end})
		if next.role == roleParam || next.role == roleOut {
			next.text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(next.text, token.TextEllipsis), ampersand))
		}
		out = append(out, next)
	}
	return out
}

type docText struct {
	src     string
	doc     *phpdoc.Doc
	skip    []string
	resolve func(name string, at uint32) string
}

func (r *reader) qualify(s ast.Span) string {
	return docText{src: r.src, doc: &r.doc, skip: r.templates, resolve: r.names.Class}.qualify(s)
}

func (d docText) qualify(s ast.Span) string {
	var found []ast.Span
	for n := range d.doc.Names() {
		at := n.Span()
		if at.Start >= s.Start && at.End <= s.End && !strings.HasPrefix(n.Text(), nsSep) && !slices.Contains(d.skip, n.Text()) {
			found = append(found, at)
		}
	}
	slices.SortFunc(found, func(a, b ast.Span) int { return cmp.Compare(a.Start, b.Start) })
	var b strings.Builder
	at := s.Start
	for _, n := range found {
		b.WriteString(d.src[at:n.Start])
		b.WriteString(nsSep + d.resolve(n.Text(d.src), n.Start))
		at = n.End
	}
	b.WriteString(d.src[at:s.End])
	return collapse(b.String())
}

func collapse(text string) string {
	lines := strings.Split(text, newline)
	for i := range lines {
		line := strings.TrimLeft(lines[i], lineTrim)
		if i > 0 {
			line = strings.TrimLeft(strings.TrimPrefix(line, asterisk), lineTrim)
		}
		lines[i] = strings.TrimRight(line, lineTrim)
	}
	return strings.TrimSpace(strings.Join(slices.DeleteFunc(lines, func(l string) bool { return l == token.TextNone }), space))
}

func renameVariables(text string, from, to []string) string {
	var b strings.Builder
	at := 0
	for _, t := range lexer.LexCode(text, target) {
		if t.Kind != token.Variable {
			continue
		}
		name := strings.TrimPrefix(t.Text(text), variable)
		if i := slices.Index(from, name); i >= 0 {
			b.WriteString(text[at:t.Start] + variable + to[i])
			at = int(t.End)
		}
	}
	b.WriteString(text[at:])
	return b.String()
}
