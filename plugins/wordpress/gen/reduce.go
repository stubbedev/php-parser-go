package main

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	space       = string(rune(token.CharSpace))
	openBrace   = string(rune(token.CharLeftBrace))
	closeBrace  = string(rune(token.CharRightBrace))
	variable    = string(rune(token.CharDollar))
	tagStart    = string(rune(token.CharAt))
	docOpen     = token.TextDocCommentStart + token.TextNewline
	docLine     = space + string(rune(token.CharAsterisk)) + space
	docClose    = space + token.TextBlockCommentEnd + token.TextNewline
	fileStart   = token.TextOpenTag + token.TextNewline
	emptyBody   = space + openBrace + closeBrace + token.TextNewline
	globalTag   = "global"
	varTag      = "@var"
	namespaceAt = token.TextNamespace + space
)

type reducer struct {
	doc     phpdoc.Doc
	arena   *types.Arena
	docs    map[uint32]string
	globals map[string]map[string]int
}

func newReducer() *reducer {
	return &reducer{arena: types.NewArena(), docs: map[uint32]string{}, globals: map[string]map[string]int{}}
}

type reduced struct {
	stubs, overlay string
}

func (r *reducer) reduce(src string) (reduced, error) {
	var out reduced
	err := parser.Inspect(src, target, func(tree *ast.File) {
		clear(r.docs)
		var b strings.Builder
		b.Grow(len(src) / 2)
		at := uint32(0)
		for d := range tree.Docs() {
			b.WriteString(src[at:d.Doc.Start])
			kept := r.reduceDoc(src, d.Doc)
			r.docs[d.Doc.Start] = kept
			b.WriteString(strings.TrimSuffix(kept, token.TextNewline))
			at = d.Doc.End
		}
		b.WriteString(src[at:])
		out.stubs = b.String()
		out.overlay = r.overlay(tree, src)
	})
	return out, err
}

func (r *reducer) reduceDoc(src string, span ast.Span) string {
	r.doc.Parse(src, span)
	var b strings.Builder
	for i := range r.doc.Tags {
		t := &r.doc.Tags[i]
		if t.Kind == phpdoc.TagOther {
			r.global(src, t)
			continue
		}
		if !r.valid(t) {
			continue
		}
		end := t.Span.End
		if t.Description.End > t.Description.Start {
			end = t.Description.Start
		}
		if b.Len() == 0 {
			b.WriteString(docOpen)
		}
		b.WriteString(docLine)
		b.WriteString(strings.TrimSpace(src[t.Span.Start:end]))
		b.WriteString(token.TextNewline)
	}
	if b.Len() == 0 {
		return token.TextNone
	}
	b.WriteString(docClose)
	return b.String()
}

func (r *reducer) valid(t *phpdoc.Tag) bool {
	for _, e := range r.doc.Errors {
		if e.Start >= t.Span.Start && e.Start <= t.Span.End {
			return false
		}
	}
	r.arena.Reset()
	for _, typ := range [...]phpdoc.Type{t.Type, t.Bound, t.Default, t.From} {
		if typ.IsNil() {
			continue
		}
		if _, err := r.arena.FromDoc(typ, anyScope{}); err != nil {
			return false
		}
	}
	return true
}

type anyScope struct{}

func (anyScope) Class(name string, _ uint32) string { return name }
func (anyScope) Template(string) (types.Type, bool) { return types.Type{}, false }
func (anyScope) Alias(string) (types.Type, bool)    { return types.Type{}, false }
func (anyScope) Self() string                       { return token.TextNone }
func (anyScope) Parent() string                     { return token.TextNone }

func (r *reducer) global(src string, t *phpdoc.Tag) {
	if strings.TrimPrefix(t.Name.Text(src), tagStart) != globalTag {
		return
	}
	fields := strings.Fields(src[t.Name.End:t.Span.End])
	for i, f := range fields {
		if !strings.HasPrefix(f, variable) || i == 0 {
			continue
		}
		name, typ := strings.TrimPrefix(f, variable), strings.Join(fields[:i], space)
		if r.globals[name] == nil {
			r.globals[name] = map[string]int{}
		}
		r.globals[name][typ]++
		return
	}
}

func (r *reducer) globalsSource() string {
	var b strings.Builder
	b.WriteString(fileStart)
	b.WriteString(docOpen)
	for _, name := range slices.Sorted(maps.Keys(r.globals)) {
		counts := r.globals[name]
		best := slices.MaxFunc(slices.Sorted(maps.Keys(counts)), func(x, y string) int {
			return cmp.Or(cmp.Compare(counts[x], counts[y]), cmp.Compare(y, x))
		})
		b.WriteString(docLine + varTag + space + best + space + variable + name + token.TextNewline)
	}
	b.WriteString(docClose)
	return b.String()
}

func (r *reducer) refines(src string, doc ast.Span) bool {
	if doc.End <= doc.Start {
		return false
	}
	r.doc.Parse(src, doc)
	for _, t := range r.doc.Tags {
		switch {
		case t.Kind == phpdoc.TagReturn && t.Prefix != phpdoc.NoPrefix,
			t.Kind == phpdoc.TagAssert, t.Kind == phpdoc.TagAssertIfTrue, t.Kind == phpdoc.TagAssertIfFalse:
			return true
		}
	}
	return false
}

func signature(src string, n ast.Node, body ast.Block) string {
	if body.IsNil() {
		return n.Span().Text(src) + token.TextNewline
	}
	return strings.TrimSpace(src[n.Span().Start:body.Span().Start]) + emptyBody
}

func (r *reducer) overlay(tree *ast.File, src string) string {
	var b strings.Builder
	for _, st := range tree.Program().Stmts().All() {
		ns, ok := ast.As[ast.Namespace](st)
		if !ok {
			continue
		}
		var body strings.Builder
		for _, inner := range ns.Stmts().All() {
			r.overlayStmt(&body, src, inner.Node())
		}
		if body.Len() == 0 {
			continue
		}
		b.WriteString(namespaceAt)
		if !ns.Name().IsNil() {
			b.WriteString(ns.Name().Span().Text(src) + space)
		}
		b.WriteString(openBrace + token.TextNewline)
		for _, inner := range ns.Stmts().All() {
			if inner.Kind() == ast.KindUse {
				b.WriteString(inner.Span().Text(src) + token.TextNewline)
			}
		}
		b.WriteString(body.String())
		b.WriteString(closeBrace + token.TextNewline)
	}
	if b.Len() == 0 {
		return token.TextNone
	}
	return fileStart + b.String()
}

func (r *reducer) overlayStmt(b *strings.Builder, src string, n ast.Node) {
	if fn, ok := ast.As[ast.FunctionDecl](n); ok {
		if r.refines(src, fn.Doc()) {
			b.WriteString(r.docs[fn.Doc().Start] + signature(src, n, fn.Body()))
		}
		return
	}
	decl, ok := symbols.ClassDeclOf(n)
	if !ok || decl.Name.IsNil() {
		return
	}
	var members strings.Builder
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if ok && r.refines(src, method.Doc()) {
			members.WriteString(r.docs[method.Doc().Start] + signature(src, m.Node(), method.Body()))
		}
	}
	if members.Len() == 0 {
		return
	}
	b.WriteString(decl.Kind.String() + space + decl.Name.Span().Text(src) + space + openBrace + token.TextNewline)
	b.WriteString(members.String())
	b.WriteString(closeBrace + token.TextNewline)
}
