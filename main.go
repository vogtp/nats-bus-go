package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/cmd"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer stop()

	cobra.CheckErr(cmd.New().ExecuteContext(ctx))
}
