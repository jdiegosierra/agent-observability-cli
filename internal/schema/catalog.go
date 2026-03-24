package schema

import (
	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
)

type Catalog struct {
	Provider ProviderSchema  `json:"provider" yaml:"provider"`
	Commands []CommandSchema `json:"commands" yaml:"commands"`
}

type ProviderSchema struct {
	Name         string                `json:"name" yaml:"name"`
	Description  string                `json:"description" yaml:"description"`
	Capabilities provider.Capabilities `json:"capabilities" yaml:"capabilities"`
}

type CommandSchema struct {
	ID          string       `json:"id" yaml:"id"`
	Use         string       `json:"use" yaml:"use"`
	Short       string       `json:"short" yaml:"short"`
	Description string       `json:"description" yaml:"description"`
	Outputs     []string     `json:"outputs" yaml:"outputs"`
	Examples    []string     `json:"examples" yaml:"examples"`
	Flags       []FlagSchema `json:"flags" yaml:"flags"`
	Helper      bool         `json:"helper" yaml:"helper"`
}

type FlagSchema struct {
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`
	Required    bool   `json:"required" yaml:"required"`
	Description string `json:"description" yaml:"description"`
}

func CatalogFor(providerName string) (Catalog, error) {
	if providerName == "" {
		providerName = "loki"
	}

	switch providerName {
	case "loki":
		caps := provider.Capabilities{
			Provider:            "loki",
			Description:         "Loki log primitives and agent-oriented helpers.",
			AuthModes:           []string{"none", "bearer", "basic"},
			SupportedOutputs:    []string{"json", "ndjson", "yaml", "table", "csv"},
			DefaultOutput:       "json",
			DefaultStreamOutput: "ndjson",
			SupportsTail:        true,
			SupportsRaw:         true,
			SupportsHelpers:     true,
			SupportsTenants:     true,
			SupportsDirection:   true,
			SupportsLimit:       true,
			SupportsDryRun:      true,
		}
		return Catalog{
			Provider: ProviderSchema{
				Name:         "loki",
				Description:  "Range queries, label discovery, bounded tailing and triage helpers for Grafana Loki.",
				Capabilities: caps,
			},
			Commands: []CommandSchema{
				{
					ID:          "query.logs",
					Use:         "obs query logs --selector '{app=\"api\"}' --since 1h",
					Short:       "Range log query",
					Description: "Runs a Loki range query and returns normalized streams with stable top-level fields.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples: []string{
						"obs query logs --selector '{namespace=\"prod\"} |= \"error\"' --since 30m",
						"obs query logs --selector '{app=\"payments\"}' --from 2026-03-24T10:00:00Z --to 2026-03-24T11:00:00Z --limit 500 --direction forward",
					},
					Flags: []FlagSchema{
						{Name: "--selector", Type: "string", Required: true, Description: "LogQL selector or filtered log query."},
						{Name: "--since", Type: "duration", Description: "Relative lookback window."},
						{Name: "--from", Type: "timestamp", Description: "RFC3339 or Unix start timestamp."},
						{Name: "--to", Type: "timestamp", Description: "RFC3339 or Unix end timestamp."},
						{Name: "--limit", Type: "int", Description: "Maximum number of log entries to request."},
						{Name: "--direction", Type: "string", Description: "forward or backward."},
					},
				},
				{
					ID:          "tail.logs",
					Use:         "obs tail logs --selector '{app=\"api\"}' --since 5m --max-polls 3",
					Short:       "Bounded tail logs",
					Description: "Polls Loki incrementally and emits normalized events, optimized for agents with NDJSON output.",
					Outputs:     []string{"ndjson", "json", "table", "csv"},
					Examples: []string{
						"obs tail logs --selector '{app=\"api\"}' --since 5m --delay-for 3s",
						"obs tail logs --selector '{namespace=\"prod\"} |= \"panic\"' --since 10m --max-polls 5 --output ndjson",
					},
					Flags: []FlagSchema{
						{Name: "--selector", Type: "string", Required: true, Description: "LogQL selector or filtered log query."},
						{Name: "--since", Type: "duration", Description: "Lookback window for the first poll."},
						{Name: "--delay-for", Type: "duration", Description: "Delay between incremental polls."},
						{Name: "--limit", Type: "int", Description: "Per-poll safety cap."},
						{Name: "--max-polls", Type: "int", Description: "Stop after N polls instead of following forever."},
					},
				},
				{
					ID:          "labels.list",
					Use:         "obs labels list --since 24h",
					Short:       "List label names",
					Description: "Returns label names available in Loki for the chosen time range.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples:    []string{"obs labels list --since 24h"},
					Flags: []FlagSchema{
						{Name: "--since", Type: "duration", Description: "Relative lookback window."},
						{Name: "--from", Type: "timestamp", Description: "RFC3339 or Unix start timestamp."},
						{Name: "--to", Type: "timestamp", Description: "RFC3339 or Unix end timestamp."},
					},
				},
				{
					ID:          "labels.values",
					Use:         "obs labels values --label app --since 24h",
					Short:       "List label values",
					Description: "Returns the distinct values for a label over the chosen time range.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples:    []string{"obs labels values --label namespace --since 6h"},
					Flags: []FlagSchema{
						{Name: "--label", Type: "string", Required: true, Description: "Label name to inspect."},
						{Name: "--since", Type: "duration", Description: "Relative lookback window."},
						{Name: "--from", Type: "timestamp", Description: "RFC3339 or Unix start timestamp."},
						{Name: "--to", Type: "timestamp", Description: "RFC3339 or Unix end timestamp."},
					},
				},
				{
					ID:          "series.list",
					Use:         "obs series list --match '{app=\"api\"}' --since 1h",
					Short:       "List matching series",
					Description: "Returns series labelsets that match a selector over the chosen time range.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples:    []string{"obs series list --match '{namespace=\"prod\"}' --since 30m"},
					Flags: []FlagSchema{
						{Name: "--match", Type: "string", Required: true, Description: "LogQL selector used with the Loki series API."},
						{Name: "--since", Type: "duration", Description: "Relative lookback window."},
						{Name: "--from", Type: "timestamp", Description: "RFC3339 or Unix start timestamp."},
						{Name: "--to", Type: "timestamp", Description: "RFC3339 or Unix end timestamp."},
					},
				},
				{
					ID:          "doctor",
					Use:         "obs doctor",
					Short:       "Check config and connectivity",
					Description: "Validates the resolved runtime config and runs lightweight Loki health checks.",
					Outputs:     []string{"json", "yaml", "table"},
					Examples:    []string{"obs doctor", "obs doctor --dry-run"},
				},
				{
					ID:          "profile.list",
					Use:         "obs profile list",
					Short:       "List configured profiles",
					Description: "Shows the profiles declared in the local config file without leaking secrets.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples:    []string{"obs profile list"},
				},
				{
					ID:          "loki.+recent-errors",
					Use:         "obs loki +recent-errors --selector '{app=\"api\"}' --since 15m",
					Short:       "Recent errors helper",
					Description: "Composes a filtered error query with sane defaults for agent triage.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples:    []string{"obs loki +recent-errors --selector '{namespace=\"prod\"}' --match panic --limit 50"},
					Helper:      true,
				},
				{
					ID:          "loki.+incident-window",
					Use:         "obs loki +incident-window --selector '{app=\"api\"}' --at 2026-03-24T10:15:00Z",
					Short:       "Incident window helper",
					Description: "Fetches logs before and after a target timestamp to give an agent local incident context.",
					Outputs:     []string{"json", "yaml", "table", "csv"},
					Examples:    []string{"obs loki +incident-window --selector '{namespace=\"prod\"}' --at 2026-03-24T10:15:00Z --before 10m --after 20m"},
					Helper:      true,
				},
			},
		}, nil
	default:
		return Catalog{}, clierror.NewCapability("provider schema not supported", "use `obs schema provider loki` for the current MVP")
	}
}

func ProviderSchemaFor(providerName string) (ProviderSchema, error) {
	catalog, err := CatalogFor(providerName)
	if err != nil {
		return ProviderSchema{}, err
	}
	return catalog.Provider, nil
}

func CommandByID(providerName, id string) (CommandSchema, error) {
	catalog, err := CatalogFor(providerName)
	if err != nil {
		return CommandSchema{}, err
	}

	for _, command := range catalog.Commands {
		if command.ID == id {
			return command, nil
		}
	}

	return CommandSchema{}, clierror.NewCapability("schema command not found", "run `obs schema` to inspect the available command ids")
}
