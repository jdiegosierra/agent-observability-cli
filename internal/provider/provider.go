package provider

import (
	"context"
	"time"
)

type Provider interface {
	Name() string
	Capabilities(context.Context) Capabilities
	QueryLogs(context.Context, QueryLogsRequest) (QueryLogsResult, error)
	PreviewQueryLogs(QueryLogsRequest) (Preview, error)
	TailLogs(context.Context, TailLogsRequest) (<-chan TailEvent, <-chan error)
	PreviewTailLogs(TailLogsRequest) (Preview, error)
	ListLabels(context.Context, ListLabelsRequest) (LabelsResult, error)
	PreviewListLabels(ListLabelsRequest) (Preview, error)
	ListLabelValues(context.Context, ListLabelValuesRequest) (LabelValuesResult, error)
	PreviewListLabelValues(ListLabelValuesRequest) (Preview, error)
	ListSeries(context.Context, ListSeriesRequest) (SeriesResult, error)
	PreviewListSeries(ListSeriesRequest) (Preview, error)
	Doctor(context.Context) ([]DoctorCheck, error)
	PreviewDoctor() (Preview, error)
}

type Capabilities struct {
	Provider            string   `json:"provider" yaml:"provider"`
	Description         string   `json:"description" yaml:"description"`
	AuthModes           []string `json:"auth_modes" yaml:"auth_modes"`
	SupportedOutputs    []string `json:"supported_outputs" yaml:"supported_outputs"`
	DefaultOutput       string   `json:"default_output" yaml:"default_output"`
	DefaultStreamOutput string   `json:"default_stream_output" yaml:"default_stream_output"`
	SupportsTail        bool     `json:"supports_tail" yaml:"supports_tail"`
	SupportsRaw         bool     `json:"supports_raw" yaml:"supports_raw"`
	SupportsHelpers     bool     `json:"supports_helpers" yaml:"supports_helpers"`
	SupportsTenants     bool     `json:"supports_tenants" yaml:"supports_tenants"`
	SupportsDirection   bool     `json:"supports_direction" yaml:"supports_direction"`
	SupportsLimit       bool     `json:"supports_limit" yaml:"supports_limit"`
	SupportsDryRun      bool     `json:"supports_dry_run" yaml:"supports_dry_run"`
}

type TimeRange struct {
	From time.Time `json:"from" yaml:"from"`
	To   time.Time `json:"to" yaml:"to"`
}

type QueryLogsRequest struct {
	Selector  string    `json:"selector" yaml:"selector"`
	Range     TimeRange `json:"range" yaml:"range"`
	Limit     int       `json:"limit" yaml:"limit"`
	Direction string    `json:"direction" yaml:"direction"`
	Raw       bool      `json:"raw" yaml:"raw"`
	RequestID string    `json:"request_id,omitempty" yaml:"request_id,omitempty"`
}

type TailLogsRequest struct {
	Selector  string        `json:"selector" yaml:"selector"`
	Since     time.Duration `json:"-" yaml:"-"`
	SinceText string        `json:"since" yaml:"since"`
	DelayFor  time.Duration `json:"-" yaml:"-"`
	DelayText string        `json:"delay_for" yaml:"delay_for"`
	Limit     int           `json:"limit" yaml:"limit"`
	MaxPolls  int           `json:"max_polls,omitempty" yaml:"max_polls,omitempty"`
	Raw       bool          `json:"raw" yaml:"raw"`
	RequestID string        `json:"request_id,omitempty" yaml:"request_id,omitempty"`
}

type ListLabelsRequest struct {
	Range     TimeRange `json:"range" yaml:"range"`
	RequestID string    `json:"request_id,omitempty" yaml:"request_id,omitempty"`
}

type ListLabelValuesRequest struct {
	Label     string    `json:"label" yaml:"label"`
	Range     TimeRange `json:"range" yaml:"range"`
	RequestID string    `json:"request_id,omitempty" yaml:"request_id,omitempty"`
}

type ListSeriesRequest struct {
	Match     string    `json:"match" yaml:"match"`
	Range     TimeRange `json:"range" yaml:"range"`
	RequestID string    `json:"request_id,omitempty" yaml:"request_id,omitempty"`
}

type QueryLogsResult struct {
	Provider  string         `json:"provider" yaml:"provider"`
	QueryType string         `json:"query_type" yaml:"query_type"`
	Range     TimeRange      `json:"range" yaml:"range"`
	Streams   []LogStream    `json:"streams" yaml:"streams"`
	Stats     map[string]any `json:"stats,omitempty" yaml:"stats,omitempty"`
	Raw       any            `json:"raw,omitempty" yaml:"raw,omitempty"`
}

type LogStream struct {
	Labels  map[string]string `json:"labels" yaml:"labels"`
	Entries []LogEntry        `json:"entries" yaml:"entries"`
}

type LogEntry struct {
	Timestamp time.Time      `json:"ts" yaml:"ts"`
	Line      string         `json:"line" yaml:"line"`
	Parsed    map[string]any `json:"parsed,omitempty" yaml:"parsed,omitempty"`
}

type TailEvent struct {
	Provider  string            `json:"provider" yaml:"provider"`
	Timestamp time.Time         `json:"ts" yaml:"ts"`
	Labels    map[string]string `json:"labels" yaml:"labels"`
	Line      string            `json:"line" yaml:"line"`
}

type LabelsResult struct {
	Provider string    `json:"provider" yaml:"provider"`
	Range    TimeRange `json:"range" yaml:"range"`
	Labels   []string  `json:"labels" yaml:"labels"`
}

type LabelValuesResult struct {
	Provider string    `json:"provider" yaml:"provider"`
	Label    string    `json:"label" yaml:"label"`
	Range    TimeRange `json:"range" yaml:"range"`
	Values   []string  `json:"values" yaml:"values"`
}

type SeriesResult struct {
	Provider string              `json:"provider" yaml:"provider"`
	Match    string              `json:"match" yaml:"match"`
	Range    TimeRange           `json:"range" yaml:"range"`
	Series   []map[string]string `json:"series" yaml:"series"`
}

type Preview struct {
	Provider   string            `json:"provider" yaml:"provider"`
	Operation  string            `json:"operation" yaml:"operation"`
	Method     string            `json:"method" yaml:"method"`
	URL        string            `json:"url" yaml:"url"`
	Query      map[string]string `json:"query" yaml:"query"`
	Headers    map[string]string `json:"headers" yaml:"headers"`
	Notes      []string          `json:"notes,omitempty" yaml:"notes,omitempty"`
	Request    any               `json:"request,omitempty" yaml:"request,omitempty"`
	DryRunSafe bool              `json:"dry_run_safe" yaml:"dry_run_safe"`
}

type DoctorCheck struct {
	Name    string         `json:"name" yaml:"name"`
	Status  string         `json:"status" yaml:"status"`
	Message string         `json:"message" yaml:"message"`
	Details map[string]any `json:"details,omitempty" yaml:"details,omitempty"`
}

type DoctorReport struct {
	Provider   string        `json:"provider" yaml:"provider"`
	Profile    string        `json:"profile" yaml:"profile"`
	ConfigPath string        `json:"config_path" yaml:"config_path"`
	Resolved   any           `json:"resolved" yaml:"resolved"`
	Checks     []DoctorCheck `json:"checks" yaml:"checks"`
}
