package endpoint

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/spf13/viper"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
)

var (
	NameConfigKey           = "name"
	TypeConfigKey           = "type"
	FileNameConfigKey       = "fileName"
	FilePermissionConfigKey = "filePermission"
	FormatConfigKey         = "format"
	TimeoutConfigKey        = "timeout"
	SubjectsConfigKey       = "subjects"
)

type Connector struct {
	ctx    context.Context
	sl     *slog.Logger
	kv     jetstream.KeyValue
	filter string

	Name         string
	EndpointType string
	FileName     string
	FilePerm     uint32
	Format       string
	Timeout      time.Duration
	Subjects     []string
}

func (e Connector) String() string {
	return fmt.Sprintf("%s (Type: %s; File: %s (%o); Timeout: %s; Subjects: %v)", e.Name, e.EndpointType, e.FileName, e.FilePerm, e.Timeout, e.Subjects)
}

func (e Connector) Filter() string {
	return e.filter
}

func (e Connector) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("name", e.Name),
		slog.String("type", e.EndpointType),
		slog.Group("file",
			slog.String("name", e.FileName),
			slog.String("permission", fmt.Sprintf("%o", e.FilePerm)),
		),
		slog.Any("subjects", e.Subjects),
		slog.Duration("timeout", e.Timeout),
		slog.String("template", e.Format),
	)
}

func (e *Connector) start() error {
	w, err := e.kv.Watch(e.ctx, e.filter)
	if err != nil {
		return err
	}
	defer w.Stop()
	wait := make(chan bool)
	go func() {
		for v := range w.Updates() {
			if v == nil {
				// Watcher will send the latest value for each key and all future updates.
				// Watch will send a nil entry when it has received all initial values.
				wait <- false
				continue
			}
			e.parseConfigKey(v)
		}
	}()
	<-wait
	return nil
}

func (e *Connector) parseConfigKey(v jetstream.KeyValueEntry) {
	//fmt.Printf("%v: %s (%s)\n", v.Key(), v.Value(), v.Created().Format(time.DateTime))
	if strings.HasSuffix(v.Key(), NameConfigKey) {
		e.Name = string(v.Value())
		e.sl = e.sl.With("endpoint.name", e.Name)
	} else if strings.HasSuffix(v.Key(), TypeConfigKey) {
		e.EndpointType = string(v.Value())
		e.sl = e.sl.With("endpoint.type", e.EndpointType)
	} else if strings.HasSuffix(v.Key(), FileNameConfigKey) {
		e.FileName = string(v.Value())
	} else if strings.HasSuffix(v.Key(), FormatConfigKey) {
		e.Format = string(v.Value())
	} else if strings.HasSuffix(v.Key(), TimeoutConfigKey) {
		s := string(v.Value())
		d, err := time.ParseDuration(s)
		if err != nil {
			e.sl.Warn("Cannot parse timeout duration", "value", s, "err", err)
			d = viper.GetDuration(cfg.NatsStreamTimeout)
		}
		e.Timeout = d
	} else if strings.HasSuffix(v.Key(), SubjectsConfigKey) {
		e.Subjects = strings.Split(string(v.Value()), ",")
		for i, s := range e.Subjects {
			e.Subjects[i] = strings.TrimSpace(s)
		}
	} else if strings.HasSuffix(v.Key(), FilePermissionConfigKey) {
		s := string(v.Value())
		p, err := strconv.ParseInt(s, 8, 0)
		if err != nil {
			e.sl.Warn("Cannot parse file permisson", "value", s, "err", err)
			p = 0660
		}
		e.FilePerm = uint32(p)
	} else {
		e.sl.Warn("Unkown config", "key", v.Key(), "value", string(v.Value()))
	}
}
