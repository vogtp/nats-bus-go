package fuse

import (
	"context"
	"log"
	"log/slog"

	"github.com/hanwen/go-fuse/v2/fs"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
)

func Start(ctx context.Context, ll *slog.Logger, mountpoint string, bus *bus.Bus, epCfgs []endpoint.Config) (func() error, error) {
	opts := &fs.Options{
		Logger: log.Default(),
	}
	opts.Debug = ll.Enabled(ctx, slog.LevelDebug)
	root := &EndpointRoot{bus: bus, epCfgs: epCfgs, sl: ll}
	server, err := fs.Mount(mountpoint, root, opts)
	if err != nil {
		server.Unmount()
		server, err = fs.Mount(mountpoint, root, opts)
	}
	return server.Unmount, err
}
