package test

import (
	"github.com/spf13/cobra"
)

var TEMPLATETestCmd = &cobra.Command{
	Use:           "TEMPLATE",
	Aliases:       []string{},
	SilenceErrors: false,
	SilenceUsage:  false,
	RunE:          TEMPLATEMain,
}

func TEMPLATEMain(cmd *cobra.Command, args []string) error {

	return nil
}
