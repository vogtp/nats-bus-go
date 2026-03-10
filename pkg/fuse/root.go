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
	sl     *slog.Logger
	bus    *bus.Bus
	epCfgs []endpoint.Config
}

func (r *EndpointRoot) OnAdd(ctx context.Context) {
	for i, epCfg := range r.epCfgs {
		// fs.MemRegularFile
		node := &EndpointInode{
			bus:   r.bus,
			sl:    r.sl,
			epCfg: epCfg,
		}
		var err error
		node.cons, err = r.bus.GetConsumer(epCfg.Name, epCfg.Subjects)
		if err != nil {
			r.sl.Warn("Cannot get consumer", "err", err, "name", epCfg.Name, "subjects", epCfg.Subjects)
		}
		ch := r.NewPersistentInode(ctx, node, fs.StableAttr{Ino: uint64(i + 1)})
		r.addChild(ctx, epCfg, ch)
	}

}

func (r *EndpointRoot) addChild(ctx context.Context, epCfg endpoint.Config, ch *fs.Inode) (success bool) {
	p := r.EmbeddedInode()
	ll:=r.sl.With("filename",epCfg.FileName, "path", filepath.Dir(epCfg.FileName), "Base",filepath.Base(epCfg.FileName))
	for _, dir := range strings.Split(filepath.Dir(epCfg.FileName), "/") {
		if len(dir) == 0 || dir == "." || dir == ".." {
			continue
		}
		ll.Warn("Create directory node","dir",dir)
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
	return p.AddChild(filepath.Base(epCfg.FileName), ch, false)
}

func (r *EndpointRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0755
	return fs.OK
}
