package consumer

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/fifo"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var consumerFifoCmd = &cobra.Command{
	Use:     "fifo",
	Short:   "FIFO OIM Bus System Consumer Endpoint",
	Aliases: []string{"pipe"},
	RunE: func(cmd *cobra.Command, args []string) error {
		hostname, err := os.Hostname()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		ll := logger.New().With("host", hostname)
		ll.Info(fmt.Sprintf("Starting consumer endpoint on %s (Version %v)", hostname, cfg.Version))

		go func() {
			//FIXME hackish to exit while fifo.Write is active....
			<-ctx.Done()
			os.Exit(0)
		}()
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
		for _, ep := range eps {
			ll.Info("Starting endpoint", "endpoint", ep)
			fifo, err := fifo.Create(ll, ep)
			if err != nil {
				return fmt.Errorf("create fifo %q: %w", ep.Name, err)
			}
			defer fifo.Close()
			if err := fifo.Consume(ctx, b); err != nil {
				return err
			}
		}
		<-ctx.Done()
		return nil
	},
}
