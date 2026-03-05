package consumer

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

func New() *cobra.Command {
	return testCmd
}

var testCmd = &cobra.Command{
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
		fmt.Println("Found endpoints:")
		for _, ep := range eps {
			fmt.Printf("  %s\n", ep)
		}
		return nil
	},
}
