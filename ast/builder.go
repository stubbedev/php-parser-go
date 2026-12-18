package ast

import (
	"errors"
	"fmt"

	"github.com/stubbedev/php-parser-go/token"
)

type Builder struct {
	file    *File
	store   *storage
	stack   []NodeID
	scratch []uint32
	open    int
	err     error
}

func NewBuilder(nodeHint int) (*Builder, error) {
	store, err := newStorage(nodeHint)
	if err != nil {
		return nil, err
	}
	b := &Builder{file: &File{storage: store}, store: store}
	b.add(KindInvalid, Span{}, token.Invalid, 0, 0)
	b.words(0)
	if b.err != nil {
		return nil, errors.Join(b.err, store.free())
	}
	return b, nil
}

func (b *Builder) fail(err error) {
	if b.err == nil {
		b.err = err
	}
}

func (b *Builder) add(kind Kind, span Span, tok token.Kind, flags uint8, data uint32) node {
	if err := b.store.nodes.Push(record{span: span, data: data, token: tok, kind: kind, flags: flags}); err != nil {
		b.fail(fmt.Errorf("adding a %s node: %w", kind, err))
		return node{f: b.file}
	}
	b.file.nodes = b.store.nodes.Slice()
	return node{b.file, NodeID(b.store.nodes.Len() - 1)}
}

func (b *Builder) words(ws ...uint32) uint32 {
	at := uint32(b.store.extra.Len())
	if err := b.store.extra.Append(ws...); err != nil {
		b.fail(fmt.Errorf("adding %d words of node data: %w", len(ws), err))
		return 0
	}
	b.file.extra = b.store.extra.Slice()
	return at
}

func (b *Builder) AddDoc(d DocComment) {
	if err := b.store.docs.Push(d); err != nil {
		b.fail(fmt.Errorf("adding a doc comment: %w", err))
		return
	}
	b.file.docs = b.store.docs.Slice()
}

func (b *Builder) Docs() []DocComment { return b.file.docs }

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
	b.scratch = append(b.scratch[:0], uint32(n))
	for i := range n {
		b.scratch = append(b.scratch, uint32(id(i)))
	}
	return Nodes[T]{b.file, b.words(b.scratch...)}
}

func (b *Builder) Finish(root Program) (*File, error) {
	b.file.root = root.id
	b.stack, b.scratch, b.open = nil, nil, 0
	if b.err == nil {
		b.fail(errors.Join(b.store.nodes.Clip(), b.store.extra.Clip(), b.store.docs.Clip()))
	}
	if b.err != nil {
		return nil, errors.Join(b.err, b.store.free())
	}
	b.file.nodes, b.file.extra, b.file.docs = b.store.nodes.Slice(), b.store.extra.Slice(), b.store.docs.Slice()
	return b.file, nil
}
