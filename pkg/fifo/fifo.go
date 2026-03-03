package fifo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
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

	f := &File{path: path, mode: mode}
	if err := f.Open(); err != nil {
		return nil, err
	}
	return f, nil
}

type File struct {
	path string
	mode uint32

	fd int

	mu sync.Mutex
}

func (f *File) Open() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd > 0 {
		fmt.Printf("Not open fd==%d\n", f.fd)
		return nil
	}

	if err := f.Remove(); err != nil {
		return err
	}
	if err := syscall.Mkfifo(f.path, f.mode); err != nil {
		return fmt.Errorf("create fifo: %w", err)
	}
	fmt.Printf("Opening %q (%d)\n", f.path, f.fd)
	fd, err := unix.Open(f.path, unix.O_WRONLY, f.mode)
	if err != nil {
		return fmt.Errorf("create %s: %w", f.path, err)
	}
	f.fd = fd
	fmt.Printf("Opened %q (%d)\n", f.path, f.fd)
	return nil
}

func (f *File) Remove() error {
	if err := os.Remove(f.path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("remove %q: %w", f.path, err)
	}
	return nil
}

func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd < 1 {
		fmt.Printf("Not close fd==%d\n", f.fd)
		return nil
	}
	if err := unix.Close(f.fd); err != nil {
		return err
	}
	if err := f.Remove(); err != nil {
		return err
	}
	fmt.Printf("Closed %q (%d)\n", f.path, f.fd)
	f.fd = 0
	return nil
}

func (f *File) String() string {
	return f.path
}

func (f *File) Write(b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd < 1 {
		fmt.Printf("Write open fd==%d\n", f.fd)
		if err := f.Open(); err != nil {
			return err
		}
	}
	// this blocks until a read call happens
	cnt, err := unix.Write(f.fd, b)
	if err != nil {
		return fmt.Errorf("writing %q (%d): %w", f.path, f.fd, err)
	}
	if cnt != len(b) {
		return fmt.Errorf("no enough written! should %d have %d", len(b), cnt)
	}
	return nil
}
