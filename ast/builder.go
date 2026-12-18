package ast

import (
	"errors"
	"fmt"
	"runtime"
	"slices"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/php-parser-go/internal/offheap"
	"github.com/stubbedev/php-parser-go/token"
)

type Builder struct {
	file  *File
	work  *workspace
	nodes []record
	extra []uint32
	docs  []DocComment
	stack []NodeID
	lost  []uint32
	seen  []bool
	open  int
	err   error
}

type workspace struct {
	nodes memory.Slice[record]
	extra memory.Slice[uint32]
	docs  memory.Slice[DocComment]
}

const minGrowth = 256

func grow[T any](mem *memory.Slice[T], used []T, n int) ([]T, error) {
	next, err := memory.ResizeSlice(&offheap.Allocator, *mem, max(len(used)+n, 2*cap(used), minGrowth))
	*mem = next
	return next.Elems()[:len(used)], err
}

func freeUnusedWorkspace(w *workspace) {
	err := errors.Join(
		memory.FreeSlice(&offheap.Allocator, w.nodes),
		memory.FreeSlice(&offheap.Allocator, w.extra),
		memory.FreeSlice(&offheap.Allocator, w.docs),
	)
	if err != nil {
		panic(fmt.Errorf(errFreeingBuilder, err))
	}
}

// NewBuilder returns a Builder for one tree after another: Finish hands over
// the tree and starts the next. Its memory is freed when it becomes
// unreachable.
func NewBuilder() *Builder {
	b := &Builder{work: &workspace{}}
	runtime.AddCleanup(b, freeUnusedWorkspace, b.work)
	b.start()
	return b
}

func (b *Builder) start() {
	b.file, b.err, b.open = &File{}, nil, 0
	b.nodes, b.extra, b.docs, b.stack = b.nodes[:0], b.extra[:0], b.docs[:0], b.stack[:0]
	b.file.nodes, b.file.extra, b.file.docs = b.nodes[:cap(b.nodes)], b.extra[:cap(b.extra)], b.docs
	b.add(KindInvalid, Span{}, token.Invalid, 0, 0)
	empty, _ := b.reserve(1)
	empty[0] = 0
}

func (b *Builder) fail(err error) {
	if b.err == nil {
		b.err = err
	}
}

func (b *Builder) add(kind Kind, span Span, tok token.Kind, flags uint8, data uint32) node {
	if len(b.nodes) == cap(b.nodes) && !b.growNodes(1) {
		return node{f: b.file}
	}
	id := NodeID(len(b.nodes))
	b.nodes = b.nodes[:id+1]
	r := &b.nodes[id]
	r.span, r.data, r.token, r.kind, r.flags = span, data, tok, kind, flags
	return node{b.file, id}
}

func (b *Builder) growNodes(n int) bool {
	nodes, err := grow(&b.work.nodes, b.nodes, n)
	b.nodes, b.file.nodes = nodes, nodes[:cap(nodes)]
	if err != nil {
		b.fail(fmt.Errorf(errAddingNodes, n, err))
		return false
	}
	return true
}

func (b *Builder) reserve(n int) ([]uint32, uint32) {
	at := len(b.extra)
	if at+n > cap(b.extra) {
		extra, err := grow(&b.work.extra, b.extra, n)
		b.extra, b.file.extra = extra, extra[:cap(extra)]
		if err != nil {
			b.fail(fmt.Errorf(errAddingWords, n, err))
			b.lost = slices.Grow(b.lost[:0], n)[:n]
			return b.lost, 0
		}
	}
	b.extra = b.extra[:at+n]
	return b.extra[at:], uint32(at)
}

func (b *Builder) AddDoc(d DocComment) {
	if len(b.docs) == cap(b.docs) {
		docs, err := grow(&b.work.docs, b.docs, 1)
		b.docs = docs
		if err != nil {
			b.fail(fmt.Errorf(errAddingDoc, err))
			return
		}
	}
	b.docs = append(b.docs, d)
	b.file.docs = b.docs
}

func (b *Builder) Docs() []DocComment { return b.docs }

func (b *Builder) Parenthesize(e Expr) {
	b.file.nodes[e.id].flags |= 1 << parenthesizedBit
}

func (b *Builder) Destructure(e Expr) Expr {
	arr, ok := As[Array](e)
	if !ok || !arr.Short() {
		return e
	}
	return b.AddList(ListData{Span: arr.Span(), Short: true, Items: b.DestructureItems(arr.Items())}).Expr()
}

func (b *Builder) DestructureItems(items Nodes[ArrayItem]) Nodes[ArrayItem] {
	for _, item := range items.All() {
		if !item.IsNil() {
			item.setValue(b.Destructure(item.Value()))
		}
	}
	return items
}

type NodesBuilder[T View[T]] struct {
	b     *Builder
	from  int
	level int
}

func StartNodes[T View[T]](b *Builder) NodesBuilder[T] {
	b.open++
	return NodesBuilder[T]{b: b, from: len(b.stack), level: b.open}
}

func (l NodesBuilder[T]) Add(n T) {
	l.checkOpen()
	l.b.stack = append(l.b.stack, n.base().id)
}

func (l NodesBuilder[T]) Len() int { return len(l.b.stack) - l.from }

func (l NodesBuilder[T]) Finish() Nodes[T] {
	l.checkOpen()
	l.b.open--
	ids := l.b.stack[l.from:]
	l.b.stack = l.b.stack[:l.from]
	return writeNodes[T](l.b, len(ids), func(i int) NodeID { return ids[i] })
}

func (l NodesBuilder[T]) checkOpen() {
	if l.b.open != l.level {
		panic(fmt.Sprintf(msgListsInterleaved, l.level, l.b.open))
	}
}

func NodesOf[T View[T]](b *Builder, items []T) Nodes[T] {
	return writeNodes[T](b, len(items), func(i int) NodeID { return items[i].base().id })
}

func writeNodes[T View[T]](b *Builder, n int, id func(int) NodeID) Nodes[T] {
	if n == 0 {
		return Nodes[T]{f: b.file}
	}
	dst, at := b.reserve(n + 1)
	dst[0] = uint32(n)
	for i := range n {
		dst[i+1] = uint32(id(i))
	}
	return Nodes[T]{b.file, at}
}

func (b *Builder) Finish(root Program) (*File, error) {
	f, err := b.file, b.err
	defer b.start()
	f.nodes, f.extra, f.docs = nil, nil, nil
	if err != nil {
		return nil, err
	}
	f.root = root.id
	if err := f.adopt(b.nodes, b.extra, b.docs); err != nil {
		return nil, err
	}
	return f, nil
}

type Mark struct {
	nodes uint32
	extra uint32
}

func (b *Builder) Mark() Mark {
	return Mark{nodes: uint32(len(b.nodes)), extra: uint32(len(b.extra))}
}

type Subtree struct {
	From  *File
	Start Mark
	End   Mark
	Root  NodeID
	Shift int32
}

type Relocation struct {
	from, to Mark
	count    uint32
}

type IDRange struct {
	Start, End NodeID
}

func (r Relocation) From() IDRange {
	return IDRange{Start: NodeID(r.from.nodes), End: NodeID(r.from.nodes + r.count)}
}

func (r Relocation) To() IDRange {
	return IDRange{Start: NodeID(r.to.nodes), End: NodeID(r.to.nodes + r.count)}
}

func (r Relocation) Mark(m Mark) Mark {
	return Mark{nodes: m.nodes - r.from.nodes + r.to.nodes, extra: m.extra - r.from.extra + r.to.extra}
}

func (r Relocation) ID(id NodeID) NodeID {
	if id == 0 {
		return 0
	}
	return id - NodeID(r.from.nodes) + NodeID(r.to.nodes)
}

func Graft[T View[T]](b *Builder, t Subtree) (T, Relocation) {
	var root T
	t.From.checkOpen()
	defer runtime.KeepAlive(t.From)
	to := b.Mark()
	moved := Relocation{from: t.Start, to: to, count: t.End.nodes - t.Start.nodes}
	count := int(moved.count)
	if len(b.nodes)+count > cap(b.nodes) && !b.growNodes(count) {
		return root, moved
	}
	words, _ := b.reserve(int(t.End.extra - t.Start.extra))
	if b.err != nil {
		return root, moved
	}
	copy(words, t.From.extra[t.Start.extra:t.End.extra])
	records := b.nodes[len(b.nodes) : len(b.nodes)+count]
	b.nodes = b.nodes[:len(b.nodes)+count]
	copy(records, t.From.nodes[t.Start.nodes:t.End.nodes])
	g := grafter{
		words:   words,
		ids:     remap{from: t.Start.nodes, to: to.nodes, end: t.End.nodes},
		offsets: remap{from: t.Start.extra, to: to.extra, end: t.End.extra},
		shift:   t.Shift,
	}
	if !g.unmoved() {
		b.seen = slices.Grow(b.seen[:0], len(words))[:len(words)]
		clear(b.seen)
		g.seen = b.seen
		for i := range records {
			r := &records[i]
			r.span = Span{Start: g.moved(r.span.Start), End: g.moved(r.span.End)}
			r.data = g.data(*r)
		}
	}
	return root.wrap(node{b.file, moved.ID(t.Root)}), moved
}

type remap struct {
	from, to, end uint32
}

func (m remap) apply(w uint32) uint32 {
	if w == 0 {
		return 0
	}
	if w < m.from || w >= m.end {
		panic(fmt.Sprintf(msgGraftOutside, w, m.from, m.end))
	}
	return w - m.from + m.to
}

type grafter struct {
	words        []uint32
	seen         []bool
	ids, offsets remap
	shift        int32
}

func (g *grafter) unmoved() bool {
	return g.shift == 0 && g.ids.from == g.ids.to && g.offsets.from == g.offsets.to
}

func (g *grafter) moved(at uint32) uint32 { return uint32(int64(at) + int64(g.shift)) }

func (g *grafter) data(r record) uint32 {
	lay := kindLayouts[r.kind]
	switch {
	case len(lay.slots) == 0:
		return r.data
	case lay.inline && lay.slots[0] == slotChild:
		return g.ids.apply(r.data)
	case lay.inline:
		list := g.offsets.apply(r.data)
		g.list(list)
		return list
	}
	data := g.offsets.apply(r.data)
	words := g.words[data-g.offsets.to:]
	at := 0
	for _, s := range lay.slots {
		switch s {
		case slotChild:
			words[at] = g.ids.apply(words[at])
		case slotNodes:
			words[at] = g.offsets.apply(words[at])
			g.list(words[at])
		case slotSpan:
			if words[at] != 0 || words[at+1] != 0 {
				words[at], words[at+1] = g.moved(words[at]), g.moved(words[at+1])
			}
			at++
		}
		at++
	}
	return data
}

func (g *grafter) list(at uint32) {
	if at == 0 || g.seen[at-g.offsets.to] {
		return
	}
	g.seen[at-g.offsets.to] = true
	block := g.words[at-g.offsets.to:]
	for i := range block[0] {
		block[1+i] = g.ids.apply(block[1+i])
	}
}
