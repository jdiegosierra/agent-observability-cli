package cli

import (
	"strings"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/validate"
	"github.com/spf13/cobra"
)

func newQueryCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query",
		Short: "Primitive query commands",
	}
	cmd.AddCommand(newQueryLogsCmd(factory))
	return cmd
}

func newQueryLogsCmd(factory *Factory) *cobra.Command {
	var selector string
	var since string
	var from string
	var to string
	var direction string
	var limit int

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Run a Loki range log query",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(selector) == "" {
				return clierror.NewValidation("missing --selector", "run `obs query logs --help` to inspect the required flags")
			}
			if err := validate.Direction(direction); err != nil {
				return err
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

			queryLimit := limit
			if queryLimit <= 0 {
				queryLimit = rt.Config.Loki.DefaultLimit
			}

			client, err := rt.BuildProvider()
			if err != nil {
				return err
			}

			request := provider.QueryLogsRequest{
				Selector:  selector,
				Range:     timeRange,
				Limit:     queryLimit,
				Direction: direction,
				Raw:       rt.Config.Raw,
				RequestID: rt.Config.RequestID,
			}

			if rt.Config.DryRun {
				preview, err := client.PreviewQueryLogs(request)
				if err != nil {
					return err
				}
				return rt.Render(preview)
			}

			result, err := client.QueryLogs(cmd.Context(), request)
			if err != nil {
				return err
			}
			return rt.Render(result)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&selector, "selector", "", "LogQL selector or filtered query")
	flags.StringVar(&since, "since", "", "Relative lookback window (example: 15m, 1h)")
	flags.StringVar(&from, "from", "", "Start time in RFC3339 or Unix seconds")
	flags.StringVar(&to, "to", "", "End time in RFC3339 or Unix seconds")
	flags.StringVar(&direction, "direction", "backward", "Direction: forward or backward")
	flags.IntVar(&limit, "limit", 0, "Maximum number of log lines to request")

	return cmd
}
