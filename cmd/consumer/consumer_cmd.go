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

func New() *cobra.Command {
	consumerCmd.AddCommand(consumerListCmd)
	consumerCmd.AddCommand(consumerEditCmd)
	return consumerCmd
}

var consumerCmd = &cobra.Command{
	Use:     "consumer",
	Short:   "OIM Bus System Consumer Endpoint",
	Aliases: []string{"c", "con", "endpoint"},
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

var consumerListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List OIM Bus System Consumer Endpoint",
	Aliases: []string{"ls", "show"},
	RunE: func(cmd *cobra.Command, args []string) error {
		hostname, err := os.Hostname()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		ll := logger.New().With("host", hostname)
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
		fmt.Println("Configured endpoints:")
		for _, ep := range eps {
			fmt.Printf("  %s\n", ep)
		}
		return nil
	},
}
