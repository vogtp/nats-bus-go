package endpoint

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go/jetstream"
)

var (
	BaseConfigKey = "oim.config"
)

func List(ctx context.Context, sl *slog.Logger, kv jetstream.KeyValue, hostname string) ([]Connector, error) {
	filter := fmt.Sprintf("%s.%s.*.name", BaseConfigKey, hostname)
	keys, err := kv.ListKeysFiltered(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("search configs: %w", err)
	}
	ret := make([]Connector, 0, 3)
	for k := range keys.Keys() {
		kve, err := kv.Get(ctx, k)
		if err != nil {
			sl.Error("Cannot query endpoint config name", "kv.key", k)
			continue
		}
		f := fmt.Sprintf("%s.%s.%s.*", BaseConfigKey, hostname, string(kve.Value()))
		el := sl.With("endoint.filter", f)
		ep := Connector{
			ctx:    ctx,
			sl:     el,
			kv:     kv,
			filter: f,
		}
		if err := ep.start(); err != nil {
			el.Error("Cannot start endpoint config watcher")
			continue
		}
		ret = append(ret, ep)
	}
	return ret, nil
}
