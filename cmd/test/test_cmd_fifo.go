package test

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/bus"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/endpoint"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/fifo"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/logger"
)

var fifoTestCmd = &cobra.Command{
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
		go func() {
			//FIXME hackish to exit while fifo.Write is active....
			<-ctx.Done()
			os.Exit(0)
		}()
		return fifoWrite(ctx, name, subj)
	},
}

func fifoWrite(ctx context.Context, name string, subj string) error {
	ll := logger.New()
	tmpl := `{ "time":"{{.Now}}", "id":{{.Idx}}, "subject":"{{.Subject}}", "data": {{.Data}} }
	`
	epCfg := endpoint.Config{
		Name:     name,
		FileName: name,
		FilePerm: 0666,
		Format:   tmpl,
		Timeout:  500 * time.Millisecond,
		Subjects: []string{subj},
	}
	fifo, err := fifo.Create(ll, epCfg)
	if err != nil {
		return fmt.Errorf("create fifo: %w", err)
	}
	defer fifo.Close()

	b, err := bus.New(ctx, ll)
	if err != nil {
		return err
	}

	if err := fifo.Consume(ctx, b); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}
