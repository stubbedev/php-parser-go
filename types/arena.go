package types

import (
	"bytes"
	"hash/maphash"
	"slices"

	"github.com/stubbedev/php-parser-go/internal/intern"
	"github.com/stubbedev/php-parser-go/internal/packed"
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
	KindParam:          typeA | textCD,
}

func (f fields) has(x fields) bool { return f&x != 0 }

type Arena struct {
	nodes   []node
	lists   []ID
	text    []byte
	texts   intern.Set
	seed    maphash.Seed
	seen    map[uint64]ID
	scratch []ID
	norm    *Checker
	parts   []Type
}

func NewArena() *Arena {
	return &Arena{nodes: []node{{}}, texts: intern.New(), seed: maphash.MakeSeed(), seen: map[uint64]ID{}}
}

func (a *Arena) Reset() {
	a.nodes, a.lists, a.text = a.nodes[:1], a.lists[:0], a.text[:0]
	a.texts.Reset()
	clear(a.seen)
}

func (a *Arena) Freeze() {
	a.nodes, a.lists, a.text = slices.Clip(a.nodes), slices.Clip(a.lists), slices.Clip(a.text)
	a.texts, a.seen, a.scratch, a.norm, a.parts = intern.Set{}, nil, nil, nil, nil
}

func (a *Arena) Len() int { return len(a.nodes) - 1 }

func (a *Arena) Type(id ID) Type { return Type{a, id} }

func (a *Arena) str(at, length uint32) string { return packed.Text(a.text[at : at+length]) }

func (a *Arena) intern(s string) (uint32, uint32) {
	var at uint32
	a.text, at = a.texts.Dedupe(append(a.text, s...), len(a.text))
	return at, uint32(len(s))
}

func (a *Arena) list(n node) []ID { return a.lists[n.c : n.c+n.d] }

func (a *Arena) hash(n node) uint64 {
	var h maphash.Hash
	h.SetSeed(a.seed)
	key := n
	if layouts[n.kind].has(listCD) {
		key.c = 0
		_, _ = h.Write(packed.Bytes(a.list(n)))
	}
	_, _ = h.Write(packed.Of(&key))
	return h.Sum64()
}

func (a *Arena) same(x, y node) bool {
	if !layouts[x.kind].has(listCD) {
		return x == y
	}
	xc, yc := x.c, y.c
	x.c, y.c = 0, 0
	return x == y && bytes.Equal(packed.Bytes(a.lists[xc:xc+x.d]), packed.Bytes(a.lists[yc:yc+y.d]))
}

func (a *Arena) add(n node) Type {
	h := a.hash(n)
	if id, ok := a.seen[h]; ok && a.same(a.nodes[id], n) {
		if layouts[n.kind].has(listCD) && n.c+n.d == uint32(len(a.lists)) {
			a.lists = a.lists[:n.c]
		}
		return a.Type(id)
	}
	id := ID(len(a.nodes))
	a.nodes = append(a.nodes, n)
	if _, ok := a.seen[h]; !ok {
		a.seen[h] = id
	}
	return a.Type(id)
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
