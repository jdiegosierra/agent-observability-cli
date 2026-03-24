package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/schema"
	"github.com/jdiegosierra/agent-observability-cli/internal/version"
	"gopkg.in/yaml.v3"
)

func Render(out io.Writer, format string, value any) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "json":
		return renderJSON(out, value)
	case "yaml":
		return renderYAML(out, value)
	case "table":
		return renderTable(out, value)
	case "csv":
		return renderCSV(out, value)
	case "ndjson":
		return renderNDJSON(out, value)
	default:
		return clierror.NewValidation("unsupported output format", "use one of: json, ndjson, yaml, table, csv")
	}
}

func RenderError(out io.Writer, err error) error {
	return renderJSON(out, clierror.EnvelopeFor(err))
}

func WriteNDJSONItem(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func renderJSON(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func renderNDJSON(out io.Writer, value any) error {
	switch typed := value.(type) {
	case []provider.TailEvent:
		for _, item := range typed {
			if err := WriteNDJSONItem(out, item); err != nil {
				return err
			}
		}
		return nil
	default:
		return WriteNDJSONItem(out, value)
	}
}

func renderYAML(out io.Writer, value any) error {
	data, err := yaml.Marshal(value)
	if err != nil {
		return clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to render YAML output", "switch to --output json to bypass YAML serialization", nil)
	}
	_, err = out.Write(data)
	if err == nil {
		_, err = fmt.Fprintln(out)
	}
	return err
}

func renderCSV(out io.Writer, value any) error {
	writer := csv.NewWriter(out)

	write := func(record []string) error {
		if err := writer.Write(record); err != nil {
			return clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to write CSV output", "switch to --output json if the sink does not support CSV", nil)
		}
		return nil
	}

	switch typed := value.(type) {
	case provider.QueryLogsResult:
		if err := write([]string{"timestamp", "labels", "line"}); err != nil {
			return err
		}
		for _, stream := range typed.Streams {
			labels := formatLabels(stream.Labels)
			for _, entry := range stream.Entries {
				if err := write([]string{entry.Timestamp.Format(timeLayout), labels, entry.Line}); err != nil {
					return err
				}
			}
		}
	case provider.LabelsResult:
		if err := write([]string{"label"}); err != nil {
			return err
		}
		for _, label := range typed.Labels {
			if err := write([]string{label}); err != nil {
				return err
			}
		}
	case provider.LabelValuesResult:
		if err := write([]string{"value"}); err != nil {
			return err
		}
		for _, value := range typed.Values {
			if err := write([]string{value}); err != nil {
				return err
			}
		}
	case provider.SeriesResult:
		if err := write([]string{"series"}); err != nil {
			return err
		}
		for _, series := range typed.Series {
			if err := write([]string{formatLabels(series)}); err != nil {
				return err
			}
		}
	case []config.ProfileSummary:
		if err := write([]string{"name", "provider", "url", "auth_mode", "is_default"}); err != nil {
			return err
		}
		for _, item := range typed {
			if err := write([]string{item.Name, item.Provider, item.URL, item.AuthMode, fmt.Sprintf("%t", item.IsDefault)}); err != nil {
				return err
			}
		}
	case []provider.TailEvent:
		if err := write([]string{"timestamp", "labels", "line"}); err != nil {
			return err
		}
		for _, item := range typed {
			if err := write([]string{item.Timestamp.Format(timeLayout), formatLabels(item.Labels), item.Line}); err != nil {
				return err
			}
		}
	default:
		return clierror.NewCapability("CSV output is not supported for this response shape", "switch to --output json or --output table")
	}

	writer.Flush()
	return writer.Error()
}

func renderTable(out io.Writer, value any) error {
	w := tabwriter.NewWriter(out, 0, 2, 2, ' ', 0)

	switch typed := value.(type) {
	case provider.Preview:
		_, _ = fmt.Fprintln(w, "FIELD\tVALUE")
		_, _ = fmt.Fprintf(w, "provider\t%s\n", typed.Provider)
		_, _ = fmt.Fprintf(w, "operation\t%s\n", typed.Operation)
		_, _ = fmt.Fprintf(w, "method\t%s\n", typed.Method)
		_, _ = fmt.Fprintf(w, "url\t%s\n", typed.URL)
		if len(typed.Query) > 0 {
			_, _ = fmt.Fprintf(w, "query\t%s\n", formatLabels(typed.Query))
		}
		if len(typed.Headers) > 0 {
			_, _ = fmt.Fprintf(w, "headers\t%s\n", formatLabels(typed.Headers))
		}
	case provider.QueryLogsResult:
		_, _ = fmt.Fprintln(w, "TIMESTAMP\tLABELS\tLINE")
		for _, stream := range typed.Streams {
			labels := formatLabels(stream.Labels)
			for _, entry := range stream.Entries {
				_, _ = fmt.Fprintf(w, "%s\t%s\t%s\n", entry.Timestamp.Format(timeLayout), labels, entry.Line)
			}
		}
	case provider.LabelsResult:
		_, _ = fmt.Fprintln(w, "LABEL")
		for _, label := range typed.Labels {
			_, _ = fmt.Fprintln(w, label)
		}
	case provider.LabelValuesResult:
		_, _ = fmt.Fprintln(w, "VALUE")
		for _, value := range typed.Values {
			_, _ = fmt.Fprintln(w, value)
		}
	case provider.SeriesResult:
		_, _ = fmt.Fprintln(w, "SERIES")
		for _, item := range typed.Series {
			_, _ = fmt.Fprintln(w, formatLabels(item))
		}
	case provider.DoctorReport:
		_, _ = fmt.Fprintln(w, "CHECK\tSTATUS\tMESSAGE")
		for _, check := range typed.Checks {
			_, _ = fmt.Fprintf(w, "%s\t%s\t%s\n", check.Name, check.Status, check.Message)
		}
	case []config.ProfileSummary:
		_, _ = fmt.Fprintln(w, "NAME\tPROVIDER\tURL\tAUTH\tDEFAULT")
		for _, profile := range typed {
			_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%t\n", profile.Name, profile.Provider, profile.URL, profile.AuthMode, profile.IsDefault)
		}
	case config.ProfileDetails:
		_, _ = fmt.Fprintln(w, "FIELD\tVALUE")
		_, _ = fmt.Fprintf(w, "name\t%s\n", typed.Name)
		_, _ = fmt.Fprintf(w, "provider\t%s\n", typed.Profile.Provider)
		_, _ = fmt.Fprintf(w, "output\t%s\n", typed.Profile.Output)
		_, _ = fmt.Fprintf(w, "loki.url\t%s\n", typed.Profile.Loki.URL)
		_, _ = fmt.Fprintf(w, "loki.auth_mode\t%s\n", typed.Profile.Loki.AuthMode)
	case schema.Catalog:
		_, _ = fmt.Fprintln(w, "COMMAND\tHELPER\tSHORT")
		for _, command := range typed.Commands {
			_, _ = fmt.Fprintf(w, "%s\t%t\t%s\n", command.ID, command.Helper, command.Short)
		}
	case schema.CommandSchema:
		_, _ = fmt.Fprintln(w, "FIELD\tVALUE")
		_, _ = fmt.Fprintf(w, "id\t%s\n", typed.ID)
		_, _ = fmt.Fprintf(w, "use\t%s\n", typed.Use)
		_, _ = fmt.Fprintf(w, "short\t%s\n", typed.Short)
	case schema.ProviderSchema:
		_, _ = fmt.Fprintln(w, "FIELD\tVALUE")
		_, _ = fmt.Fprintf(w, "name\t%s\n", typed.Name)
		_, _ = fmt.Fprintf(w, "description\t%s\n", typed.Description)
		_, _ = fmt.Fprintf(w, "outputs\t%s\n", strings.Join(typed.Capabilities.SupportedOutputs, ", "))
	case version.Info:
		_, _ = fmt.Fprintln(w, "FIELD\tVALUE")
		_, _ = fmt.Fprintf(w, "name\t%s\n", typed.Name)
		_, _ = fmt.Fprintf(w, "version\t%s\n", typed.Version)
		_, _ = fmt.Fprintf(w, "commit\t%s\n", typed.Commit)
		_, _ = fmt.Fprintf(w, "date\t%s\n", typed.Date)
	default:
		return renderJSON(out, value)
	}

	return w.Flush()
}

func formatLabels(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", key, values[key]))
	}
	return strings.Join(parts, ",")
}

const timeLayout = "2006-01-02T15:04:05.000000000Z07:00"
