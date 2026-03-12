package fuse

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"syscall"
	"text/template"
	"time"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/nats-io/nats.go/jetstream"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
)

type EndpointInode struct {
	fs.Inode
	sl  *slog.Logger
	idx int

	epc     endpoint.Connector
	bus     *bus.Bus
	cons    jetstream.Consumer
	consCtx jetstream.ConsumeContext

	msgChan  chan jetstream.Msg
	stopChan chan bool
	mu       sync.Mutex

	isOpen     bool
	timer      *time.Timer
	oldFormat  string
	cachedTmpl *template.Template
}

func newEndpointInode(sl *slog.Logger, bus *bus.Bus, epc endpoint.Connector) (*EndpointInode, error) {
	cons, err := bus.GetConsumer(epc.Name, epc.Subjects)
	if err != nil {
		return nil, fmt.Errorf("get consumer: %w", &err)
	}
	f := &EndpointInode{
		bus:  bus,
		sl:   sl.With("endpoint_connector", epc),
		epc:  epc,
		cons: cons,
	}
	f.msgChan = make(chan jetstream.Msg, 1)
	f.stopChan = make(chan bool)
	return f, nil
}

var _ = (fs.NodeOpener)((*EndpointInode)(nil))
var _ = (fs.NodeReader)((*EndpointInode)(nil))
var _ = (fs.NodeWriter)((*EndpointInode)(nil))
var _ = (fs.NodeFlusher)((*EndpointInode)(nil))
var _ = (fs.NodeGetattrer)((*EndpointInode)(nil))

func (f *EndpointInode) Open(ctx context.Context, flags uint32) (fh fs.FileHandle, fuseFlags uint32, errno syscall.Errno) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sl.Info("Open", "fh", fh)
	f.isOpen = true
	errChan := make(chan error)
	defer close(errChan)
	f.timer = time.NewTimer(f.epc.Timeout)
	last := time.Now()
	go func() {
		for range f.timer.C {
			if !f.isOpen || time.Since(last) < f.epc.Timeout-10*time.Millisecond {
				continue
			}
			f.stopChan <- true
		}
	}()
	go func() {
		var err error
		f.consCtx, err = f.cons.Consume(func(msg jetstream.Msg) {
			defer func() {
				if r := recover(); r != nil {
					f.sl.Error("Panic while consuming", "err", r)
				}
			}()
			f.msgChan <- msg
			f.sl.Debug("Got message")
			f.timer.Reset(f.epc.Timeout)
			last = time.Now()
		})
		errChan <- err
	}()
	err := <-errChan
	if err != nil {
		f.sl.Warn("Could not start consumer", "err", err)
		return nil, fuse.FOPEN_DIRECT_IO, fs.ToErrno(fmt.Errorf("consuming bus: %w", err))
	}
	f.sl.Debug("Opened")
	return nil, fuse.FOPEN_DIRECT_IO, fs.OK
}

func (f *EndpointInode) Flush(ctx context.Context, fh fs.FileHandle) syscall.Errno {
	defer func() {
		if r := recover(); r != nil {
			f.sl.Error("Recovered panic in flush", "err", r)
		}
	}()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sl.Info("Flush")
	f.isOpen = false
	if f.consCtx != nil {
		f.consCtx.Stop()
	}
	if f.timer != nil {
		f.timer.Stop()
	}
	return fs.OK
}

func (f *EndpointInode) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sl.Debug("Read")
	out.Attr = fuse.Attr{
		Mode: f.epc.FilePerm,
		//	Owner: fuse.Owner{Uid: 1000, Gid: 1000},  FIXME set owner?
	}
	out.Mtime = uint64(time.Now().Unix())
	if ci, err := f.cons.Info(ctx); err == nil {
		out.Attr.Size = ci.NumPending * 1000
	}
	return fs.OK
}

func (f *EndpointInode) Read(ctx context.Context, fh fs.FileHandle, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ll := f.sl
	ll.Debug("Read")

	select {
	case msg := <-f.msgChan:
		data := bus.Data{
			Idx:     f.idx,
			Now:     time.Now().Format(time.DateTime),
			Subject: msg.Subject(),
			Data:    string(msg.Data()),
		}
		var buf bytes.Buffer
		tmpl, err := f.tmpl()
		if err != nil {
			ll.Warn("Parse template", "err", err)
			msg.Nak()
			return nil, fs.ToErrno(err)
		}
		if err := tmpl.Execute(&buf, data); err != nil {
			ll.Warn("Execute template", "err", err)
			msg.Nak()
			return nil, fs.ToErrno(err)
		}

		if err := msg.Ack(); err != nil {
			ll.Warn("Cannot ack message", "msg", msg)
			msg.Nak()
			return nil, fs.ToErrno(err)
		}
		pl := ll
		if ll.Enabled(ctx, slog.LevelDebug) {
			pl = ll.With("bus.msg", msg)
		}
		pl.Debug("Consumed message", "idx", f.idx)
		f.idx++
		return fuse.ReadResultData(buf.Bytes()), fs.OK
	case <-f.stopChan:
		return fuse.ReadResultData([]byte("")), fs.OK

	}
}

func (f *EndpointInode) tmpl() (*template.Template, error) {
	if f.cachedTmpl != nil && f.oldFormat == f.epc.Format {
		return f.cachedTmpl, nil
	}
	if !strings.HasSuffix(f.epc.Format, "\n") {
		f.epc.Format = fmt.Sprintf("%s\n", f.epc.Format)
	}
	tmpl, err := template.New(f.epc.Name).Parse(f.epc.Format)
	if err != nil {
		return nil, err
	}
	f.cachedTmpl = tmpl
	f.oldFormat = f.epc.Format
	return f.cachedTmpl, nil

}

func (f *EndpointInode) Write(ctx context.Context, fh fs.FileHandle, data []byte, off int64) (written uint32, errno syscall.Errno) {
	r := bytes.NewReader(data)
	s := bufio.NewScanner(r)
	for s.Scan() {
		fmt.Printf("%q\n", s.Text())
	}
	return uint32(len(data)), fs.OK
}

// var _ = (fs.NodeAllocater)((*EndpointInode)(nil))

// func (f *EndpointInode) Allocate(ctx context.Context, fh fs.FileHandle, off uint64, size uint64, mode uint32) syscall.Errno {
// 	f.sl.Info("Allocate")

// 	return 0
// }

var _ = (fs.NodeSetattrer)((*EndpointInode)(nil))

func (f *EndpointInode) Setattr(ctx context.Context, fh fs.FileHandle, in *fuse.SetAttrIn, out *fuse.AttrOut) syscall.Errno {
	f.mu.Lock()
	defer f.mu.Unlock()
	//out.Attr = f.Attr
	return fs.OK
}
