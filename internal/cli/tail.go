package cli

import (
	"encoding/csv"
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/output"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/spf13/cobra"
)

func newTailCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tail",
		Short: "Streaming and bounded follow commands",
	}
	cmd.AddCommand(newTailLogsCmd(factory))
	return cmd
}

func newTailLogsCmd(factory *Factory) *cobra.Command {
	var selector string
	var since string
	var delayFor string
	var limit int
	var maxPolls int

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Poll and stream logs as normalized events",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(selector) == "" {
				return clierror.NewValidation("missing --selector", "run `obs tail logs --help` to inspect the required flags")
			}

			sinceDuration := 5 * time.Minute
			if strings.TrimSpace(since) != "" {
				parsed, err := time.ParseDuration(since)
				if err != nil {
					return clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid --since value", "use a duration such as 5m or 1h", map[string]any{"value": since})
				}
				sinceDuration = parsed
			}

			delayDuration := 5 * time.Second
			if strings.TrimSpace(delayFor) != "" {
				parsed, err := time.ParseDuration(delayFor)
				if err != nil {
					return clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid --delay-for value", "use a duration such as 3s or 10s", map[string]any{"value": delayFor})
				}
				delayDuration = parsed
			}

			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()

			queryLimit := limit
			if queryLimit <= 0 {
				queryLimit = rt.Config.Loki.DefaultLimit
			}

			client, err := rt.BuildProvider()
			if err != nil {
				return err
			}

			request := provider.TailLogsRequest{
				Selector:  selector,
				Since:     sinceDuration,
				SinceText: sinceDuration.String(),
				DelayFor:  delayDuration,
				DelayText: delayDuration.String(),
				Limit:     queryLimit,
				MaxPolls:  maxPolls,
				Raw:       rt.Config.Raw,
				RequestID: rt.Config.RequestID,
			}

			if rt.Config.DryRun {
				preview, err := client.PreviewTailLogs(request)
				if err != nil {
					return err
				}
				return rt.Render(preview)
			}

			format := rt.Output("ndjson")
			events, errs := client.TailLogs(cmd.Context(), request)

			var tableWriter *tabwriter.Writer
			var csvWriter *csv.Writer
			if format == "table" {
				tableWriter = tabwriter.NewWriter(rt.Stdout, 0, 2, 2, ' ', 0)
				_, _ = fmt.Fprintln(tableWriter, "TIMESTAMP\tLABELS\tLINE")
			} else if format == "csv" {
				csvWriter = csv.NewWriter(rt.Stdout)
				if err := csvWriter.Write([]string{"timestamp", "labels", "line"}); err != nil {
					return err
				}
			}

			for {
				select {
				case err, ok := <-errs:
					if ok && err != nil {
						return err
					}
					if tableWriter != nil {
						return tableWriter.Flush()
					}
					if csvWriter != nil {
						csvWriter.Flush()
						return csvWriter.Error()
					}
					return nil
				case event, ok := <-events:
					if !ok {
						if tableWriter != nil {
							return tableWriter.Flush()
						}
						if csvWriter != nil {
							csvWriter.Flush()
							return csvWriter.Error()
						}
						return nil
					}

					switch format {
					case "table":
						_, _ = fmt.Fprintf(tableWriter, "%s\t%s\t%s\n", event.Timestamp.Format(time.RFC3339Nano), formatTailLabels(event.Labels), event.Line)
					case "csv":
						if err := csvWriter.Write([]string{event.Timestamp.Format(time.RFC3339Nano), formatTailLabels(event.Labels), event.Line}); err != nil {
							return err
						}
					default:
						if err := output.WriteNDJSONItem(rt.Stdout, event); err != nil {
							return err
						}
					}
				}
			}
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&selector, "selector", "", "LogQL selector or filtered query")
	flags.StringVar(&since, "since", "5m", "Initial lookback window")
	flags.StringVar(&delayFor, "delay-for", "5s", "Delay between polling rounds")
	flags.IntVar(&limit, "limit", 0, "Maximum number of log lines to fetch per poll")
	flags.IntVar(&maxPolls, "max-polls", 0, "Stop after N polling rounds instead of following forever")

	return cmd
}

func formatTailLabels(values map[string]string) string {
	parts := make([]string, 0, len(values))
	for key, value := range values {
		parts = append(parts, key+"="+value)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}
