package cmd

import (
	"github.com/spf13/cobra"
	"github.com/vogtp/nats-bus-go/cmd/consumer"
	"github.com/vogtp/nats-bus-go/cmd/kv"
	"github.com/vogtp/nats-bus-go/cmd/test"
	"github.com/vogtp/nats-bus-go/pkg/cfg"
	"github.com/vogtp/nats-bus-go/pkg/logger"
)

// New creates a cobra
func New() *cobra.Command {
	cfg.Parse()
	logger.New()

	rootCmd.AddCommand(test.Get())
	rootCmd.AddCommand(consumer.Get())
	rootCmd.AddCommand(kv.Get())

	return rootCmd
}

var rootCmd = &cobra.Command{
	Use:   "obs",
	Short: "OIM Bus System",
	// SilenceUsage:  true,
	// SilenceErrors: true,
	// CompletionOptions: cobra.CompletionOptions{
	// 	DisableDefaultCmd: true,
	// },
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Print(cmd.UsageString())
		cmd.Printf("Version %v\n", cfg.Version)
	},
}
