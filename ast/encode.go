package ast

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"reflect"
	"runtime"
	"sync"
	"unsafe"

	"github.com/stubbedev/php-parser-go/internal/cache"
	"github.com/stubbedev/php-parser-go/internal/packed"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	encodingMagic   = "phpast\x00\x01"
	encodingFormat  = 1
	encodingName    = "syntax tree"
	headerSize      = int(unsafe.Sizeof(header{}))
	headerSummed    = int(unsafe.Offsetof(header{}.sum))
	diagnosticWords = 3
	wordSize        = int(unsafe.Sizeof(uint32(0)))
	diagnosticSize  = diagnosticWords * wordSize
)

var (
	ErrStale   = cache.ErrStale
	ErrCorrupt = cache.ErrCorrupt
)

var treeFormat = cache.Format{Name: encodingName, Magic: encodingMagic, Number: encodingFormat, Schema: sync.OnceValue(func() uint64 {
	return cache.Schema(func(w io.Writer) {
		sep := cache.FieldSep
		fmt.Fprint(w, encodingFormat, sep, headerSize, sep, recordWords, sep, docWords, sep, diagnosticSize, sep, parenthesizedBit)
		cache.Layout(w, reflect.TypeFor[record](), reflect.TypeFor[Span]())
		for k := range NumKinds {
			lay := kindLayouts[k]
			fmt.Fprint(w, sep, kindNames[k], sep, kindCategories[k], sep, lay.inline)
			for _, s := range lay.slots {
				fmt.Fprint(w, sep, s)
			}
		}
		for k := range token.NumKinds {
			fmt.Fprint(w, sep, k.String(), sep, k.Text())
		}
	})
})}

type header struct {
	cache.Header
	root     NodeID
	shebang  Span
	nodes    uint32
	extra    uint32
	docs     uint32
	errors   uint32
	warnings uint32
	messages uint32
	body     uint32
	sum      uint32
	_        uint32
}

func (h *header) bytes() []byte { return packed.Of(h) }

func (h *header) checksum() uint32 {
	return crc32.Checksum(h.bytes()[:headerSummed], cache.Castagnoli)
}

func (h *header) intact() bool { return h.sum == h.checksum() }

func (h *header) diagnosticsSize() int {
	return int(h.errors+h.warnings)*diagnosticSize + int(h.messages)
}

func (f *File) Encode(w io.Writer, src string) error {
	f.checkOpen()
	h := header{
		Header:   treeFormat.Header(cache.Source{Text: src, Version: f.Version, Mode: f.Mode}),
		root:     f.root,
		shebang:  f.Shebang,
		nodes:    uint32(len(f.nodes)),
		extra:    uint32(len(f.extra)),
		docs:     uint32(len(f.docs)),
		errors:   uint32(len(f.Errors)),
		warnings: uint32(len(f.Warnings)),
	}
	for _, e := range f.Errors {
		h.messages += uint32(len(e.Message))
	}
	for _, e := range f.Warnings {
		h.messages += uint32(len(e.Message))
	}
	buf := make([]byte, headerSize, headerSize+h.diagnosticsSize())
	buf = appendDiagnostics(buf, f.Errors, f.Warnings)
	sections := [...][]byte{packed.Bytes(f.nodes), packed.Bytes(f.extra), packed.Bytes(f.docs)}
	h.body = crc32.Checksum(buf[headerSize:], cache.Castagnoli)
	for _, section := range sections {
		h.body = crc32.Update(h.body, cache.Castagnoli, section)
	}
	h.sum = h.checksum()
	copy(buf, h.bytes())
	if _, err := w.Write(buf); err != nil {
		return fmt.Errorf(errEncoding, len(f.nodes), err)
	}
	for _, section := range sections {
		if _, err := w.Write(section); err != nil {
			return fmt.Errorf(errEncoding, len(f.nodes), err)
		}
	}
	runtime.KeepAlive(f)
	return nil
}

func appendDiagnostics(buf []byte, lists ...[]Error) []byte {
	for _, list := range lists {
		for _, e := range list {
			buf = binary.NativeEndian.AppendUint32(buf, e.Start)
			buf = binary.NativeEndian.AppendUint32(buf, e.End)
			buf = binary.NativeEndian.AppendUint32(buf, uint32(len(e.Message)))
		}
	}
	for _, list := range lists {
		for _, e := range list {
			buf = append(buf, e.Message...)
		}
	}
	return buf
}

func Decode(r io.Reader, src string, version token.Version, mode lexer.Mode) (*File, error) {
	var h header
	if err := cache.ReadFull(r, h.bytes()); err != nil {
		return nil, fmt.Errorf(errDecodingHeader, err)
	}
	if err := h.Check(treeFormat, cache.Source{Text: src, Version: version, Mode: mode}, h.intact); err != nil {
		return nil, err
	}
	diags := make([]byte, h.diagnosticsSize())
	if err := cache.ReadFull(r, diags); err != nil {
		return nil, fmt.Errorf(errDecodingDiagnostics, len(diags), err)
	}
	f := &File{Version: version, Mode: mode, Shebang: h.shebang, root: h.root}
	if err := f.allocate(int(h.nodes), int(h.extra), int(h.docs)); err != nil {
		return nil, err
	}
	block := f.block()
	if err := cache.ReadFull(r, block); err != nil {
		return nil, errors.Join(fmt.Errorf(errDecodingTree, h.nodes, err), f.Close())
	}
	if crc32.Update(crc32.Checksum(diags, cache.Castagnoli), cache.Castagnoli, block) != h.body {
		return nil, errors.Join(fmt.Errorf(errBodyChecksum, ErrCorrupt), f.Close())
	}
	f.Errors, f.Warnings = decodeDiagnostics(diags, int(h.errors), int(h.warnings))
	return f, nil
}

func decodeDiagnostics(buf []byte, errs, warnings int) ([]Error, []Error) {
	n := errs + warnings
	if n == 0 {
		return nil, nil
	}
	messages := string(buf[n*diagnosticSize:])
	all := make([]Error, n)
	at := uint32(0)
	for i := range all {
		entry := buf[i*diagnosticSize:]
		length := binary.NativeEndian.Uint32(entry[2*wordSize:])
		all[i] = Error{Span: Span{binary.NativeEndian.Uint32(entry), binary.NativeEndian.Uint32(entry[wordSize:])}, Message: messages[at : at+length]}
		at += length
	}
	return nilIfEmpty(all[:errs:errs]), nilIfEmpty(all[errs:])
}

func nilIfEmpty(errs []Error) []Error {
	if len(errs) == 0 {
		return nil
	}
	return errs
}
