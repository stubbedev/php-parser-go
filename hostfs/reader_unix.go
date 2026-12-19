//go:build unix

package hostfs

import (
	"errors"
	"io"
	"io/fs"
	"syscall"
)

const opOpen = "open"

func (r *Reader) readHost(abs string) ([]byte, error) {
	fd, err := retry(func() (int, error) { return syscall.Open(abs, syscall.O_RDONLY|syscall.O_CLOEXEC, 0) })
	if err != nil {
		return nil, &fs.PathError{Op: opOpen, Path: abs, Err: err}
	}
	data, err := r.fill(func(b []byte) (int, error) {
		n, err := retry(func() (int, error) { return syscall.Read(fd, b) })
		if n == 0 && err == nil {
			return 0, io.EOF
		}
		return n, err
	})
	if err != nil {
		err = &fs.PathError{Op: opRead, Path: abs, Err: err}
	}
	return data, errors.Join(err, syscall.Close(fd))
}

func retry(call func() (int, error)) (int, error) {
	for {
		n, err := call()
		if !errors.Is(err, syscall.EINTR) {
			return max(n, 0), err
		}
	}
}
