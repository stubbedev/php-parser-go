package wordpress

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	applyFilters       = "apply_filters"
	applyFiltersRef    = "apply_filters_ref_array"
	applyFiltersOld    = "apply_filters_deprecated"
	namespaceSeparator = string(rune(token.CharBackslash))
)

type documented struct {
	hook string
	doc  ast.Span
}

type hookScanner struct {
	tokens []lexer.Token
	found  []documented
	doc    phpdoc.Doc
}

func filterFunction(name string) bool {
	name = strings.TrimPrefix(name, namespaceSeparator)
	return strings.EqualFold(name, applyFilters) || strings.EqualFold(name, applyFiltersRef) || strings.EqualFold(name, applyFiltersOld)
}

func (h *hookScanner) scan(s *Site, path, src string) error {
	if !strings.Contains(src, applyFilters) {
		return nil
	}
	h.tokens = lexer.AppendSyntax(h.tokens[:0], src, token.Latest)
	h.found = h.found[:0]
	namespaced := false
	for i, t := range h.tokens {
		namespaced = namespaced || t.Kind == token.Namespace
		if (t.Kind == token.Identifier || t.Kind == token.NameFullyQualified) && filterFunction(t.Text(src)) {
			h.call(s, src, i)
		}
	}
	if len(h.found) == 0 {
		return nil
	}
	if !namespaced {
		h.record(s, src, globalScope{})
		return nil
	}
	if err := parser.Inspect(src, token.Latest, func(tree *ast.File) {
		h.record(s, src, fileScope{names: names.Resolve(tree, src)})
	}); err != nil {
		return fmt.Errorf(errParsing, path, err)
	}
	return nil
}

func (h *hookScanner) significant(i, step int) (lexer.Token, int) {
	for i += step; i >= 0 && i < len(h.tokens); i += step {
		if k := h.tokens[i].Kind; k != token.Comment && k != token.DocComment {
			return h.tokens[i], i
		}
	}
	return lexer.Token{}, -1
}

func (h *hookScanner) call(s *Site, src string, at int) {
	switch prev, _ := h.significant(at, -1); prev.Kind {
	case token.ObjectOperator, token.NullsafeObjectOperator, token.DoubleColon, token.Function:
		return
	}
	open, i := h.significant(at, 1)
	if open.Kind != token.LeftParen {
		return
	}
	lit, _ := h.significant(i, 1)
	if lit.Kind != token.ConstantString {
		return
	}
	hook, ok := lexer.Unquote(lit.Text(src))
	if _, seen := s.hooks[hook]; !ok || seen {
		return
	}
	for j := at - 1; j >= 0; j-- {
		switch h.tokens[j].Kind {
		case token.DocComment:
			h.found = append(h.found, documented{hook: hook, doc: ast.Span{Start: h.tokens[j].Start, End: h.tokens[j].End}})
			return
		case token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag, token.CloseTag:
			return
		}
	}
}

func (h *hookScanner) record(s *Site, src string, scope types.Scope) {
	for _, f := range h.found {
		if _, seen := s.hooks[f.hook]; seen {
			continue
		}
		h.doc.Parse(src, f.doc)
		tag, ok := firstParam(&h.doc, src)
		if !ok {
			continue
		}
		t, err := s.arena.FromDoc(tag.Type, scope)
		if err != nil {
			continue
		}
		s.hooks[strings.Clone(f.hook)] = t
	}
}

func firstParam(d *phpdoc.Doc, src string) (*phpdoc.Tag, bool) {
	var best *phpdoc.Tag
	for t := range d.TagsOf(phpdoc.TagParam) {
		switch {
		case best == nil:
			best = t
		case t.Variable.Text(src) == best.Variable.Text(src) && prefixRank(t.Prefix) > prefixRank(best.Prefix):
			best = t
		}
	}
	return best, best != nil
}

func prefixRank(p phpdoc.Prefix) int {
	switch p {
	case phpdoc.PHPStan:
		return 2
	case phpdoc.Psalm:
		return 1
	}
	return 0
}

type globalScope struct{}

func (globalScope) Class(name string, _ uint32) string {
	return strings.TrimPrefix(name, namespaceSeparator)
}
func (globalScope) Template(string) (types.Type, bool) { return types.Type{}, false }
func (globalScope) Alias(string) (types.Type, bool)    { return types.Type{}, false }
func (globalScope) Self() string                       { return token.TextNone }
func (globalScope) Parent() string                     { return token.TextNone }

type fileScope struct {
	globalScope
	names *names.Table
}

func (f fileScope) Class(name string, at uint32) string { return f.names.Class(name, at) }
