package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	errRendered    = "%s: rendered declaration does not parse: %s at %d in\n%s"
	errStray       = "%s: issue %q outside a doc tag in\n%s"
	reasonLeftover = "the type does not cover the tag text"
)

type drop struct {
	key    string
	tag    string
	reason string
}

func scan(src string) (*codex.File, []ast.Error, error) {
	var f *codex.File
	var syntax []ast.Error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		syntax = tree.Errors
		f = codex.Scan(tree, src, names.Resolve(tree, src))
	})
	return f, syntax, err
}

func validate(d *decl) (*codex.File, []drop, error) {
	var drops []drop
	for {
		var p printer
		p.file([]*decl{d})
		src := p.b.String()
		if p.dropLeftovers(d.key, &drops) {
			continue
		}
		f, syntax, err := scan(src)
		if err != nil {
			return nil, nil, err
		}
		if len(syntax) > 0 {
			return nil, nil, fmt.Errorf(errRendered, d.key, syntax[0].Message, syntax[0].Start, src)
		}
		clean := true
		for issue := range f.Issues() {
			t, ok := p.tagAt(int(issue.Span().Start))
			if !ok {
				return nil, nil, fmt.Errorf(errStray, d.key, issue.Message(), src)
			}
			clean = false
			if !t.dropped {
				t.dropped = true
				drops = append(drops, drop{key: d.key, tag: t.String(), reason: issue.Message()})
			}
		}
		if clean {
			return f, drops, nil
		}
	}
}

func (p *printer) dropLeftovers(key string, drops *[]drop) bool {
	var doc phpdoc.Doc
	found := false
	for _, s := range p.spans {
		line := token.TextDocCommentStart + p.b.String()[s.start:s.end] + space + token.TextBlockCommentEnd
		doc.Parse(line, ast.Span{Start: 0, End: uint32(len(line))})
		if len(doc.Errors) == 0 && len(doc.Tags) == 1 && doc.Tags[0].Description.End == doc.Tags[0].Description.Start {
			continue
		}
		s.tag.dropped, found = true, true
		*drops = append(*drops, drop{key: key, tag: s.tag.String(), reason: reasonLeftover})
	}
	return found
}

type narrower struct {
	checker *types.Checker
	arena   *types.Arena
}

func (n narrower) filter(d *decl, f *codex.File) int {
	dropped := 0
	if d.fn != nil {
		for m := range f.Functions() {
			dropped += n.callable(d.fn, m)
		}
		return dropped
	}
	if d.class == nil {
		return 0
	}
	for c := range f.Classes() {
		for m := range c.Members() {
			if m.Kind() != symbols.Method || m.Origin() != codex.Declared {
				continue
			}
			for i := range d.class.methods {
				if strings.EqualFold(d.class.methods[i].name, m.Name()) {
					dropped += n.callable(&d.class.methods[i], m)
				}
			}
		}
	}
	return dropped
}

func (n narrower) callable(c *callable, scanned codex.Member) int {
	native := c.base
	if native.File() == nil {
		native = scanned
	}
	dropped := 0
	if !n.narrows(native.Native(), scanned.DocType()) {
		dropped += c.drop(roleReturn, 0)
	}
	nativeParams := slices.Collect(native.Params())
	for i, p := range slices.Collect(scanned.Params()) {
		if i >= len(nativeParams) {
			continue
		}
		doc := p.DocType()
		nativeType := nativeParams[i].Native()
		if n.dropsNull(nativeType, doc) {
			doc = n.arena.Union(doc, n.arena.Null())
			c.admitNull(i)
		}
		if !n.narrows(nativeType, doc) {
			dropped += c.drop(roleParam, i)
		}
	}
	return dropped
}

func (n narrower) dropsNull(native, doc types.Type) bool {
	if native.IsNil() || doc.IsNil() || native.Kind() == types.KindMixed {
		return false
	}
	null := n.arena.Null()
	return n.checker.Contains(native, null) && !n.checker.Contains(doc, null)
}

func (c *callable) admitNull(index int) {
	for i := range c.tags {
		if t := &c.tags[i]; t.role == roleParam && t.index == index && !t.dropped {
			t.text = token.TextNull + phpdoc.TextUnion + t.text
		}
	}
}

func (n narrower) narrows(native, doc types.Type) bool {
	if doc.IsNil() {
		return true
	}
	if native.IsNil() {
		native = n.arena.Mixed(types.MixedAny)
	}
	return doc.String() != native.String() && n.checker.Contains(native, doc)
}

func (c *callable) drop(r role, index int) int {
	dropped := 0
	for i := range c.tags {
		t := &c.tags[i]
		if t.role == r && t.index == index && !t.dropped {
			t.dropped = true
			dropped++
		}
	}
	return dropped
}
