package ast

import (
	"errors"
	"fmt"
	"runtime"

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
		panic(fmt.Errorf("freeing a syntax tree builder: %w", err))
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
	b.words(0)
}

func (b *Builder) fail(err error) {
	if b.err == nil {
		b.err = err
	}
}

func (b *Builder) add(kind Kind, span Span, tok token.Kind, flags uint8, data uint32) node {
	if len(b.nodes) == cap(b.nodes) {
		nodes, err := grow(&b.work.nodes, b.nodes, 1)
		b.nodes, b.file.nodes = nodes, nodes[:cap(nodes)]
		if err != nil {
			b.fail(fmt.Errorf("adding a %s node: %w", kind, err))
			return node{f: b.file}
		}
	}
	id := NodeID(len(b.nodes))
	b.nodes = b.nodes[:id+1]
	r := &b.nodes[id]
	r.span, r.data, r.token, r.kind, r.flags = span, data, tok, kind, flags
	return node{b.file, id}
}

func (b *Builder) reserve(n int) ([]uint32, uint32, bool) {
	at := len(b.extra)
	if at+n > cap(b.extra) {
		extra, err := grow(&b.work.extra, b.extra, n)
		b.extra, b.file.extra = extra, extra[:cap(extra)]
		if err != nil {
			b.fail(fmt.Errorf("adding %d words of node data: %w", n, err))
			return nil, 0, false
		}
	}
	b.extra = b.extra[:at+n]
	return b.extra[at:], uint32(at), true
}

func (b *Builder) words(ws ...uint32) uint32 {
	dst, at, ok := b.reserve(len(ws))
	if !ok {
		return 0
	}
	copy(dst, ws)
	return at
}

func (b *Builder) AddDoc(d DocComment) {
	if len(b.docs) == cap(b.docs) {
		docs, err := grow(&b.work.docs, b.docs, 1)
		b.docs = docs
		if err != nil {
			b.fail(fmt.Errorf("adding a doc comment: %w", err))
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
		panic(fmt.Sprintf("ast: list %d used while list %d is open", l.level, l.b.open))
	}
}

func NodesOf[T View[T]](b *Builder, items []T) Nodes[T] {
	return writeNodes[T](b, len(items), func(i int) NodeID { return items[i].base().id })
}

func writeNodes[T View[T]](b *Builder, n int, id func(int) NodeID) Nodes[T] {
	if n == 0 {
		return Nodes[T]{f: b.file}
	}
	dst, at, ok := b.reserve(n + 1)
	if !ok {
		return Nodes[T]{f: b.file}
	}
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
