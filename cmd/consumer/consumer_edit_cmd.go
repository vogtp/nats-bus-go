package consumer

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var consumerEditCmd = &cobra.Command{
	Use:     "edit",
	Short:   "Edit OIM Bus System Consumer Endpoint",
	Aliases: []string{"e", "vi"},
	RunE:    consumerEdit,
}

func consumerEdit(cmd *cobra.Command, args []string) error {
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	ll := logger.New().With("host", hostname)
	b, err := bus.New(ctx, ll)
	if err != nil {
		return err
	}
	defer b.Close()

	kv, err := b.KV()
	if err != nil {
		return err
	}

	if err := chooseEndpoint(ctx, ll, kv, hostname); err != nil {
		return err
	}

	return nil
}

var done = "done"

func chooseEndpoint(ctx context.Context, ll *slog.Logger, kv jetstream.KeyValue, hostname string) error {
	eps, err := endpoint.List(ctx, ll, kv, hostname)
	if err != nil {
		return err
	}
	fmt.Println("Configured endpoints:")
	endpoints := make([]string, len(eps))
	for i, ep := range eps {
		endpoints[i] = ep.Name
	}
	slices.SortFunc(eps, func(a, b endpoint.Config) int { return strings.Compare(a.Name, b.Name) })
	prompt := promptui.Select{
		Label: "Select Endpoint",
		Items: eps,
	}

	i, _, err := prompt.Run()
	if err != nil {
		return err
	}
	if err := chooseConfig(ctx, kv, eps[i].Filter()); err != nil {
		return err
	}
	return nil
}

type configDisp struct {
	key string
	val string
}

func (c configDisp) String() string {
	if len(c.val) < 1 {
		return c.key
	}
	return fmt.Sprintf("%s: %.60s", c.key, c.val)
}

func chooseConfig(ctx context.Context, kv jetstream.KeyValue, filter string) error {

	for {
		keys, err := kv.ListKeysFiltered(ctx, filter)
		if err != nil {
			return err
		}
		ks := make([]configDisp, 0, 10)

		for k := range keys.Keys() {
			if strings.HasSuffix(k, endpoint.NameConfigKey) {
				continue
			}
			val, err := kv.Get(ctx, k)
			if err != nil {
				return err
			}
			ks = append(ks, configDisp{key: k, val: string(val.Value())})
		}

		slices.SortFunc(ks, func(a, b configDisp) int { return strings.Compare(a.key, b.key) })

		ks = append(ks, configDisp{key: done})
		prompt := promptui.Select{
			Label: "Select Config",
			Items: ks,
		}
		i, _, err := prompt.Run()
		if err != nil {
			return err
		}
		if ks[i].key == done {
			return nil
		}
		if err := editConfig(ctx, kv, ks[i].key, ks[i].val); err != nil {
			return err
		}
	}

}

func editConfig(ctx context.Context, kv jetstream.KeyValue, key, val string) error {

	promptVal := promptui.Prompt{
		Label:   key,
		Default: val,
		// Validate: validate,
	}

	if strings.HasSuffix(key, endpoint.TimeoutConfigKey) {
		promptVal.Validate = func(s string) error {
			_, err := time.ParseDuration(s)
			return err
		}
	} else if strings.HasSuffix(key, endpoint.FormatConfigKey) {
		//print the current version first
		fmt.Println(val)
		var buf bytes.Buffer
		promptVal.Validate = func(s string) error {
			tmpl, err := template.New("editor").Parse(s)
			if err != nil {
				return err
			}
			data := bus.Data{}
			return tmpl.Execute(&buf, data)
		}
	}

	newVal, err := promptVal.Run()
	if err != nil {
		return err
	}
	if strings.HasSuffix(key, endpoint.FormatConfigKey) && !strings.HasSuffix(newVal, "\n") {
		newVal = fmt.Sprintf("%s\n", newVal)
	}
	if _, err := kv.PutString(ctx, key, newVal); err != nil {
		return err
	}
	return nil
}
