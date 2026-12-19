package project

import (
	"slices"
	"sort"
	"unsafe"

	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type Decl[S any] struct {
	Path   string
	Symbol S
}

type named interface{ Name() string }

type keyFold uint8

const (
	foldName keyFold = iota
	foldNamespace
)

const keyBuffer = 256

func (k keyFold) foldedLength(name string) int {
	if k == foldNamespace {
		return len(name) - len(lexer.LastSegment(name))
	}
	return len(name)
}

func (k keyFold) appendKey(dst []byte, name string) []byte {
	upTo := k.foldedLength(name)
	for i := range upTo {
		dst = append(dst, token.LowerASCII(name[i]))
	}
	return append(dst, name[upTo:]...)
}

func (k keyFold) key(name string) string {
	var keys keyBlock
	return keys.add(k, name)
}

type keyBlock []byte

func (b *keyBlock) add(k keyFold, name string) string {
	start := len(*b)
	*b = k.appendKey(*b, name)
	key := (*b)[start:]
	return unsafe.String(unsafe.SliceData(key), len(key)) //nolint:gosec // a key block is only appended to, so the bytes of a key never change
}

type declared[S named] struct {
	fold  keyFold
	decls map[string][]Decl[S]
}

func newDeclared[S named](fold keyFold) declared[S] {
	return declared[S]{fold: fold, decls: map[string][]Decl[S]{}}
}

func (d declared[S]) add(keys *keyBlock, decl Decl[S]) {
	key := keys.add(d.fold, decl.Symbol.Name())
	list := d.decls[key]
	at := sort.Search(len(list), func(i int) bool { return list[i].Path > decl.Path })
	d.decls[key] = slices.Insert(list, at, decl)
}

func (d declared[S]) remove(s S, path string) {
	var buf [keyBuffer]byte
	key := d.fold.appendKey(buf[:0], s.Name())
	list := slices.DeleteFunc(d.decls[string(key)], func(x Decl[S]) bool { return hostfs.Same(x.Path, path) })
	if len(list) == 0 {
		delete(d.decls, string(key))
		return
	}
	d.decls[string(key)] = list
}

func (d declared[S]) sorted(name string) []Decl[S] {
	var buf [keyBuffer]byte
	return d.decls[string(d.fold.appendKey(buf[:0], name))]
}

func (d declared[S]) all(name string) []Decl[S] { return slices.Clone(d.sorted(name)) }
