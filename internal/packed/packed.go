package packed

import (
	"fmt"
	"slices"
	"unsafe"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	wordSize          = int(unsafe.Sizeof(uint32(0)))
	msgOverAligned    = "packed: %T needs %d-byte alignment, more than a block's %d"
	msgShortBlockBody = "packed: %d %T need %d bytes, the block has %d"
)

func Size[T any](n uint32) int {
	var zero T
	return int(unsafe.Sizeof(zero)) * int(n)
}

//nolint:gosec // Packed types hold only fixed-size integers and are stored as their bytes.
func Bytes[S ~[]T, T any](s S) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), Size[T](uint32(len(s))))
}

//nolint:gosec // A packed value is stored as its bytes.
func Of[T any](v *T) []byte { return unsafe.Slice((*byte)(unsafe.Pointer(v)), Size[T](1)) }

//nolint:gosec // A block is made of 4-byte words, so it is aligned for every packed type.
func Block(size int) []byte {
	words := make([]uint32, (size+wordSize-1)/wordSize)
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(words))), size)
}

//nolint:gosec // body starts at a multiple of 4 bytes of a block, the most any packed type needs.
func Cut[S ~[]T, T any](dst *S, body []byte, n uint32) []byte {
	var zero T
	if align := int(unsafe.Alignof(zero)); align > wordSize {
		panic(fmt.Sprintf(msgOverAligned, zero, align, wordSize))
	}
	size := Size[T](n)
	if size > len(body) {
		panic(fmt.Sprintf(msgShortBlockBody, n, zero, size, len(body)))
	}
	if n > 0 {
		*dst = unsafe.Slice((*T)(unsafe.Pointer(unsafe.SliceData(body))), n)
	}
	return body[size:]
}

//nolint:gosec // The caller never writes the bytes again while the string is in use.
func Text(body []byte) string {
	if len(body) == 0 {
		return token.TextNone
	}
	return unsafe.String(unsafe.SliceData(body), len(body))
}

//nolint:gosec // The string is only read.
func TextBytes(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }

func Reserve[S ~[]T, T any](s S, n int) S {
	if cap(s)-len(s) >= n {
		return s
	}
	return slices.Grow(s, max(n, len(s)))
}
