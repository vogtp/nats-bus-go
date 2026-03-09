package kv

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var kvAddTestCfgStoreCmd = &cobra.Command{
	Use:           "testconfig [name] <csv|json> <subject>",
	Aliases:       []string{"cfg", "tc", "testcfg"},
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE: func(cmd *cobra.Command, args []string) error {
		hostname, err := os.Hostname()
		if err != nil {
			return err
		}

		tmpl := `{ "time":"{{.Now}}", "id":{{.Idx}}, "subject":"{{.Subject}}", "data": {{.Data}} }`
		epType := "json"
		name := "default"
		subj := "oim.>"

		if len(args) > 0 {
			name = args[0]
		}
		if len(args) > 1 && strings.EqualFold(args[1], "csv") {
			epType = "csv"
			tmpl = `{{.Now}},{{.Idx}},{{.Subject}}`
		}
		if len(args) > 2 {
			subj = args[2]
		}

		fileName := fmt.Sprintf("%s.%s", name, epType)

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

		fmt.Printf("Generating testdata %s %s for %s\n", name, epType, hostname)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.name", endpoint.BaseConfigKey, hostname, name), name)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.type", endpoint.BaseConfigKey, hostname, name), epType)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.fileName", endpoint.BaseConfigKey, hostname, name), fileName)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.filePermission", endpoint.BaseConfigKey, hostname, name), "0666")
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.format", endpoint.BaseConfigKey, hostname, name), tmpl)
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.timeout", endpoint.BaseConfigKey, hostname, name), "500ms")
		kv.PutString(ctx, fmt.Sprintf("%s.%s.%s.subjects", endpoint.BaseConfigKey, hostname, name), subj)
		// kv.PutString(ctx, fmt.Sprintf("oim.config.%s.", hostname), "")
		return nil
	},
}
