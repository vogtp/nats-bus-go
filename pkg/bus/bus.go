package bus

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/spf13/viper"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
)

var (
	week = time.Hour * 24 * 7
)

type Bus struct {
	sl  *slog.Logger
	ctx context.Context

	Conn      *nats.Conn
	jetstream jetstream.JetStream
}

func New(ctx context.Context, sl *slog.Logger) (*Bus, error) {
	natsURL := viper.GetString(cfg.NatsURL)
	conn, err := nats.Connect(natsURL)
	if err != nil {
		return nil, fmt.Errorf("connect to nats: %w", err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		return nil, fmt.Errorf("connect to nats jetstream: %w", err)
	}
	b := &Bus{
		ctx:       ctx,
		sl:        sl.With("nats.url", natsURL),
		Conn:      conn,
		jetstream: js,
	}
	return b, nil
}

func (b *Bus) Close() error {
	if b.Conn != nil {
		b.Conn.Drain()
	}
	return nil
}

func (b *Bus) GetConsumer(name string, filterSubjects []string) (jetstream.Consumer, error) {
	stream, err := b.getStream()
	if err != nil {
		return nil, err
	}
	return stream.CreateOrUpdateConsumer(b.ctx, jetstream.ConsumerConfig{
		Name:           name,
		Durable:        name,
		FilterSubjects: filterSubjects,
		AckWait:        time.Second, // week,
		MaxAckPending:  1,
	})
}

func (b *Bus) Publish(subj string, data []byte) error {
	_, err := b.getStream()
	if err != nil {
		return err
	}
	_, err = b.jetstream.Publish(b.ctx, subj, data)
	return err
}

func (b *Bus) KV() (jetstream.KeyValue, error) {
	return b.jetstream.CreateOrUpdateKeyValue(b.ctx, jetstream.KeyValueConfig{
		Bucket:      viper.GetString(cfg.JetstreamKvName),
		Compression: true,
		// History: 16,
	})
}

func (b *Bus) getStream() (jetstream.Stream, error) {
	jsCfg := jetstream.StreamConfig{
		Name:     viper.GetString(cfg.JetstreamName),
		Subjects: viper.GetStringSlice(cfg.JetstreamSubjects),
		// Storage:  jetstream.MemoryStorage, //FIXME memory storage only for testing
	}
	s, err := b.jetstream.CreateOrUpdateStream(b.ctx, jsCfg)
	if err != nil {
		return nil, err
	}

	return s, nil
}
