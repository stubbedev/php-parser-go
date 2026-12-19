package types

import (
	"bytes"
	"slices"

	"github.com/stubbedev/php-parser-go/internal/intern"
	"github.com/stubbedev/php-parser-go/internal/packed"
	"github.com/stubbedev/php-parser-go/token"
)

type ID uint32

type node struct {
	kind  Kind
	aux   uint8
	flags flag
	a     uint32
	b     uint32
	c     uint32
	d     uint32
	e     uint32
}

type fields uint8

const (
	typeA fields = 1 << iota
	typeB
	typeE
	textAB
	textCD
	listCD
)

var layouts = [numKinds]fields{
	KindClassString:    typeA,
	KindStringLit:      textAB,
	KindClassStringLit: textAB,
	KindParamRef:       textAB,
	KindNamed:          textAB | listCD,
	KindEnumCase:       textAB | textCD,
	KindClassConst:     textAB | textCD,
	KindAlias:          textAB | textCD,
	KindTemplate:       textAB | textCD | typeE,
	KindObjectShape:    listCD,
	KindIntersection:   listCD,
	KindUnion:          listCD,
	KindConditional:    listCD,
	KindOperator:       listCD,
	KindArray:          typeA | typeB,
	KindList:           typeB,
	KindIterable:       typeA | typeB,
	KindShape:          typeA | typeB | listCD,
	KindShapeItem:      typeA | typeB,
	KindCallable:       typeA | listCD,
	KindParam:          typeA | typeB | textCD,
}

func (f fields) has(x fields) bool { return f&x != 0 }

type Arena struct {
	nodes    []node
	lists    []ID
	text     []byte
	texts    intern.Set
	seen     []slot
	scratch  []ID
	norm     *Checker
	parts    []Type
	keyIndex map[ID]keySlots
}

func NewArena() *Arena {
	return &Arena{nodes: []node{{}}, texts: intern.New()}
}

func (a *Arena) Reset() {
	a.nodes, a.lists, a.text = a.nodes[:1], a.lists[:0], a.text[:0]
	a.texts.Reset()
	clear(a.seen)
}

func (a *Arena) Freeze() {
	a.nodes, a.lists, a.text = slices.Clip(a.nodes), slices.Clip(a.lists), slices.Clip(a.text)
	a.texts, a.seen, a.scratch, a.norm, a.parts, a.keyIndex = intern.Set{}, nil, nil, nil, nil, nil
}

func (a *Arena) Len() int { return len(a.nodes) - 1 }

func (a *Arena) Type(id ID) Type { return Type{a, id} }

func (a *Arena) str(at, length uint32) string { return packed.Text(a.text[at : at+length]) }

func (a *Arena) intern(s string) (uint32, uint32) { return a.internJoined(s, token.TextNone) }

func (a *Arena) internJoined(x, y string) (uint32, uint32) {
	var at uint32
	a.text, at = a.texts.Dedupe(append(append(a.text, x...), y...), len(a.text))
	return at, uint32(len(x) + len(y))
}

func (a *Arena) list(n node) []ID { return a.lists[n.c : n.c+n.d] }

const (
	hashMultiplier = 0x9E3779B97F4A7C15
	hashShift      = 29
	halfWord       = 32
	auxShift       = 8
	flagsShift     = 16
)

func mix(h, v uint64) uint64 {
	h = (h ^ v) * hashMultiplier
	return h ^ h>>hashShift
}

func (a *Arena) hash(n node) uint64 {
	c, listed := n.c, layouts[n.kind].has(listCD)
	if listed {
		c = 0
	}
	h := mix(0, uint64(n.kind)|uint64(n.aux)<<auxShift|uint64(n.flags)<<flagsShift|uint64(n.a)<<halfWord)
	h = mix(h, uint64(n.b)|uint64(c)<<halfWord)
	h = mix(h, uint64(n.d)|uint64(n.e)<<halfWord)
	if listed {
		for _, id := range a.list(n) {
			h = mix(h, uint64(id))
		}
	}
	return h
}

func (a *Arena) same(x, y node) bool {
	if !layouts[x.kind].has(listCD) {
		return x == y
	}
	xc, yc := x.c, y.c
	x.c, y.c = 0, 0
	return x == y && bytes.Equal(packed.Bytes(a.lists[xc:xc+x.d]), packed.Bytes(a.lists[yc:yc+y.d]))
}

func (a *Arena) templated(n node) bool {
	if n.kind == KindTemplate {
		return true
	}
	f := layouts[n.kind]
	switch {
	case f.has(typeA) && a.nodes[n.a].flags&flagTemplate != 0,
		f.has(typeB) && a.nodes[n.b].flags&flagTemplate != 0,
		f.has(typeE) && a.nodes[n.e].flags&flagTemplate != 0:
		return true
	case !f.has(listCD):
		return false
	}
	for _, id := range a.list(n) {
		if a.nodes[id].flags&flagTemplate != 0 {
			return true
		}
	}
	return false
}

type slot struct {
	hash uint32
	id   ID
}

const (
	minSlots     = 16
	loadNumer    = 3
	loadDenom    = 4
	growthFactor = 2
)

func (a *Arena) add(n node) Type {
	n.flags &^= flagTemplate
	if a.templated(n) {
		n.flags |= flagTemplate
	}
	if loadDenom*len(a.nodes) >= loadNumer*len(a.seen) {
		a.rehash()
	}
	h := uint32(a.hash(n))
	mask := uint32(len(a.seen) - 1)
	for i := h & mask; ; i = (i + 1) & mask {
		s := a.seen[i]
		if s.id == 0 {
			id := ID(len(a.nodes))
			a.nodes = append(a.nodes, n)
			a.seen[i] = slot{h, id}
			return a.Type(id)
		}
		if s.hash != h || !a.same(a.nodes[s.id], n) {
			continue
		}
		if layouts[n.kind].has(listCD) && n.c+n.d == uint32(len(a.lists)) {
			a.lists = a.lists[:n.c]
		}
		return a.Type(s.id)
	}
}

func (a *Arena) rehash() {
	size := max(minSlots, growthFactor*len(a.seen))
	for loadDenom*len(a.nodes) >= loadNumer*size {
		size *= growthFactor
	}
	a.seen = make([]slot, size)
	mask := uint32(len(a.seen) - 1)
	for id := 1; id < len(a.nodes); id++ {
		h := uint32(a.hash(a.nodes[id]))
		i := h & mask
		for a.seen[i].id != 0 {
			i = (i + 1) & mask
		}
		a.seen[i] = slot{h, ID(id)}
	}
}

func (a *Arena) own(t Type) ID {
	if t.a == a || t.IsNil() {
		return t.id
	}
	return a.Import(t).id
}

func (a *Arena) withList(n node, items []Type) Type {
	mark := len(a.scratch)
	for _, t := range items {
		id := a.own(t)
		a.scratch = append(a.scratch, id)
	}
	out := a.withIDs(n, a.scratch[mark:])
	a.scratch = a.scratch[:mark]
	return out
}

func (a *Arena) withIDs(n node, ids []ID) Type {
	n.c, n.d = uint32(len(a.lists)), uint32(len(ids))
	a.lists = append(a.lists, ids...)
	return a.add(n)
}

func (a *Arena) Import(t Type) Type {
	if t.a == a || t.IsNil() {
		return t
	}
	src := *t.n()
	n := src
	f := layouts[n.kind]
	if f.has(typeA) {
		n.a = uint32(a.own(t.a.Type(ID(src.a))))
	}
	if f.has(typeB) {
		n.b = uint32(a.own(t.a.Type(ID(src.b))))
	}
	if f.has(typeE) {
		n.e = uint32(a.own(t.a.Type(ID(src.e))))
	}
	if f.has(textAB) {
		n.a, n.b = a.intern(t.a.str(src.a, src.b))
	}
	if f.has(textCD) {
		n.c, n.d = a.intern(t.a.str(src.c, src.d))
	}
	if !f.has(listCD) {
		return a.add(n)
	}
	mark := len(a.scratch)
	for _, child := range t.a.list(src) {
		id := a.own(t.a.Type(child))
		a.scratch = append(a.scratch, id)
	}
	out := a.withIDs(n, a.scratch[mark:])
	a.scratch = a.scratch[:mark]
	return out
}
