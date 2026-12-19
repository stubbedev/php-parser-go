package cursor

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/token"
)

type NameKind uint8

const (
	NameNew NameKind = iota + 1
	NameUse
	NameAttribute
	NamePipe
)

type NameSlot struct {
	Kind    NameKind
	Partial string
}

func NameSlotAt(tree *ast.File, src string, off uint32) (NameSlot, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	var slot NameSlot
	found := false
	cur.visit(tree.Program().Node(), func(n ast.Node) {
		if s, ok, decided := cur.nameSlot(n); decided {
			slot, found = s, ok
		}
	})
	return slot, found
}

func (cur cursor) nameSlot(n ast.Node) (NameSlot, bool, bool) {
	switch n.Kind() {
	case ast.KindNew:
		return cur.newSlot(ast.Narrow[ast.New](n))
	case ast.KindUse:
		return cur.useSlot(ast.Narrow[ast.Use](n))
	case ast.KindTraitUse:
		return cur.traitUseSlot(ast.Narrow[ast.TraitUse](n))
	case ast.KindAttributeGroup:
		return cur.attributeSlot(ast.Narrow[ast.AttributeGroup](n))
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](n)
		if b.Op() == token.Pipe && ast.IsMissing(b.Right()) && cur.tokenIn(b.Left().Span().End, cur.off, token.Pipe) {
			return NameSlot{Kind: NamePipe}, true, true
		}
	}
	return NameSlot{}, false, false
}

func (cur cursor) newSlot(n ast.New) (NameSlot, bool, bool) {
	if !n.Anonymous().IsNil() {
		return NameSlot{}, false, false
	}
	if ast.IsMissing(n.Class()) {
		if cur.off < n.Span().Start+uint32(len(token.New.Text())) {
			return NameSlot{}, false, false
		}
		return NameSlot{Kind: NameNew}, true, true
	}
	if n.Class().Kind() != ast.KindConstFetch {
		return NameSlot{}, false, false
	}
	if partial, ok := cur.nameBefore(n.Class().Node()); ok {
		return NameSlot{Kind: NameNew, Partial: partial}, true, true
	}
	return NameSlot{}, false, false
}

func (cur cursor) useSlot(n ast.Use) (NameSlot, bool, bool) {
	if !cur.inStatement(n.Span(), token.Use) {
		return NameSlot{}, false, false
	}
	slot := NameSlot{Kind: NameUse}
	if prefix := n.Prefix(); !prefix.IsNil() {
		if partial, ok := cur.nameBefore(prefix.Node()); ok {
			slot.Partial = partial
			return slot, true, true
		}
		slot.Partial = prefix.Span().Text(cur.src) + string(token.CharBackslash)
	}
	for _, item := range n.Items().All() {
		if item.Name().IsNil() {
			continue
		}
		if partial, ok := cur.nameBefore(item.Name().Node()); ok {
			slot.Partial += partial
			break
		}
	}
	return slot, true, true
}

func (cur cursor) traitUseSlot(n ast.TraitUse) (NameSlot, bool, bool) {
	if !cur.inStatement(n.Span(), token.Use) {
		return NameSlot{}, false, false
	}
	for _, name := range n.Traits().All() {
		if name.IsNil() {
			continue
		}
		if partial, ok := cur.nameBefore(name.Node()); ok {
			return NameSlot{Kind: NameUse, Partial: partial}, true, true
		}
	}
	if n.Adaptations().Len() > 0 {
		return NameSlot{}, false, true
	}
	return NameSlot{Kind: NameUse}, true, true
}

func (cur cursor) attributeSlot(g ast.AttributeGroup) (NameSlot, bool, bool) {
	if cur.off < g.Span().Start+uint32(len(token.TextAttribute)) || !cur.beforeCloser(g.Span(), token.CharRightBracket) {
		return NameSlot{}, false, false
	}
	slot := NameSlot{Kind: NameAttribute}
	for _, attr := range g.Attrs().All() {
		if args := attr.Args().Span(); !attr.Args().IsNil() && args.Start < cur.off && cur.off <= args.End {
			return NameSlot{}, false, true
		}
		if attr.Name().IsNil() {
			continue
		}
		if partial, ok := cur.nameBefore(attr.Name().Node()); ok {
			slot.Partial = partial
			break
		}
	}
	return slot, true, true
}

func (cur cursor) nameBefore(n ast.Node) (string, bool) {
	span := n.Span()
	if cur.off < span.Start || cur.off > span.End {
		return token.TextNone, false
	}
	return cur.src[span.Start:cur.off], true
}

func (cur cursor) inStatement(span ast.Span, keyword token.Kind) bool {
	return cur.off > span.Start+uint32(len(keyword.Text())) && cur.beforeCloser(span, token.CharSemicolon)
}

func (cur cursor) beforeCloser(span ast.Span, closer byte) bool {
	if span.End > span.Start && cur.src[span.End-1] == closer {
		return cur.off < span.End
	}
	return cur.off <= span.End
}
