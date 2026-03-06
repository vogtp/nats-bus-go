package fuse

import (
	"context"
	"log/slog"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
)

type EndpointRoot struct {
	fs.Inode
	sl     *slog.Logger
	bus    *bus.Bus
	epCfgs []endpoint.Config
}

func (r *EndpointRoot) OnAdd(ctx context.Context) {
	for _, epCfg := range r.epCfgs {
		// fs.MemRegularFile
		node := &EndpointInode{
			bus:   r.bus,
			sl:    r.sl,
			epCfg: epCfg,
			Attr: fuse.Attr{
				Mode: epCfg.FilePerm,
			},
		}
		var err error
		node.cons, err = r.bus.GetConsumer(epCfg.Name, epCfg.Subjects)
		if err != nil {
			r.sl.Warn("Cannot get consumer", "err", err, "name", epCfg.Name, "subjects", epCfg.Subjects)
		}
		ch := r.NewPersistentInode(ctx, node, fs.StableAttr{Ino: 2})
		r.AddChild(epCfg.FileName, ch, false)
	}

}

func (r *EndpointRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0755
	return 0
}
