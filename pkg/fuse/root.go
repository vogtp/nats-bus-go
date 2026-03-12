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
		node, err := newEndpointInode(r.sl, r.bus, epc)
		if err != nil {
			r.sl.Warn("Cannot create endpoint connector", "err", err, "endpoint.connector", epc)
			continue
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
