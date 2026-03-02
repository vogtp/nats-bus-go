package cmd

import (
	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/cmd/tests"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

// New creates a cobra
func New() *cobra.Command {

	cfg.Parse()
	logger.New()

	rootCmd.AddCommand(tests.New())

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
