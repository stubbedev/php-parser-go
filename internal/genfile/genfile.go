package genfile

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	tempPattern = ".*.tmp"
	sizeTrailer = 4
	copyBuffer  = 32 << 10
	errTemp     = "creating a temporary file for %s: %w"
	errWrite    = "writing %s: %w"
	errRename   = "renaming %s to %s: %w"
	errRead     = "reading %s: %w"
	errShort    = "reading %s: %d bytes are no gzip stream"
	errOpenTag  = "reading %s: it does not start with %s"
)

func Write(name string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), filepath.Base(name)+tempPattern)
	if err != nil {
		return fmt.Errorf(errTemp, name, err)
	}
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return errors.Join(fmt.Errorf(errWrite, tmp.Name(), err), os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), name); err != nil {
		return errors.Join(fmt.Errorf(errRename, tmp.Name(), name, err), os.Remove(tmp.Name()))
	}
	return nil
}

func Gzip(data []byte) ([]byte, error) {
	var out bytes.Buffer
	w, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func PHP(fsys fs.FS, names ...string) (string, error) {
	files := make([][]byte, len(names))
	size := 0
	for i, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return token.TextNone, fmt.Errorf(errRead, name, err)
		}
		if len(data) < sizeTrailer {
			return token.TextNone, fmt.Errorf(errShort, name, len(data))
		}
		files[i] = data
		size += int(binary.LittleEndian.Uint32(data[len(data)-sizeTrailer:]))
	}
	var out strings.Builder
	out.Grow(size)
	var r gzip.Reader
	buf := make([]byte, copyBuffer)
	for i, data := range files {
		if err := r.Reset(bytes.NewReader(data)); err != nil {
			return token.TextNone, fmt.Errorf(errRead, names[i], err)
		}
		if i > 0 {
			var tag [len(token.TextOpenTag)]byte
			if _, err := io.ReadFull(&r, tag[:]); err != nil {
				return token.TextNone, fmt.Errorf(errRead, names[i], err)
			}
			if string(tag[:]) != token.TextOpenTag {
				return token.TextNone, fmt.Errorf(errOpenTag, names[i], token.TextOpenTag)
			}
		}
		if _, err := io.CopyBuffer(&out, &r, buf); err != nil {
			return token.TextNone, fmt.Errorf(errRead, names[i], err)
		}
	}
	return out.String(), nil
}
