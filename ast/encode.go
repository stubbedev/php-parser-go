package ast

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"hash/fnv"
	"io"
	"path"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"unsafe"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	encodingMagic   = "phpast\x00\x01"
	encodingFormat  = 1
	byteOrderMark   = 0x01020304
	headerSize      = int(unsafe.Sizeof(header{}))
	headerSummed    = int(unsafe.Offsetof(header{}.sum))
	diagnosticWords = 3
	wordSize        = int(unsafe.Sizeof(uint32(0)))
	diagnosticSize  = diagnosticWords * wordSize
	fingerprintSep  = "/"
	develVersion    = "(devel)"
	vcsRevisionKey  = "vcs.revision"
	vcsModifiedKey  = "vcs.modified"
)

var (
	// ErrStale reports a cached tree that was written for other source, for
	// another PHP version or mode, or by another build of this module.
	ErrStale = errors.New("ast: cached syntax tree is stale")
	// ErrCorrupt reports bytes that are not a whole cached syntax tree.
	ErrCorrupt = errors.New("ast: cached syntax tree is corrupt")
)

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

type header struct {
	magic     [8]byte
	schema    uint64
	source    uint64
	format    uint32
	order     uint32
	sourceLen uint32
	version   token.Version
	mode      Mode
	_         [2]byte
	root      NodeID
	shebang   Span
	nodes     uint32
	extra     uint32
	docs      uint32
	errors    uint32
	warnings  uint32
	messages  uint32
	body      uint32
	sum       uint32
	_         uint32
}

//nolint:gosec // The header is written and read as its own bytes.
func (h *header) bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(h)), headerSize)
}

func (h *header) checksum() uint32 {
	return crc32.Checksum(h.bytes()[:headerSummed], castagnoli)
}

func (h *header) diagnosticsSize() int {
	return int(h.errors+h.warnings)*diagnosticSize + int(h.messages)
}

//nolint:gosec // The checksums only read the source.
func sourceHash(src string) uint64 {
	b := unsafe.Slice(unsafe.StringData(src), len(src))
	return uint64(crc32.Checksum(b, castagnoli))<<32 | uint64(crc32.ChecksumIEEE(b))
}

var schemaFingerprint = sync.OnceValue(func() uint64 {
	h := fnv.New64a()
	fmt.Fprint(h, encodingFormat, fingerprintSep, headerSize, fingerprintSep, recordWords, fingerprintSep, docWords, fingerprintSep, diagnosticSize, fingerprintSep, parenthesizedBit)
	for k := range NumKinds {
		lay := kindLayouts[k]
		fmt.Fprint(h, fingerprintSep, kindNames[k], fingerprintSep, kindCategories[k], fingerprintSep, lay.inline)
		for _, s := range lay.slots {
			fmt.Fprint(h, fingerprintSep, s)
		}
	}
	for k := range token.NumKinds {
		fmt.Fprint(h, fingerprintSep, k.String(), fingerprintSep, k.Text())
	}
	fmt.Fprint(h, fingerprintSep, token.Latest, fingerprintSep, moduleBuild())
	return h.Sum64()
})

func moduleBuild() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return develVersion
	}
	module := path.Dir(reflect.TypeFor[File]().PkgPath())
	if info.Main.Path == module {
		var build strings.Builder
		build.WriteString(info.Main.Version)
		for _, s := range info.Settings {
			if s.Key == vcsRevisionKey || s.Key == vcsModifiedKey {
				build.WriteString(fingerprintSep + s.Value)
			}
		}
		return build.String()
	}
	for _, dep := range info.Deps {
		if dep.Path != module {
			continue
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}
		return dep.Version + fingerprintSep + dep.Sum
	}
	return develVersion
}

// Encode writes the tree in the binary cache format: a fixed header, the
// diagnostics, then the tree's own memory block as it is, so Decode reads it
// back with no parsing. The bytes are in this machine's byte order and are
// tied to src, the PHP version, the mode and this build of the module;
// Decode refuses them as ErrStale when any of those differ.
func (f *File) Encode(w io.Writer, src string) error {
	f.checkOpen()
	h := header{
		schema:    schemaFingerprint(),
		source:    sourceHash(src),
		format:    encodingFormat,
		order:     byteOrderMark,
		sourceLen: uint32(len(src)),
		version:   f.Version,
		mode:      f.Mode,
		root:      f.root,
		shebang:   f.Shebang,
		nodes:     uint32(len(f.nodes)),
		extra:     uint32(len(f.extra)),
		docs:      uint32(len(f.docs)),
		errors:    uint32(len(f.Errors)),
		warnings:  uint32(len(f.Warnings)),
	}
	copy(h.magic[:], encodingMagic)
	for _, e := range f.Errors {
		h.messages += uint32(len(e.Message))
	}
	for _, e := range f.Warnings {
		h.messages += uint32(len(e.Message))
	}
	buf := make([]byte, headerSize, headerSize+h.diagnosticsSize())
	buf = appendDiagnostics(buf, f.Errors, f.Warnings)
	block := f.block()
	h.body = crc32.Update(crc32.Checksum(buf[headerSize:], castagnoli), castagnoli, block)
	h.sum = h.checksum()
	copy(buf, h.bytes())
	if _, err := w.Write(buf); err != nil {
		return fmt.Errorf(errEncoding, len(f.nodes), err)
	}
	if _, err := w.Write(block); err != nil {
		return fmt.Errorf(errEncoding, len(f.nodes), err)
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

// Decode reads a tree written by Encode for src, parsed for version in
// mode. It returns ErrStale when the bytes were written for anything else and
// ErrCorrupt when they are not a whole tree.
func Decode(r io.Reader, src string, version token.Version, mode Mode) (*File, error) {
	var h header
	if err := readFull(r, h.bytes()); err != nil {
		return nil, fmt.Errorf(errDecodingHeader, err)
	}
	if err := h.check(src, version, mode); err != nil {
		return nil, err
	}
	diags := make([]byte, h.diagnosticsSize())
	if err := readFull(r, diags); err != nil {
		return nil, fmt.Errorf(errDecodingDiagnostics, len(diags), err)
	}
	f := &File{Version: version, Mode: mode, Shebang: h.shebang, root: h.root}
	if err := f.allocate(int(h.nodes), int(h.extra), int(h.docs)); err != nil {
		return nil, err
	}
	block := f.block()
	if err := readFull(r, block); err != nil {
		return nil, errors.Join(fmt.Errorf(errDecodingTree, h.nodes, err), f.Close())
	}
	if crc32.Update(crc32.Checksum(diags, castagnoli), castagnoli, block) != h.body {
		return nil, errors.Join(fmt.Errorf(errBodyChecksum, ErrCorrupt), f.Close())
	}
	f.Errors, f.Warnings = decodeDiagnostics(diags, int(h.errors), int(h.warnings))
	return f, nil
}

func readFull(r io.Reader, buf []byte) error {
	_, err := io.ReadFull(r, buf)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf(errShortRead, ErrCorrupt, err)
	}
	return err
}

func (h *header) check(src string, version token.Version, mode Mode) error {
	switch {
	case string(h.magic[:]) != encodingMagic:
		return fmt.Errorf(errNotEncoded, ErrCorrupt)
	case h.order != byteOrderMark:
		return fmt.Errorf(errByteOrder, ErrStale)
	case h.format != encodingFormat:
		return fmt.Errorf(errFormat, h.format, encodingFormat, ErrStale)
	case h.sum != h.checksum():
		return fmt.Errorf(errHeaderChecksum, ErrCorrupt)
	case h.schema != schemaFingerprint():
		return fmt.Errorf(errSchema, ErrStale)
	case h.version != version:
		return fmt.Errorf(errVersion, h.version, version, ErrStale)
	case h.mode != mode:
		return fmt.Errorf(errMode, h.mode, mode, ErrStale)
	case h.sourceLen != uint32(len(src)) || h.source != sourceHash(src):
		return fmt.Errorf(errSource, ErrStale)
	}
	return nil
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
