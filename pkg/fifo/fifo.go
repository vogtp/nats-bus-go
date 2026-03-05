package fifo

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func Create(sl *slog.Logger, path string, mode uint32) (*File, error) {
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

	f := &File{
		sl:   sl.With("file.path", path),
		path: path,
		mode: mode,
		flushTimeout: 500 * time.Millisecond,
	}
	if err := f.Open(); err != nil {
		return nil, err
	}
	return f, nil
}

type File struct {
	sl *slog.Logger

	path string
	mode uint32

	fd           int
	flushTimeout time.Duration

	mu sync.Mutex
}

func (f *File) Open() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd > 0 {
		f.log("Not open fd==%d\n", f.fd)
		return nil
	}

	if err := f.Remove(); err != nil {
		return err
	}
	if err := syscall.Mkfifo(f.path, f.mode); err != nil {
		return fmt.Errorf("create fifo: %w", err)
	}
	f.log("Opening %q (%d)\n", f.path, f.fd)
	fd, err := unix.Open(f.path, unix.O_WRONLY, f.mode)
	if err != nil {
		return fmt.Errorf("create %s: %w", f.path, err)
	}
	f.fd = fd
	f.log("Opened %q (%d)\n", f.path, f.fd)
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
		f.log("Not close fd==%d\n", f.fd)
		return nil
	}
	if err := unix.Close(f.fd); err != nil {
		return err
	}
	if err := f.Remove(); err != nil {
		return err
	}
	f.log("Closed %q (%d)\n", f.path, f.fd)
	f.fd = 0
	return nil
}

func (f *File) String() string {
	return f.path
}

func (f *File) log(format string, a ...any) {
	f.sl.Debug(fmt.Sprintf(format, a))
}

func (f *File) Write(b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd < 1 {
		f.log("Write open fd==%d\n", f.fd)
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
