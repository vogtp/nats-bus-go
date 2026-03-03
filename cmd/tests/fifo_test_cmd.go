package tests

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sync"
	"text/template"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/fifo"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var testFifoCmd = &cobra.Command{
	Use:           "fifo <name> <subject>",
	Short:         "OIM Bus System",
	Aliases:       []string{"f"},
	SilenceErrors: true,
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
	fifo, err := fifo.Create(ctx, ll, name, 0666)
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
	// msgs, err := cons.Messages(jetstream.PullMaxMessages(1))
	// if err != nil {
	// 	return err
	// }
	// nextCtx := ctx
	// for {
	// 	msg, err := msgs.Next(jetstream.NextContext(nextCtx))
	// 	if err != nil {
	// 		ll.Info("Next: no more messages", "err", err)
	// 		if err := fifo.Close(); err != nil {
	// 			ll.Warn("Error closing fifo", "err", err)
	// 			continue
	// 		}
	// 		if err := fifo.Open(); err != nil {
	// 			ll.Warn("Error reopening fifo", "err", err)
	// 			continue
	// 		}
	// 		nextCtx = ctx
	// 		continue
	// 	}

	// 	d := fmt.Sprintf("%s [%v] %s: %s\n", time.Now().Format(time.DateTime), idx, msg.Subject(), msg.Data())
	// 	if err := fifo.Write([]byte(d)); err != nil {
	// 		ll.Warn("Cannot write fifo", "fifo", fifo, "err", err, "", msg.Headers())
	// 		continue
	// 	}
	// 	idx++
	// 	if err := msg.Ack(); err != nil {
	// 		ll.Warn("Cannot ack message", "msg", msg)
	// 		return err
	// 	}
	// 	fmt.Printf("Consumed: %d Pending: %d\n", idx, cons.CachedInfo().NumPending)

	// 	nextCtx, _ = context.WithTimeout(ctx, 500*time.Millisecond)
	// }

	msgChan := make(chan jetstream.Msg, 1)
	consCtx, err := cons.Consume(func(msg jetstream.Msg) {
		msgChan <- msg
	})
	if err != nil {
		panic(err)
	}
	_ = consCtx
	defer consCtx.Stop()
	fmt.Printf("Consumer started, starting writer\n")
	go func() {
		timer := time.NewTicker(500 * time.Millisecond)
		last := time.Now()
		flushed := true
		var mu sync.Mutex
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				if flushed || time.Since(last) < 499*time.Millisecond {
					continue
				}
				if !mu.TryLock() {
					continue
				}
				fmt.Println("Flushing pipe")
				if err := fifo.Close(); err != nil {
					ll.Warn("Error closing fifo", "err", err)
				}
				if err := fifo.Open(); err != nil {
					ll.Warn("Error reopening fifo", "err", err)
				}
				flushed = true
				mu.Unlock()
			case msg := <-msgChan:
				mu.Lock()
				// tmpl:=template.Must(template.New(name).Parse("{{.Now}} [{{.Idx}}] {{.Subject}}: {{.Data}}\n"))

				data := data{
					Idx:     idx,
					Now:     time.Now().Format(time.DateTime),
					Subject: msg.Subject(),
					Data:    string(msg.Data()),
				}
				var buf bytes.Buffer
				if err := tmpl.Execute(&buf, data); err != nil {
					ll.Warn("Execute template", "err", err)
					msg.Nak()
					continue
				}
				//d := fmt.Sprintf("%s [%v] %s: %s\n", time.Now().Format(time.DateTime), idx, msg.Subject(), msg.Data())
				if err := fifo.Write(buf.Bytes()); err != nil {
					ll.Warn("Cannot write fifo", "fifo", fifo, "err", err)
					msg.Nak()
					mu.Unlock()
					continue
				}
				idx++
				if err := msg.Ack(); err != nil {
					ll.Warn("Cannot ack message", "msg", msg)
					msg.Nak()
					mu.Unlock()
					continue
				}
				fmt.Printf("Consumed: %d \n", idx)

				last = time.Now()
				flushed = false
				mu.Unlock()
			}
		}
	}()
	<-ctx.Done()
	os.Exit(0) //FIXME hackish to exit while fifo.Write is active,
	return nil
}

var (
	tmpl = template.Must(template.New("bus").Parse("{{.Now}} [{{.Idx}}] {{.Subject}}: {{.Data}}\n"))
)

type data struct {
	Now     string
	Idx     int
	Subject string
	Data    string
}
