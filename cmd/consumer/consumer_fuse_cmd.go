package consumer

import (
	"os"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/fuse"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var consumerFuseCmd = &cobra.Command{
	Use:     "fuse <mount_point>",
	Short:   "FUSE OIM Bus System Consumer Endpoint",
	Long:    `Filesize is the number of pending records times 1000`,
	Aliases: []string{"mount"},
	RunE:    fuseMain,
}

func fuseMain(cmd *cobra.Command, args []string) error {
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	ll := logger.New()

	mountPoint := "mnt"
	if len(args) > 0 {
		mountPoint = args[0]
	}

	b, err := bus.New(ctx, ll)
	if err != nil {
		return err
	}
	defer b.Close()
	kv, err := b.KV()
	if err != nil {
		return err
	}
	eps, err := endpoint.List(ctx, ll, kv, hostname)
	if err != nil {
		return err
	}
	unmount, err := fuse.Start(ctx, ll, mountPoint, b, eps)
	if err != nil {
		return nil
	}
	defer unmount()

	<-ctx.Done()
	return nil
}
