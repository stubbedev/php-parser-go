package symbols

import (
	"fmt"
	"hash/crc32"
	"io"
	"reflect"
	"sync"
	"unsafe"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/cache"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	encodingMagic  = "phpsym\x00\x01"
	encodingFormat = 4
	encodingName   = "symbol table"
	headerSize     = int(unsafe.Sizeof(header{}))
	headerSummed   = int(unsafe.Offsetof(header{}.sum))
	wordSize       = int(unsafe.Sizeof(uint32(0)))
)

var (
	ErrStale   = cache.ErrStale
	ErrCorrupt = cache.ErrCorrupt
)

var tableFormat = cache.Format{Name: encodingName, Magic: encodingMagic, Number: encodingFormat, Schema: sync.OnceValue(func() uint64 {
	return cache.Schema(func(w io.Writer) {
		sep := cache.FieldSep
		fmt.Fprint(w, encodingFormat, sep, headerSize)
		cache.Layout(w, reflect.TypeFor[classRecord](), reflect.TypeFor[memberRecord](), reflect.TypeFor[paramRecord](),
			reflect.TypeFor[functionRecord](), reflect.TypeFor[constantRecord](), reflect.TypeFor[includeRecord](),
			reflect.TypeFor[aliasRecord](), reflect.TypeFor[partRecord](), reflect.TypeFor[text](), reflect.TypeFor[ast.Span]())
		fmt.Fprint(w, sep, consteval.PartConstantOrGlobal,
			sep, classKindNames, sep, memberKindNames, sep, visibilityNames, sep, pathBaseNames, sep, Optional)
	})
})}

type layout struct {
	classes   uint32
	members   uint32
	params    uint32
	functions uint32
	constants uint32
	includes  uint32
	aliases   uint32
	parts     uint32
	names     uint32
	text      uint32
}

type header struct {
	cache.Header
	layout
	body uint32
	sum  uint32
}

//nolint:gosec // The header is written and read as its own bytes.
func (h *header) bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(h)), headerSize)
}

func (h *header) checksum() uint32 {
	return crc32.Checksum(h.bytes()[:headerSummed], cache.Castagnoli)
}

func (h *header) intact() bool { return h.sum == h.checksum() }

func sizeOf[T any](n uint32) int {
	var zero T
	return int(unsafe.Sizeof(zero)) * int(n)
}

func (l layout) size() int {
	return sizeOf[classRecord](l.classes) + sizeOf[memberRecord](l.members) + sizeOf[paramRecord](l.params) +
		sizeOf[functionRecord](l.functions) + sizeOf[constantRecord](l.constants) + sizeOf[includeRecord](l.includes) + sizeOf[aliasRecord](l.aliases) + sizeOf[partRecord](l.parts) +
		sizeOf[text](l.names) + int(l.text)
}

func (t *Table) layout() layout {
	return layout{
		classes:   uint32(len(t.classes)),
		members:   uint32(len(t.members)),
		params:    uint32(len(t.params)),
		functions: uint32(len(t.functions)),
		constants: uint32(len(t.constants)),
		includes:  uint32(len(t.includes)),
		aliases:   uint32(len(t.aliases)),
		parts:     uint32(len(t.parts)),
		names:     uint32(len(t.names)),
		text:      uint32(len(t.text)),
	}
}

//nolint:gosec // The body is a block of 4-byte words, the alignment of every record.
func (l layout) block() []byte {
	size := l.size()
	words := make([]uint32, (size+wordSize-1)/wordSize)
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(words))), size)
}

func (l layout) pack(records [numRecords][]byte, text []byte) []byte {
	body := l.block()
	at := 0
	for _, s := range records {
		at += copy(body[at:], s)
	}
	copy(body[at:], text)
	return body
}

//nolint:gosec // The text section is the tail of the body.
func (l layout) cut(t *Table, body []byte) {
	body = cut(&t.classes, body, l.classes)
	body = cut(&t.members, body, l.members)
	body = cut(&t.params, body, l.params)
	body = cut(&t.functions, body, l.functions)
	body = cut(&t.constants, body, l.constants)
	body = cut(&t.includes, body, l.includes)
	body = cut(&t.aliases, body, l.aliases)
	body = cut(&t.parts, body, l.parts)
	body = cut(&t.names, body, l.names)
	if len(body) > 0 {
		t.text = unsafe.String(unsafe.SliceData(body), len(body))
	}
}

//nolint:gosec // Records hold only fixed-size integers and are stored as their bytes.
func bytesOf[T any](s []T) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), sizeOf[T](uint32(len(s))))
}

//nolint:gosec // The body is one 4-byte aligned block holding the records as written.
func cut[T any](dst *[]T, body []byte, n uint32) []byte {
	size := sizeOf[T](n)
	if n > 0 {
		*dst = unsafe.Slice((*T)(unsafe.Pointer(unsafe.SliceData(body))), n)
	}
	return body[size:]
}

const numRecords = 9

func (t *Table) records() [numRecords][]byte {
	return [numRecords][]byte{
		bytesOf(t.classes), bytesOf(t.members), bytesOf(t.params), bytesOf(t.functions),
		bytesOf(t.constants), bytesOf(t.includes), bytesOf(t.aliases), bytesOf(t.parts), bytesOf(t.names),
	}
}

//nolint:gosec // The text is only written out, never changed.
func (t *Table) textBytes() []byte { return unsafe.Slice(unsafe.StringData(t.text), len(t.text)) }

func (t *Table) Encode(w io.Writer, src string) error {
	h := header{Header: tableFormat.Header(cache.Source{Text: src, Version: t.version, Mode: t.mode}), layout: t.layout()}
	records := t.records()
	sections := append(records[:], t.textBytes())
	for _, s := range sections {
		h.body = crc32.Update(h.body, cache.Castagnoli, s)
	}
	h.sum = h.checksum()
	if _, err := w.Write(h.bytes()); err != nil {
		return fmt.Errorf(errEncoding, len(t.classes), err)
	}
	for _, s := range sections {
		if _, err := w.Write(s); err != nil {
			return fmt.Errorf(errEncoding, len(t.classes), err)
		}
	}
	return nil
}

func Decode(r io.Reader, src string, version token.Version, mode lexer.Mode) (*Table, error) {
	var h header
	if err := cache.ReadFull(r, h.bytes()); err != nil {
		return nil, fmt.Errorf(errDecodingHeader, err)
	}
	if err := h.Check(tableFormat, cache.Source{Text: src, Version: version, Mode: mode}, h.intact); err != nil {
		return nil, err
	}
	body := h.block()
	if err := cache.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf(errDecodingBody, len(body), err)
	}
	if crc32.Checksum(body, cache.Castagnoli) != h.body {
		return nil, fmt.Errorf(errBodyChecksum, ErrCorrupt)
	}
	t := &Table{version: version, mode: mode}
	h.cut(t, body)
	return t, nil
}
