package cli

import (
	"github.com/jdiegosierra/agent-observability-cli/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCmd(factory *Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show build metadata",
		RunE: func(cmd *cobra.Command, _ []string) error {
			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(version.Get())
		},
	}
}
