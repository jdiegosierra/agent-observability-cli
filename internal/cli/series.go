package cli

import (
	"strings"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/validate"
	"github.com/spf13/cobra"
)

func newSeriesCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "series",
		Short: "Series discovery commands",
	}
	cmd.AddCommand(newSeriesListCmd(factory))
	return cmd
}

func newSeriesListCmd(factory *Factory) *cobra.Command {
	var match string
	var since string
	var from string
	var to string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List series matching a selector",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(match) == "" {
				return clierror.NewValidation("missing --match", "run `obs series list --help` to inspect the required flags")
			}

			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()

			timeRange, err := validate.ParseTimeRange(since, from, to, rt.Config.Loki.DefaultSinceIn)
			if err != nil {
				return err
			}

			client, err := rt.BuildProvider()
			if err != nil {
				return err
			}

			request := provider.ListSeriesRequest{Match: match, Range: timeRange, RequestID: rt.Config.RequestID}
			if rt.Config.DryRun {
				preview, err := client.PreviewListSeries(request)
				if err != nil {
					return err
				}
				return rt.Render(preview)
			}

			result, err := client.ListSeries(cmd.Context(), request)
			if err != nil {
				return err
			}
			return rt.Render(result)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&match, "match", "", "LogQL selector used with the Loki series API")
	flags.StringVar(&since, "since", "", "Relative lookback window")
	flags.StringVar(&from, "from", "", "Start time in RFC3339 or Unix seconds")
	flags.StringVar(&to, "to", "", "End time in RFC3339 or Unix seconds")
	return cmd
}
