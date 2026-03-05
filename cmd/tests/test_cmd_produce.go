package tests

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/demodata"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var produceTestCmd = &cobra.Command{
	Use:     "produce <number>",
	Short:   "Produce test data",
	Aliases: []string{"p", "prod"},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		sl := logger.New()
		b, err := bus.New(ctx, sl)
		if err != nil {
			return err
		}
		defer b.Close()
		total := 10000
		if len(args) > 0 {
			if i, err := strconv.Atoi(args[0]); err == nil {
				total = i
			} else {
				sl.Warn("Not a number", "arg", args[0], "err", err)
			}
		}
		p := demodata.Person{}
		ticker := time.NewTicker(5 * time.Second)
		idx := 0
		defer func() { fmt.Printf("\nProduced %v records\n", idx) }()
		for idx = range total {
			if idx%100 == 0 {
				fmt.Print(".")
			}
			p.Anonymise()
			d, err := p.Json()
			if err != nil {
				sl.Warn("Cannot marshal person to json", "err", err)
				continue
			}
			sl.Debug("Publishing message", "idx", idx, "name", p.Nachname, "subject", p.BusSubj())
			if err := b.Publish(p.BusSubj(), d); err != nil {
				sl.Warn("Publish", "err", err)
			}
			select {
			case <-ticker.C:
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	},
}
