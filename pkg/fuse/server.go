package fuse

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
)

func Start(ctx context.Context, ll *slog.Logger, mountpoint string, bus *bus.Bus, epcs []endpoint.Connector) (func() error, error) {
	opts := &fs.Options{
		Logger: log.Default(),
	}
	opts.Debug = ll.Enabled(ctx, slog.LevelDebug)
	root := &EndpointRoot{bus: bus, epcs: epcs, sl: ll}
	server, err := fs.Mount(mountpoint, root, opts)
	if err != nil {
		ll.Error("Cannot mount fuse filesystem", "err", err)
		if err2 := syscall.Unmount(mountpoint, 0); err2 != nil {
			return nil, fmt.Errorf("mounting fuse: %w (umount: %v)", err, err2)
		}
		if server, err = fs.Mount(mountpoint, root, opts); err != nil {
			return nil, fmt.Errorf("mounting fuse: %w", err)
		}
	}
	return server.Unmount, nil
}
