package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
)

func TestRenderQueryLogsJSON(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, "json", provider.QueryLogsResult{
		Provider:  "loki",
		QueryType: "range",
		Range: provider.TimeRange{
			From: time.Unix(1710000000, 0).UTC(),
			To:   time.Unix(1710000300, 0).UTC(),
		},
	})
	if err != nil {
		t.Fatalf("render json: %v", err)
	}

	if !strings.Contains(buf.String(), `"query_type": "range"`) {
		t.Fatalf("unexpected json output: %s", buf.String())
	}
}

func TestRenderProfileTable(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, "table", []config.ProfileSummary{{Name: "dev", Provider: "loki", URL: "https://loki.example.com", AuthMode: "bearer", IsDefault: true}})
	if err != nil {
		t.Fatalf("render table: %v", err)
	}

	if !strings.Contains(buf.String(), "NAME") || !strings.Contains(buf.String(), "dev") {
		t.Fatalf("unexpected table output: %s", buf.String())
	}
}
