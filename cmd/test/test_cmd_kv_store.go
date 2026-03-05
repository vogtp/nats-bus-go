package test

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

func getKvStoreTestCmd() *cobra.Command {
	kvStoreTestCmd.AddCommand(kvLsStoreTestCmd)
	kvStoreTestCmd.AddCommand(kvAddTestdataStoreTestCmd)
	kvStoreTestCmd.AddCommand(kvAddStoreTestCmd)
	kvStoreTestCmd.AddCommand(kvGetStoreTestCmd)
	kvStoreTestCmd.AddCommand(kvWatchStoreTestCmd)
	return kvStoreTestCmd
}

var kvStoreTestCmd = &cobra.Command{
	Use:           "kv",
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Usage()
	},
}

var kvLsStoreTestCmd = &cobra.Command{
	Use:           "ls",
	Aliases:       []string{"list"},
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		sl := logger.New()
		b, err := bus.New(ctx, sl)
		if err != nil {
			return err
		}
		defer b.Close()

		kv, err := b.KV()
		if err != nil {
			return err
		}
		keys, err := kv.ListKeysFiltered(ctx, args...)
		if err != nil {
			return err
		}

		for k := range keys.Keys() {
			fmt.Println(k)
		}

		return nil
	},
}
var kvAddStoreTestCmd = &cobra.Command{
	Use:           "add <key> <value>",
	Aliases:       []string{"a", "s"},
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 2 {
			return cmd.Usage()
		}
		ctx := cmd.Context()
		sl := logger.New()
		b, err := bus.New(ctx, sl)
		if err != nil {
			return err
		}
		defer b.Close()

		kv, err := b.KV()
		if err != nil {
			return err
		}
		fmt.Printf("Add: %v (%v)\n", args, len(args))
		_, err = kv.Put(ctx, args[0], []byte(args[1]))

		return err
	},
}

var kvGetStoreTestCmd = &cobra.Command{
	Use:           "get <key>",
	Aliases:       []string{"g"},
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 1 {
			return cmd.Usage()
		}
		ctx := cmd.Context()
		sl := logger.New()
		b, err := bus.New(ctx, sl)
		if err != nil {
			return err
		}
		defer b.Close()

		kv, err := b.KV()
		if err != nil {
			return err
		}

		v, err := kv.Get(ctx, args[0])
		if err != nil {
			return err
		}

		fmt.Printf("%v: %s (%s)\n", v.Key(), v.Value(), v.Created().Format(time.DateTime))
		// for r := range v.Revision() {
		// 	rv, err := kv.GetRevision(ctx, args[0], r)
		// 	if err != nil {
		// 		fmt.Printf("  %v: %s\n", r, err)
		// 		continue
		// 	}
		// 	fmt.Printf("  %v: %s (%s)\n", r, rv.Value(), rv.Created().Format(time.DateTime))
		// }
		return nil
	},
}

var kvWatchStoreTestCmd = &cobra.Command{
	Use:           "watch <key>",
	Aliases:       []string{"w"},
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 1 {
			return cmd.Usage()
		}
		ctx := cmd.Context()
		sl := logger.New()
		b, err := bus.New(ctx, sl)
		if err != nil {
			return err
		}
		defer b.Close()

		kv, err := b.KV()
		if err != nil {
			return err
		}

		w, err := kv.Watch(ctx, args[0])
		if err != nil {
			return err
		}
		defer w.Stop()

		for v := range w.Updates() {

			if v == nil {
				// Watcher will send the latest value for each key and all future updates.
				// Watch will send a nil entry when it has received all initial values.
				continue
			}
			fmt.Printf("%v: %s (%s)\n", v.Key(), v.Value(), v.Created().Format(time.DateTime))
		}

		return nil
	},
}

var kvAddTestdataStoreTestCmd = &cobra.Command{
	Use:           "testdata [name]",
	Aliases:       []string{"t", "td"},
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		hostname, err := os.Hostname()
		if err != nil {
			return err
		}

		name := "default"
		if len(args) > 0 {
			name = args[0]
		}

		ctx := cmd.Context()
		sl := logger.New()
		b, err := bus.New(ctx, sl)
		if err != nil {
			return err
		}
		defer b.Close()

		kv, err := b.KV()
		if err != nil {
			return err
		}

		tmpl := `{ "time":"{{.Now}}", "id":{{.Idx}}, "subject":"{{.Subject}}", "data": {{.Data}} }
	`

		fmt.Printf("Generating testdata for %s\n", hostname)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.name", endpoint.BaseConfigKey, hostname, name), name)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.type", endpoint.BaseConfigKey, hostname, name), "fifo")
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.fileName", endpoint.BaseConfigKey, hostname, name), fmt.Sprintf("%s.fifo", name))
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.filePermission", endpoint.BaseConfigKey, hostname, name), "0666")
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.format", endpoint.BaseConfigKey, hostname, name), tmpl)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.timeout", endpoint.BaseConfigKey, hostname, name), "500ms")
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.subjects", endpoint.BaseConfigKey, hostname, name), "oim.>")
		// kv.PutString(ctx, fmt.Sprintf("oim.config.%s.", hostname), "")
		return nil
	},
}
