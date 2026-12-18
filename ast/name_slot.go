package ast

import (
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

func NameSlotAt(tree *File, src string, off uint32) (NameSlot, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	var slot NameSlot
	found := false
	cur.visit(tree.Program().Node(), func(n Node) {
		if s, ok, decided := cur.nameSlot(n); decided {
			slot, found = s, ok
		}
	})
	return slot, found
}

func (cur cursor) nameSlot(n Node) (NameSlot, bool, bool) {
	switch n.Kind() {
	case KindNew:
		return cur.newSlot(New{node: n.node})
	case KindUse:
		return cur.useSlot(Use{node: n.node})
	case KindTraitUse:
		return cur.traitUseSlot(TraitUse{node: n.node})
	case KindAttributeGroup:
		return cur.attributeSlot(AttributeGroup{node: n.node})
	case KindBinary:
		b := Binary{node: n.node}
		if b.Op() == token.Pipe && IsMissing(b.Right()) && cur.tokenIn(b.Left().Span().End, cur.off, token.Pipe) {
			return NameSlot{Kind: NamePipe}, true, true
		}
	}
	return NameSlot{}, false, false
}

func (cur cursor) newSlot(n New) (NameSlot, bool, bool) {
	if !n.Anonymous().IsNil() {
		return NameSlot{}, false, false
	}
	if IsMissing(n.Class()) {
		if cur.off < n.Span().Start+uint32(len(token.New.Text())) {
			return NameSlot{}, false, false
		}
		return NameSlot{Kind: NameNew}, true, true
	}
	if n.Class().Kind() != KindConstFetch {
		return NameSlot{}, false, false
	}
	if partial, ok := cur.nameBefore(n.Class().Node()); ok {
		return NameSlot{Kind: NameNew, Partial: partial}, true, true
	}
	return NameSlot{}, false, false
}

func (cur cursor) useSlot(n Use) (NameSlot, bool, bool) {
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

func (cur cursor) traitUseSlot(n TraitUse) (NameSlot, bool, bool) {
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

func (cur cursor) attributeSlot(g AttributeGroup) (NameSlot, bool, bool) {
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

func (cur cursor) nameBefore(n Node) (string, bool) {
	span := n.Span()
	if cur.off < span.Start || cur.off > span.End {
		return "", false
	}
	return cur.src[span.Start:cur.off], true
}

func (cur cursor) inStatement(span Span, keyword token.Kind) bool {
	return cur.off > span.Start+uint32(len(keyword.Text())) && cur.beforeCloser(span, token.CharSemicolon)
}

func (cur cursor) beforeCloser(span Span, closer byte) bool {
	if span.End > span.Start && cur.src[span.End-1] == closer {
		return cur.off < span.End
	}
	return cur.off <= span.End
}
