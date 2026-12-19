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
	"github.com/stubbedev/php-parser-go/internal/packed"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	encodingMagic  = "phpsym\x00\x01"
	encodingFormat = 4
	encodingName   = "symbol table"
	headerSize     = int(unsafe.Sizeof(header{}))
	headerSummed   = int(unsafe.Offsetof(header{}.sum))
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

func (h *header) bytes() []byte { return packed.Of(h) }

func (h *header) checksum() uint32 {
	return crc32.Checksum(h.bytes()[:headerSummed], cache.Castagnoli)
}

func (h *header) intact() bool { return h.sum == h.checksum() }

func (l layout) size() int {
	return packed.Size[classRecord](l.classes) + packed.Size[memberRecord](l.members) + packed.Size[paramRecord](l.params) +
		packed.Size[functionRecord](l.functions) + packed.Size[constantRecord](l.constants) + packed.Size[includeRecord](l.includes) + packed.Size[aliasRecord](l.aliases) + packed.Size[partRecord](l.parts) +
		packed.Size[text](l.names) + int(l.text)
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

func (l layout) pack(records [numRecords][]byte, text []byte) []byte {
	body := packed.Block(l.size())
	at := 0
	for _, s := range records {
		at += copy(body[at:], s)
	}
	copy(body[at:], text)
	return body
}

func (l layout) cut(t *Table, body []byte) {
	body = packed.Cut(&t.classes, body, l.classes)
	body = packed.Cut(&t.members, body, l.members)
	body = packed.Cut(&t.params, body, l.params)
	body = packed.Cut(&t.functions, body, l.functions)
	body = packed.Cut(&t.constants, body, l.constants)
	body = packed.Cut(&t.includes, body, l.includes)
	body = packed.Cut(&t.aliases, body, l.aliases)
	body = packed.Cut(&t.parts, body, l.parts)
	body = packed.Cut(&t.names, body, l.names)
	t.text = packed.Text(body)
}

const numRecords = 9

func (t *Table) records() [numRecords][]byte {
	return [numRecords][]byte{
		packed.Bytes(t.classes), packed.Bytes(t.members), packed.Bytes(t.params), packed.Bytes(t.functions),
		packed.Bytes(t.constants), packed.Bytes(t.includes), packed.Bytes(t.aliases), packed.Bytes(t.parts), packed.Bytes(t.names),
	}
}

func (t *Table) Encode(w io.Writer, src string) error {
	h := header{Header: tableFormat.Header(cache.Source{Text: src, Version: t.version, Mode: t.mode}), layout: t.layout()}
	records := t.records()
	sections := append(records[:], packed.TextBytes(t.text))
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
	body := packed.Block(h.size())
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
