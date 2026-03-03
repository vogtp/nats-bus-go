package tests

import (
	"context"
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

		name := "fifo"
		if len(args) > 0 {
			name = args[0]
		}

		subj := "oim.>"
		if len(args) > 1 {
			subj = args[1]
		}

		return fifoWrite(ctx, name, subj)
	},
}

func fifoWrite(ctx context.Context, name string, subj string) error {
	ll := logger.New()
	fifo, err := fifo.Create(ctx, name, 0666)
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
	fmt.Printf("Subscribe file %q to %q\n", name, subj)
	idx := 0
	consCtx, err := cons.Consume(func(msg jetstream.Msg) {
		d := fmt.Sprintf("%s [%v] %s: %s\n", time.Now().Format(time.DateTime), idx, msg.Subject(), msg.Data())
		if err := fifo.Write([]byte(d)); err != nil {
			ll.Warn("Cannot write fifo", "fifo", fifo, "err", err)
		}
		// l, err := fifo.WriteString(d)
		// if err != nil {
		// 	ll.Error("Cannot write to fifo", "err", err, "fife", fifo)
		// 	return
		// }
		// if l < len(d){
		// 	ll.Info("Not written all", "written",l,"data",len(d))
		// 	return
		// }
		// if err := fifo.Sync(); err != nil {
		// 	ll.Debug("Cannot sync fifo", "fifo", fifo, "err", err)
		// 	return
		// }
		// ll.Info("synced fifo", "fifo", fifo, "err", err)
		idx++
		if err := msg.Ack(); err != nil {
			ll.Warn("Cannot ack message", "msg", msg)
			return
		}
		fmt.Printf("Consumed: %d \n", idx)

	})
	if err != nil {
		panic(err)
	}
	_ = consCtx
	// defer consCtx.Stop()
	<-ctx.Done()
	return nil
}
