package fifo

import (
	"fmt"
	"os"
	"syscall"
)

type File struct {
	*os.File
}

func (f *File) Close() error {
	err := f.File.Close()
	if err2 := os.Remove(f.File.Name()); err != nil {
		if err != nil {
			err = fmt.Errorf("close fifo: %w; remove fifo: %w", err, err2)
		} else {
			err = err2
		}
	}
	return err
}

func Create(path string, mode uint32) (*File, error) {
	if _, err := os.Stat(path); err == nil {
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("remove %s: %w", path, err)
		}
	}
	if err := syscall.Mkfifo(path, 0666); err != nil {
		return nil, fmt.Errorf("create fifo: %w", err)
	}

	fifo, err := os.Create(path)
	if err != nil {
		_ = os.Remove(path)
		return nil, fmt.Errorf("open fifo: %w", err)
	}
	return &File{File: fifo}, nil
}
