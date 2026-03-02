package tests

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/fifo"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var testFifoCmd = &cobra.Command{
	Use:     "fifo <name> <subject>",
	Short:   "OIM Bus System",
	Aliases: []string{"f"},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		ll := logger.New()

		name := "fifo"
		if len(args) > 0 {
			name = args[0]
		}

		subj := "oim.>"
		if len(args) > 1 {
			subj = args[2]
		}
		fifo, err := fifo.Create(name, 0666)
		if err != nil {
			return fmt.Errorf("create fifo: %w", err)
		}
		defer fifo.Close()
		b, err := bus.New(ctx, ll)
		if err != nil {
			return err
		}
		cons, err := b.GetConsumer(name, []string{subj})
		if err != nil {
			return err
		}
		go func() {
			fmt.Printf("Subscribe file %q to %q\n", name, subj)
			idx := 0
			_, err := cons.Consume(func(msg jetstream.Msg) {
				fmt.Fprintf(fifo, "%s [%v] %s: %s\n", time.Now().Format(time.DateTime), idx, msg.Subject(), msg.Data())
				idx++
				if err := msg.Ack(); err != nil {
					ll.Warn("Cannot ack message", "msg", msg)
				}
				fmt.Printf("Consumed: %d \n", idx)

			})
			if err != nil {
				panic(err)
			}
			// defer consCtx.Stop()
		}()
		<-cmd.Context().Done()
		return nil
	},
}
