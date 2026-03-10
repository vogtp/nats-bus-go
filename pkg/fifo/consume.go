package fifo

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
)

func (f *File) Consume(ctx context.Context, b *bus.Bus) error {
	ll := f.sl.With("bus.subject", f.epc.Subjects)
	cons, err := b.GetConsumer(f.epc.Name, f.epc.Subjects)
	if err != nil {
		return fmt.Errorf("create bus consumer: %w", err)
	}
	ll.Info("Subscribe to bus")

	msgChan := make(chan jetstream.Msg, 1)
	errChan := make(chan error)
	go func() {
		_, err := cons.Consume(func(msg jetstream.Msg) {
			msgChan <- msg
		})
		errChan <- err
	}()
	err = <-errChan
	if err != nil {
		return fmt.Errorf("consuming bus: %w", err)
	}
	// _ = consCtx
	//defer consCtx.Stop()
	go func() {
		if err := f.Open(); err != nil {
			ll.Warn("Error reopening fifo", "err", err)
		}
		f.sl.Info("Starting flush timeout ticker", "timeout", f.epc.Timeout)
		timer := time.NewTicker(f.epc.Timeout - 10*time.Millisecond)
		idx := 0
		last := time.Now()
		flushed := true
		var mu sync.Mutex
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				if flushed || time.Since(last) < f.epc.Timeout {
					continue
				}
				if !mu.TryLock() {
					continue
				}
				ll.Info("Flushing pipe", "bus.cnt_written", idx)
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

				data := bus.Data{
					Idx:     idx,
					Now:     time.Now().Format(time.DateTime),
					Subject: msg.Subject(),
					Data:    string(msg.Data()),
				}
				var buf bytes.Buffer
				tmpl, err := f.tmpl()
				if err != nil {
					ll.Warn("Parse template", "err", err)
					msg.Nak()
					continue
				}
				if err := tmpl.Execute(&buf, data); err != nil {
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
				pl.Debug("Consumed message", "idx", idx)

				idx++
				last = time.Now()
				flushed = false
				mu.Unlock()
			}
		}
	}()
	return nil
}

func (f *File) tmpl() (*template.Template, error) {
	if f.cachedTmpl != nil && f.oldFormat == f.epc.Format {
		return f.cachedTmpl, nil
	}
	if !strings.HasSuffix(f.epc.Format, "\n") {
		f.epc.Format = fmt.Sprintf("%s\n", f.epc.Format)
	}
	tmpl, err := template.New(f.epc.Name).Parse(f.epc.Format)
	if err != nil {
		return nil, err
	}
	f.cachedTmpl = tmpl
	f.oldFormat = f.epc.Format
	return f.cachedTmpl, nil
}
