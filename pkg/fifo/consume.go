package fifo

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
)

func (f *File) Consume(ctx context.Context, b *bus.Bus, subj string) error {
	ll := f.sl.With("bus.subject", subj)
	cons, err := b.GetConsumer(f.path, []string{subj})
	if err != nil {
		return fmt.Errorf("create bus consumer: %w", err)
	}
	ll.Info("Subscribe to bus")

	msgChan := make(chan jetstream.Msg, 1)
	consCtx, err := cons.Consume(func(msg jetstream.Msg) {
		msgChan <- msg
	})
	if err != nil {
		return fmt.Errorf("consuming bus: %w", err)
	}
	_ = consCtx
	//defer consCtx.Stop()
	fmt.Printf("Consumer started, starting writer\n")
	go func() {
		timer := time.NewTicker(f.flushTimeout - 10*time.Millisecond)
		idx := 0
		last := time.Now()
		flushed := true
		var mu sync.Mutex
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				if flushed || time.Since(last) < f.flushTimeout {
					continue
				}
				if !mu.TryLock() {
					continue
				}
				ll.Info("Flushing pipe", "bus.cnt_written",idx)
				if err := f.Close(); err != nil {
					ll.Warn("Error closing fifo", "err", err)
				}
				if err := f.Open(); err != nil {
					ll.Warn("Error reopening fifo", "err", err)
				}
				flushed = true
				idx = 0
				mu.Unlock()
			case msg := <-msgChan:
				mu.Lock()

				data := data{
					Idx:     idx,
					Now:     time.Now().Format(time.DateTime),
					Subject: msg.Subject(),
					Data:    string(msg.Data()),
				}
				var buf bytes.Buffer
				if err := f.tmpl.Execute(&buf, data); err != nil {
					ll.Warn("Execute template", "err", err)
					msg.Nak()
					continue
				}
				if err := f.Write(buf.Bytes()); err != nil {
					ll.Warn("Cannot write fifo", "err", err)
					msg.Nak()
					mu.Unlock()
					continue
				}
				if err := msg.Ack(); err != nil {
					ll.Warn("Cannot ack message", "msg", msg)
					msg.Nak()
					mu.Unlock()
					continue
				}
				pl := ll
				if ll.Enabled(ctx, slog.LevelDebug) {
					pl = ll.With("bus.msg", msg)
				}
				pl.Info("Consumed message", "idx", idx)

				idx++
				last = time.Now()
				flushed = false
				mu.Unlock()
			}
		}
	}()
	return nil
}
