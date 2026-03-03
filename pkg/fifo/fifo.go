package fifo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func Create(_ context.Context, path string, mode uint32) (*File, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := syscall.Mkfifo(path, mode); err != nil {
				return nil, fmt.Errorf("create fifo: %w", err)
			}
		}
		// if err := os.Remove(path); err != nil {
		// 	return nil, fmt.Errorf("remove %s: %w", path, err)
		// }
	}

	fd, err := unix.Open(path, unix.O_WRONLY, mode)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", path, err)
	}
	return &File{path: path, fd: fd}, nil
}

type File struct {
	path string
	fd   int
}

func (f *File) Close() error {
	if f.fd < 1 {
		return nil
	}
	return unix.Close(f.fd)
}

func (f File) String() string {
	return f.path
}

func (f *File) Write(b []byte) error {
	// this blocks until a read call happens
	cnt, err := unix.Write(f.fd, b)
	if err != nil {
		return fmt.Errorf("writing %s: %w", f.path, err)
	}
	if cnt != len(b) {
		return fmt.Errorf("no enough written! should %d have %d", len(b), cnt)
	}
	return nil
}
