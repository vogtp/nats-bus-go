package test

import (
	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
)

func New() *cobra.Command {
	testCmd.AddCommand(fifoTestCmd)
	testCmd.AddCommand(produceTestCmd)
	testCmd.AddCommand(fuseTestCmd)
	testCmd.AddCommand(getKvStoreTestCmd())
	return testCmd
}

var testCmd = &cobra.Command{
	Use:     "tests",
	Short:   "OIM Bus System",
	Aliases: []string{"t"},
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Print(cmd.UsageString())
		cmd.Printf("Version %v\n", cfg.Version)
	},
}
