package codex

import (
	"fmt"
	"hash/crc32"
	"io"
	"reflect"
	"sync"
	"unsafe"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/cache"
	"github.com/stubbedev/php-parser-go/internal/packed"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	encodingMagic     = "phpcdx\x00\x01"
	encodingFormat    = 1
	encodingName      = "codex file"
	headerSummed      = int(unsafe.Offsetof(header{}.sum))
	errEncoding       = "writing a codex file of %d classes: %w"
	errDecodingHeader = "reading a codex file header: %w"
	errDecodingBody   = "reading %d bytes of a codex file: %w"
	errBodyChecksum   = "checksum mismatch: %w"
)

var (
	ErrStale   = cache.ErrStale
	ErrCorrupt = cache.ErrCorrupt
)

var fileFormat = cache.Format{Name: encodingName, Magic: encodingMagic, Number: encodingFormat, Schema: sync.OnceValue(func() uint64 {
	return cache.Schema(func(w io.Writer) {
		sep := cache.FieldSep
		fmt.Fprint(w, encodingFormat, sep, unsafe.Sizeof(header{}))
		cache.Layout(w, reflect.TypeFor[classRecord](), reflect.TypeFor[memberRecord](), reflect.TypeFor[paramRecord](),
			reflect.TypeFor[templateRecord](), reflect.TypeFor[inheritRecord](), reflect.TypeFor[aliasRecord](),
			reflect.TypeFor[adaptationRecord](), reflect.TypeFor[assertRecord](), reflect.TypeFor[constantRecord](), reflect.TypeFor[signatureRecord](),
			reflect.TypeFor[issueRecord](), reflect.TypeFor[text](), reflect.TypeFor[list](), reflect.TypeFor[ast.Span]())
		types.PackedSchema(w)
		fmt.Fprint(w, sep, Pure, sep, ReadsArguments, sep, PseudoMethod, sep, AssertsIfFalse, sep, InheritUse,
			sep, symbols.Enum, sep, symbols.Case, sep, symbols.Private, sep, symbols.Optional)
	})
})}

type layout struct {
	classes     uint32
	members     uint32
	params      uint32
	templates   uint32
	inherits    uint32
	aliases     uint32
	adaptations uint32
	asserts     uint32
	functions   uint32
	constants   uint32
	issues      uint32
	names       uint32
	ids         uint32
	signatures  uint32
	text        uint32
	arena       types.Packed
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

func layoutOf(r *records, text int, arena *types.Arena) layout {
	return layout{
		classes:     uint32(len(r.classes)),
		members:     uint32(len(r.members)),
		params:      uint32(len(r.params)),
		templates:   uint32(len(r.templates)),
		inherits:    uint32(len(r.inherits)),
		aliases:     uint32(len(r.aliases)),
		adaptations: uint32(len(r.adaptations)),
		asserts:     uint32(len(r.asserts)),
		functions:   uint32(len(r.functions)),
		constants:   uint32(len(r.constants)),
		issues:      uint32(len(r.issues)),
		names:       uint32(len(r.names)),
		ids:         uint32(len(r.ids)),
		signatures:  uint32(len(r.signatures)),
		text:        uint32(text),
		arena:       arena.Packed(),
	}
}

func (l layout) size() int {
	return packed.Size[classRecord](l.classes) + packed.Size[memberRecord](l.members) + packed.Size[paramRecord](l.params) +
		packed.Size[templateRecord](l.templates) + packed.Size[inheritRecord](l.inherits) + packed.Size[aliasRecord](l.aliases) +
		packed.Size[adaptationRecord](l.adaptations) + packed.Size[assertRecord](l.asserts) + packed.Size[memberRecord](l.functions) +
		packed.Size[constantRecord](l.constants) + packed.Size[issueRecord](l.issues) + packed.Size[text](l.names) +
		packed.Size[types.ID](l.ids) + packed.Size[signatureRecord](l.signatures) + l.arena.WordSize() + int(l.text) + int(l.arena.Text)
}

func pack(r *records, text []byte, arena *types.Arena, body []byte) {
	nodes, lists, arenaText := arena.Sections()
	at := 0
	for _, s := range [...][]byte{
		packed.Bytes(r.classes), packed.Bytes(r.members), packed.Bytes(r.params), packed.Bytes(r.templates),
		packed.Bytes(r.inherits), packed.Bytes(r.aliases), packed.Bytes(r.adaptations), packed.Bytes(r.asserts),
		packed.Bytes(r.functions), packed.Bytes(r.constants), packed.Bytes(r.issues), packed.Bytes(r.names),
		packed.Bytes(r.ids), packed.Bytes(r.signatures), nodes, lists, text, arenaText,
	} {
		at += copy(body[at:], s)
	}
}

func unpack(l layout, body []byte, version token.Version, mode lexer.Mode) *File {
	f := &File{body: body, version: version, mode: mode}
	rest := body
	rest = packed.Cut(&f.classes, rest, l.classes)
	rest = packed.Cut(&f.members, rest, l.members)
	rest = packed.Cut(&f.params, rest, l.params)
	rest = packed.Cut(&f.templates, rest, l.templates)
	rest = packed.Cut(&f.inherits, rest, l.inherits)
	rest = packed.Cut(&f.aliases, rest, l.aliases)
	rest = packed.Cut(&f.adaptations, rest, l.adaptations)
	rest = packed.Cut(&f.asserts, rest, l.asserts)
	rest = packed.Cut(&f.functions, rest, l.functions)
	rest = packed.Cut(&f.constants, rest, l.constants)
	rest = packed.Cut(&f.issues, rest, l.issues)
	rest = packed.Cut(&f.names, rest, l.names)
	rest = packed.Cut(&f.ids, rest, l.ids)
	rest = packed.Cut(&f.signatures, rest, l.signatures)
	text := rest[l.arena.WordSize():]
	f.arena.Unpack(l.arena, rest, text[l.text:])
	f.text = packed.Text(text[:l.text])
	return f
}

func (f *File) Encode(w io.Writer, src string) error {
	h := header{
		Header: fileFormat.Header(cache.Source{Text: src, Version: f.version, Mode: f.mode}),
		layout: layoutOf(&f.records, len(f.text), &f.arena),
		body:   crc32.Checksum(f.body, cache.Castagnoli),
	}
	h.sum = h.checksum()
	if _, err := w.Write(h.bytes()); err != nil {
		return fmt.Errorf(errEncoding, len(f.classes), err)
	}
	if _, err := w.Write(f.body); err != nil {
		return fmt.Errorf(errEncoding, len(f.classes), err)
	}
	return nil
}

func Decode(r io.Reader, src string, version token.Version, mode lexer.Mode) (*File, error) {
	var h header
	if err := cache.ReadFull(r, h.bytes()); err != nil {
		return nil, fmt.Errorf(errDecodingHeader, err)
	}
	if err := h.Check(fileFormat, cache.Source{Text: src, Version: version, Mode: mode}, h.intact); err != nil {
		return nil, err
	}
	body := packed.Block(h.size())
	if err := cache.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf(errDecodingBody, len(body), err)
	}
	if crc32.Checksum(body, cache.Castagnoli) != h.body {
		return nil, fmt.Errorf(errBodyChecksum, ErrCorrupt)
	}
	return unpack(h.layout, body, version, mode), nil
}
