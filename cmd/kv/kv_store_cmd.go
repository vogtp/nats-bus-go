package kv

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

func Get() *cobra.Command {
	kvStoreTestCmd.AddCommand(kvLsStoreCmd)
	kvStoreTestCmd.AddCommand(kvAddTestdataStoreCmd)
	kvStoreTestCmd.AddCommand(kvAddStoreCmd)
	kvStoreTestCmd.AddCommand(kvGetStoreCmd)
	kvStoreTestCmd.AddCommand(kvWatchStoreCmd)
	return kvStoreTestCmd
}

var kvStoreTestCmd = &cobra.Command{
	Use:           "kv",
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Usage()
	},
}

var kvLsStoreCmd = &cobra.Command{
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
var kvAddStoreCmd = &cobra.Command{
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

var kvGetStoreCmd = &cobra.Command{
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
		w, err := kv.Watch(ctx, args[0])
		if err != nil {
			return err
		}
		defer w.Stop()

		for v := range w.Updates() {

			if v == nil {
				// Watcher will send the latest value for each key and all future updates.
				// Watch will send a nil entry when it has received all initial values.
				return nil
			}
			fmt.Printf("%v: %q (%s)\n", v.Key(), v.Value(), v.Created().Format(time.DateTime))
		}
		// v, err := kv.Get(ctx, args[0])
		// if err != nil {
		// 	return err
		// }

		// fmt.Printf("%v: %s (%s)\n", v.Key(), v.Value(), v.Created().Format(time.DateTime))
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

var kvWatchStoreCmd = &cobra.Command{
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
			fmt.Printf("%v: %q (%s)\n", v.Key(), v.Value(), v.Created().Format(time.DateTime))
		}

		return nil
	},
}
