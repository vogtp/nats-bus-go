package fuse

import (
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
)

type EndpointRoot struct {
	fs.Inode
	sl   *slog.Logger
	bus  *bus.Bus
	epcs []endpoint.Connector
}

func (r *EndpointRoot) OnAdd(ctx context.Context) {
	for i, epc := range r.epcs {
		// fs.MemRegularFile
		node := &EndpointInode{
			bus: r.bus,
			sl:  r.sl.With("endpoint_connector", epc),
			epc: epc,
		}
		var err error
		node.cons, err = r.bus.GetConsumer(epc.Name, epc.Subjects)
		if err != nil {
			r.sl.Warn("Cannot get consumer", "err", err, "name", epc.Name, "subjects", epc.Subjects)
		}
		ch := r.NewPersistentInode(ctx, node, fs.StableAttr{Ino: uint64(i + 1)})
		r.addChild(ctx, epc, ch)
	}

}

func (r *EndpointRoot) addChild(ctx context.Context, epc endpoint.Connector, ch *fs.Inode) (success bool) {
	p := r.EmbeddedInode()
	ll := r.sl.With("filename", epc.FileName, "path", filepath.Dir(epc.FileName), "Base", filepath.Base(epc.FileName))
	for _, dir := range strings.Split(filepath.Dir(epc.FileName), "/") {
		if len(dir) == 0 || dir == "." || dir == ".." {
			continue
		}
		ll.Info("Create directory node", "dir", dir)
		ch := p.GetChild(dir)
		if ch == nil {
			ch = p.NewPersistentInode(ctx,
				&fs.Inode{},
				fs.StableAttr{Mode: syscall.S_IFDIR})
			p.AddChild(dir, ch, false)
		}
		p = ch
	}
	ll.Info("Create file")
	return p.AddChild(filepath.Base(epc.FileName), ch, false)
}

func (r *EndpointRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0755
	return fs.OK
}
