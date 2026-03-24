package validate

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
)

func ParseTimeRange(since, from, to string, defaultSince time.Duration) (provider.TimeRange, error) {
	since = strings.TrimSpace(since)
	from = strings.TrimSpace(from)
	to = strings.TrimSpace(to)

	if since != "" && (from != "" || to != "") {
		return provider.TimeRange{}, clierror.NewValidation("--since cannot be combined with --from or --to", "use either a relative window or an explicit time range")
	}

	now := time.Now().UTC()
	if since != "" {
		duration, err := time.ParseDuration(since)
		if err != nil {
			return provider.TimeRange{}, clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid --since value", "use a duration such as 15m, 1h or 24h", map[string]any{"value": since})
		}
		return provider.TimeRange{From: now.Add(-duration), To: now}, nil
	}

	if from == "" && to == "" {
		return provider.TimeRange{From: now.Add(-defaultSince), To: now}, nil
	}

	if from == "" {
		return provider.TimeRange{}, clierror.NewValidation("--to requires --from", "provide both --from and --to, or use --since")
	}

	fromValue, err := ParseTimeValue(from)
	if err != nil {
		return provider.TimeRange{}, err
	}

	toValue := now
	if to != "" {
		toValue, err = ParseTimeValue(to)
		if err != nil {
			return provider.TimeRange{}, err
		}
	}

	if toValue.Before(fromValue) {
		return provider.TimeRange{}, clierror.NewValidation("--to must be after --from", "provide an end time that is later than the start time")
	}

	return provider.TimeRange{From: fromValue, To: toValue}, nil
}

func ParseTimeValue(value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, clierror.NewValidation("missing time value", "use RFC3339 or Unix seconds")
	}

	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		parsed, err := time.Parse(layout, trimmed)
		if err == nil {
			return parsed.UTC(), nil
		}
	}

	if unix, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		if len(trimmed) >= 16 {
			return time.Unix(0, unix).UTC(), nil
		}
		return time.Unix(unix, 0).UTC(), nil
	}

	return time.Time{}, clierror.NewValidation(
		fmt.Sprintf("invalid time value %q", value),
		"use RFC3339 timestamps like 2026-03-24T12:30:00Z or Unix seconds",
	)
}

func Direction(value string) error {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "forward", "backward":
		return nil
	default:
		return clierror.NewValidation("invalid direction", "use one of: forward, backward")
	}
}
