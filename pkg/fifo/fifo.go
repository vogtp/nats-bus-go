package fifo

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"syscall"
	"text/template"

	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"golang.org/x/sys/unix"
)

func Create(sl *slog.Logger, epCfg endpoint.Config) (*File, error) {
	f := &File{
		sl:  sl.With("file.path", epCfg.FileName),
		cfg: epCfg,
	}
	_, err := f.tmpl()
	if err != nil {
		return nil, err
	}
	return f, nil
}

type File struct {
	sl  *slog.Logger
	cfg endpoint.Config
	fd  int
	mu  sync.Mutex

	oldFormat  string
	cachedTmpl *template.Template
}

func (f *File) Open() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd > 0 {
		return nil
	}

	if err := f.Remove(); err != nil {
		return err
	}
	if err := syscall.Mkfifo(f.cfg.FileName, f.cfg.FilePerm); err != nil {
		return fmt.Errorf("create fifo: %w", err)
	}
	f.sl.Debug("Opening fifo", "file.name", f.cfg.FileName)
	fd, err := unix.Open(f.cfg.FileName, unix.O_WRONLY, f.cfg.FilePerm)
	if err != nil {
		return fmt.Errorf("create %s: %w", f.cfg.FileName, err)
	}
	f.fd = fd
	f.sl.Debug("Opened fifo", "file.name", f.cfg.FileName)
	return nil
}

func (f *File) Remove() error {
	if err := os.Remove(f.cfg.FileName); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("remove %q: %w", f.cfg.FileName, err)
	}
	return nil
}

func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd < 1 {
		f.sl.Debug("Not closing", "fd", f.fd)
		return nil
	}
	if err := unix.Close(f.fd); err != nil {
		return err
	}
	if err := f.Remove(); err != nil {
		return err
	}
	f.fd = 0
	return nil
}

func (f *File) String() string {
	return f.cfg.FileName
}

func (f *File) Write(b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fd < 1 {
		if err := f.Open(); err != nil {
			return err
		}
	}
	// this blocks until a read call happens
	cnt, err := unix.Write(f.fd, b)
	if err != nil {
		return fmt.Errorf("writing %q (%d): %w", f.cfg.FileName, f.fd, err)
	}
	if cnt != len(b) {
		return fmt.Errorf("no enough written! should %d have %d", len(b), cnt)
	}
	return nil
}
