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

type header struct {
	cache.Header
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
	body      uint32
	sum       uint32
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

func (h *header) bodySize() int {
	return sizeOf[classRecord](h.classes) + sizeOf[memberRecord](h.members) + sizeOf[paramRecord](h.params) +
		sizeOf[functionRecord](h.functions) + sizeOf[constantRecord](h.constants) + sizeOf[includeRecord](h.includes) + sizeOf[aliasRecord](h.aliases) + sizeOf[partRecord](h.parts) +
		sizeOf[text](h.names) + int(h.text)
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

func (t *Table) sections() [][]byte {
	return [][]byte{
		bytesOf(t.classes), bytesOf(t.members), bytesOf(t.params), bytesOf(t.functions),
		bytesOf(t.constants), bytesOf(t.includes), bytesOf(t.aliases), bytesOf(t.parts), bytesOf(t.names), []byte(t.text),
	}
}

func (t *Table) Encode(w io.Writer, src string) error {
	h := header{
		Header:    tableFormat.Header(cache.Source{Text: src, Version: t.version, Mode: t.mode}),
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
	sections := t.sections()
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

//nolint:gosec // The text section is the tail of the block read for this table.
func Decode(r io.Reader, src string, version token.Version, mode lexer.Mode) (*Table, error) {
	var h header
	if err := cache.ReadFull(r, h.bytes()); err != nil {
		return nil, fmt.Errorf(errDecodingHeader, err)
	}
	if err := h.Check(tableFormat, cache.Source{Text: src, Version: version, Mode: mode}, h.intact); err != nil {
		return nil, err
	}
	size := h.bodySize()
	words := make([]uint32, (size+wordSize-1)/wordSize)
	body := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(words))), size)
	if err := cache.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf(errDecodingBody, size, err)
	}
	if crc32.Checksum(body, cache.Castagnoli) != h.body {
		return nil, fmt.Errorf(errBodyChecksum, ErrCorrupt)
	}
	t := &Table{version: version, mode: mode}
	body = cut(&t.classes, body, h.classes)
	body = cut(&t.members, body, h.members)
	body = cut(&t.params, body, h.params)
	body = cut(&t.functions, body, h.functions)
	body = cut(&t.constants, body, h.constants)
	body = cut(&t.includes, body, h.includes)
	body = cut(&t.aliases, body, h.aliases)
	body = cut(&t.parts, body, h.parts)
	body = cut(&t.names, body, h.names)
	if len(body) > 0 {
		t.text = unsafe.String(unsafe.SliceData(body), len(body))
	}
	return t, nil
}
