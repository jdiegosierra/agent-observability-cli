package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/output"
	"github.com/spf13/cobra"
)

func Execute(ctx context.Context, stdout, stderr io.Writer) int {
	factory := NewFactory(stdout, stderr)
	cmd := NewRootCmd(factory)
	if err := cmd.ExecuteContext(ctx); err != nil {
		_ = output.RenderError(stdout, err)
		if cliErr := clierror.As(err); cliErr != nil && cliErr.Hint != "" {
			_, _ = fmt.Fprintln(stderr, cliErr.Hint)
		}
		return clierror.ExitCode(err)
	}

	return 0
}

func NewRootCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "obs",
		Short:         "Observability CLI built for humans and AI agents.",
		Long:          "obs is a machine-first observability CLI for querying infrastructure context without saturating agent memory.",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	cmd.SetOut(factory.stdout)
	cmd.SetErr(factory.stderr)
	cmd.CompletionOptions.DisableDefaultCmd = true
	factory.BindPersistentFlags(cmd)

	cmd.AddCommand(newQueryCmd(factory))
	cmd.AddCommand(newTailCmd(factory))
	cmd.AddCommand(newLabelsCmd(factory))
	cmd.AddCommand(newSeriesCmd(factory))
	cmd.AddCommand(newSchemaCmd(factory))
	cmd.AddCommand(newDoctorCmd(factory))
	cmd.AddCommand(newProfileCmd(factory))
	cmd.AddCommand(newLokiCmd(factory))
	cmd.AddCommand(newVersionCmd(factory))

	return cmd
}
