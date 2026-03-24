package cli

import (
	"strings"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/validate"
	"github.com/spf13/cobra"
)

func newLabelsCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "labels",
		Short: "Label discovery commands",
	}
	cmd.AddCommand(newLabelsListCmd(factory))
	cmd.AddCommand(newLabelsValuesCmd(factory))
	return cmd
}

func newLabelsListCmd(factory *Factory) *cobra.Command {
	var since string
	var from string
	var to string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List label names",
		RunE: func(cmd *cobra.Command, _ []string) error {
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

			request := provider.ListLabelsRequest{Range: timeRange, RequestID: rt.Config.RequestID}
			if rt.Config.DryRun {
				preview, err := client.PreviewListLabels(request)
				if err != nil {
					return err
				}
				return rt.Render(preview)
			}

			result, err := client.ListLabels(cmd.Context(), request)
			if err != nil {
				return err
			}
			return rt.Render(result)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&since, "since", "", "Relative lookback window")
	flags.StringVar(&from, "from", "", "Start time in RFC3339 or Unix seconds")
	flags.StringVar(&to, "to", "", "End time in RFC3339 or Unix seconds")
	return cmd
}

func newLabelsValuesCmd(factory *Factory) *cobra.Command {
	var label string
	var since string
	var from string
	var to string

	cmd := &cobra.Command{
		Use:   "values",
		Short: "List values for a label",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(label) == "" {
				return clierror.NewValidation("missing --label", "run `obs labels values --help` to inspect the required flags")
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

			request := provider.ListLabelValuesRequest{Label: label, Range: timeRange, RequestID: rt.Config.RequestID}
			if rt.Config.DryRun {
				preview, err := client.PreviewListLabelValues(request)
				if err != nil {
					return err
				}
				return rt.Render(preview)
			}

			result, err := client.ListLabelValues(cmd.Context(), request)
			if err != nil {
				return err
			}
			return rt.Render(result)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&label, "label", "", "Label name to inspect")
	flags.StringVar(&since, "since", "", "Relative lookback window")
	flags.StringVar(&from, "from", "", "Start time in RFC3339 or Unix seconds")
	flags.StringVar(&to, "to", "", "End time in RFC3339 or Unix seconds")
	return cmd
}
