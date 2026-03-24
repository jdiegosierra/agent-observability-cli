package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/validate"
	"github.com/spf13/cobra"
)

func newLokiCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "loki",
		Short: "Loki-specific helper commands",
	}
	cmd.AddCommand(newLokiRecentErrorsCmd(factory))
	cmd.AddCommand(newLokiIncidentWindowCmd(factory))
	return cmd
}

func newLokiRecentErrorsCmd(factory *Factory) *cobra.Command {
	var selector string
	var match string
	var since string
	var limit int

	cmd := &cobra.Command{
		Use:   "+recent-errors",
		Short: "Fetch recent error logs with sane defaults",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(selector) == "" {
				return clierror.NewValidation("missing --selector", "run `obs loki +recent-errors --help` to inspect the required flags")
			}

			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()

			query := selector + " |= " + strconv.Quote(match)
			timeRange, err := validate.ParseTimeRange(since, "", "", 15*time.Minute)
			if err != nil {
				return err
			}

			client, err := rt.BuildProvider()
			if err != nil {
				return err
			}

			request := provider.QueryLogsRequest{
				Selector:  query,
				Range:     timeRange,
				Limit:     pickLimit(limit, rt.Config.Loki.DefaultLimit),
				Direction: "backward",
				Raw:       rt.Config.Raw,
				RequestID: rt.Config.RequestID,
			}

			if rt.Config.DryRun {
				preview, err := client.PreviewQueryLogs(request)
				if err != nil {
					return err
				}
				preview.Notes = append(preview.Notes, "helper: loki.+recent-errors")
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
	flags.StringVar(&selector, "selector", "", "Base LogQL selector")
	flags.StringVar(&match, "match", "error", "String filter appended to the selector")
	flags.StringVar(&since, "since", "15m", "Relative lookback window")
	flags.IntVar(&limit, "limit", 100, "Maximum number of log lines to request")
	return cmd
}

func newLokiIncidentWindowCmd(factory *Factory) *cobra.Command {
	var selector string
	var at string
	var before string
	var after string
	var limit int
	var direction string

	cmd := &cobra.Command{
		Use:   "+incident-window",
		Short: "Fetch logs around a timestamp",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(selector) == "" {
				return clierror.NewValidation("missing --selector", "run `obs loki +incident-window --help` to inspect the required flags")
			}
			if strings.TrimSpace(at) == "" {
				return clierror.NewValidation("missing --at", "provide the target timestamp in RFC3339 or Unix seconds")
			}
			if err := validate.Direction(direction); err != nil {
				return err
			}

			center, err := validate.ParseTimeValue(at)
			if err != nil {
				return err
			}
			beforeDuration, err := time.ParseDuration(before)
			if err != nil {
				return clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid --before value", "use a duration such as 5m or 30m", map[string]any{"value": before})
			}
			afterDuration, err := time.ParseDuration(after)
			if err != nil {
				return clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid --after value", "use a duration such as 5m or 30m", map[string]any{"value": after})
			}

			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()

			client, err := rt.BuildProvider()
			if err != nil {
				return err
			}

			request := provider.QueryLogsRequest{
				Selector: selector,
				Range: provider.TimeRange{
					From: center.Add(-beforeDuration),
					To:   center.Add(afterDuration),
				},
				Limit:     pickLimit(limit, rt.Config.Loki.DefaultLimit),
				Direction: direction,
				Raw:       rt.Config.Raw,
				RequestID: rt.Config.RequestID,
			}

			if rt.Config.DryRun {
				preview, err := client.PreviewQueryLogs(request)
				if err != nil {
					return err
				}
				preview.Notes = append(preview.Notes, fmt.Sprintf("helper: loki.+incident-window around %s", center.Format(time.RFC3339Nano)))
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
	flags.StringVar(&selector, "selector", "", "Base LogQL selector")
	flags.StringVar(&at, "at", "", "Target timestamp in RFC3339 or Unix seconds")
	flags.StringVar(&before, "before", "10m", "Lookback duration before the target timestamp")
	flags.StringVar(&after, "after", "10m", "Lookahead duration after the target timestamp")
	flags.IntVar(&limit, "limit", 200, "Maximum number of log lines to request")
	flags.StringVar(&direction, "direction", "forward", "Direction: forward or backward")
	return cmd
}

func pickLimit(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}
