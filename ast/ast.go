package ast

import (
	"cmp"
	"fmt"
	"iter"
	"runtime"
	"slices"
	"unsafe"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/php-parser-go/internal/offheap"
	"github.com/stubbedev/php-parser-go/token"
)

//go:generate go run ./gen

type Span struct {
	Start uint32
	End   uint32
}

func (s Span) Text(src string) string { return src[s.Start:s.End] }

type Kind uint8

func (k Kind) String() string { return kindNames[k] }

type NodeID uint32

type category uint8

const (
	categoryNone category = iota
	categoryExpr
	categoryStmt
	categoryMember
	categoryType
)

type slot uint8

const (
	slotChild slot = iota
	slotNodes
	slotSpan
)

type layout struct {
	inline bool
	slots  []slot
}

const parenthesizedBit = 7

type record struct {
	span  Span
	data  uint32
	token token.Kind
	kind  Kind
	flags uint8
}

type node struct {
	f  *File
	id NodeID
}

var nilRecord record

func (n node) rec() *record {
	if n.id == 0 {
		return &nilRecord
	}
	return n.f.record(n.id)
}

func (n node) ID() NodeID { return n.id }

func (n node) IsNil() bool { return n.id == 0 }

func (n node) Kind() Kind {
	k := n.rec().kind
	runtime.KeepAlive(n.f)
	return k
}

func (n node) Span() Span {
	s := n.rec().span
	runtime.KeepAlive(n.f)
	return s
}

func (n node) Node() Node { return Node{node: n} }

func (n node) base() node { return n }

func (n node) inline() uint32 {
	d := n.rec().data
	runtime.KeepAlive(n.f)
	return d
}

func (n node) token() token.Kind {
	t := n.rec().token
	runtime.KeepAlive(n.f)
	return t
}

func (n node) word(i uint32) uint32 {
	if n.id == 0 {
		return 0
	}
	return n.f.word(n.inline() + i)
}

func (n node) setWord(i, w uint32) { n.f.extra[n.rec().data+i] = w }

func (n node) at(w uint32) node { return node{n.f, NodeID(w)} }

func (n node) flag(bit uint8) bool {
	set := n.rec().flags&(1<<bit) != 0
	runtime.KeepAlive(n.f)
	return set
}

func bit(set bool, i uint8) uint8 {
	if set {
		return 1 << i
	}
	return 0
}

type Node struct {
	_ [0]*Node
	node
}

func (Node) is(Kind) bool { return true }

func (Node) wrap(n node) Node { return Node{node: n} }

func (e Expr) Parenthesized() bool { return e.flag(parenthesizedBit) }

type View[T any] interface {
	IsNil() bool
	Kind() Kind
	Span() Span
	is(Kind) bool
	base() node
	wrap(node) T
}

func As[T View[T], V View[V]](n V) (T, bool) {
	var t T
	if n.IsNil() || !t.is(n.Kind()) {
		return t, false
	}
	return t.wrap(n.base()), true
}

type Nodes[T View[T]] struct {
	f   *File
	off uint32
}

func (l Nodes[T]) Len() int {
	if l.f == nil {
		return 0
	}
	return int(l.f.word(l.off))
}

func (l Nodes[T]) At(i int) T {
	if i < 0 || i >= l.Len() {
		panic(fmt.Sprintf(msgListIndexOutOfRange, i, l.Len()))
	}
	var t T
	return t.wrap(node{l.f, NodeID(l.f.word(l.off + 1 + uint32(i)))})
}

func (l Nodes[T]) All() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := range l.Len() {
			if !yield(i, l.At(i)) {
				return
			}
		}
	}
}

// Mode says where the source of a tree starts: as a .php file, in inline
// HTML before the first open tag (parser.Parse), or inside <?php
// (parser.ParseCode).
type Mode uint8

const (
	ModeFile Mode = iota
	ModeCode
)

type File struct {
	Version  token.Version
	Mode     Mode
	Shebang  Span
	Errors   []Error
	Warnings []Error
	nodes    []record
	extra    []uint32
	docs     []DocComment
	root     NodeID
	mem      memory.Slice[uint32]
	cleanup  runtime.Cleanup
}

const (
	recordWords = int(unsafe.Sizeof(record{})) / wordSize
	docWords    = int(unsafe.Sizeof(DocComment{})) / wordSize
)

//nolint:gosec // The records, node data and doc comments share one 4-byte aligned block, so a tree is a single allocation.
func (f *File) allocate(nodes, extra, docs int) error {
	mem, err := memory.MakeSliceUninit[uint32](&offheap.Allocator, nodes*recordWords+extra+docs*docWords)
	if err != nil {
		return fmt.Errorf(errAllocatingTree, nodes, err)
	}
	words := mem.Elems()
	f.nodes = unsafe.Slice((*record)(unsafe.Pointer(unsafe.SliceData(words))), nodes)
	words = words[nodes*recordWords:]
	f.extra = words[:extra:extra]
	words = words[extra:]
	f.docs = unsafe.Slice((*DocComment)(unsafe.Pointer(unsafe.SliceData(words))), docs)
	f.mem = mem
	f.cleanup = runtime.AddCleanup(f, freeUnreachable, mem)
	return nil
}

func (f *File) adopt(nodes []record, extra []uint32, docs []DocComment) error {
	if err := f.allocate(len(nodes), len(extra), len(docs)); err != nil {
		return err
	}
	copy(f.nodes, nodes)
	copy(f.extra, extra)
	copy(f.docs, docs)
	return nil
}

//nolint:gosec // The cache format is the tree's own block, written and read as bytes.
func (f *File) block() []byte {
	words := f.mem.Elems()
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(words))), len(words)*wordSize)
}

func freeTree(mem memory.Slice[uint32]) error {
	if err := memory.FreeSlice(&offheap.Allocator, mem); err != nil {
		return fmt.Errorf(errFreeingTree, err)
	}
	return nil
}

func freeUnreachable(mem memory.Slice[uint32]) {
	if err := freeTree(mem); err != nil {
		panic(err)
	}
}

func (f *File) checkOpen() {
	if f.nodes == nil {
		panic(ClosedMessage)
	}
}

func (f *File) record(id NodeID) *record {
	f.checkOpen()
	return &f.nodes[id]
}

func (f *File) word(i uint32) uint32 {
	f.checkOpen()
	w := f.extra[i]
	runtime.KeepAlive(f)
	return w
}

func (f *File) Program() Program { return Program{node: node{f, f.root}} }

func (f *File) Node(id NodeID) Node {
	f.checkOpen()
	if int(id) >= len(f.nodes) {
		panic(fmt.Sprintf(msgNodeOutOfRange, id, len(f.nodes)))
	}
	return Node{node: node{f, id}}
}

func (f *File) Docs() iter.Seq[DocComment] {
	return func(yield func(DocComment) bool) {
		f.checkOpen()
		for i := range len(f.docs) {
			f.checkOpen()
			d := f.docs[i]
			runtime.KeepAlive(f)
			if !yield(d) {
				return
			}
		}
	}
}

// Close frees the memory of the tree now rather than when the File becomes
// unreachable. Using any node or list of the tree afterwards panics. Closing
// twice does nothing.
func (f *File) Close() error {
	if f.nodes == nil {
		return nil
	}
	f.cleanup.Stop()
	mem := f.mem
	f.nodes, f.extra, f.docs, f.mem = nil, nil, nil, memory.Slice[uint32]{}
	return freeTree(mem)
}

type DocComment struct {
	Doc  Span
	Next uint32
}

func (f *File) DocBefore(off uint32) (Span, bool) {
	f.checkOpen()
	d, ok := LastDoc(f.docs, off)
	runtime.KeepAlive(f)
	if !ok || d.Next != off {
		return Span{}, false
	}
	return d.Doc, true
}

func LastDoc(docs []DocComment, at uint32) (DocComment, bool) {
	i, _ := slices.BinarySearchFunc(docs, at+1, func(d DocComment, at uint32) int { return cmp.Compare(d.Next, at) })
	if i == 0 {
		return DocComment{}, false
	}
	return docs[i-1], true
}

func (f *File) Clean() bool {
	return len(f.Errors) == 0 && len(f.Warnings) == 0
}

type Error struct {
	Span
	Message string
}

func Children(n Node, visit func(Node)) {
	lay := kindLayouts[n.Kind()]
	if lay.inline {
		visitSlot(n.node, lay.slots[0], n.inline(), visit)
		return
	}
	at := uint32(0)
	for _, s := range lay.slots {
		if s == slotSpan {
			at += 2
			continue
		}
		visitSlot(n.node, s, n.word(at), visit)
		at++
	}
}

func visitSlot(n node, s slot, w uint32, visit func(Node)) {
	switch s {
	case slotChild:
		if w != 0 {
			visit(Node{node: n.at(w)})
		}
	case slotNodes:
		for _, c := range (Nodes[Node]{n.f, w}).All() {
			if !c.IsNil() {
				visit(c)
			}
		}
	}
}

func Walk[V View[V]](n V, enter func(Node) bool) {
	walk(n.base().Node(), enter)
}

func walk(n Node, enter func(Node) bool) {
	if !enter(n) {
		return
	}
	Children(n, func(c Node) { walk(c, enter) })
}
