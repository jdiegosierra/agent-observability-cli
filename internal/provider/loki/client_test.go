package loki

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
)

func TestQueryLogsParsesStreams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/loki/api/v1/query_range" {
			t.Fatalf("path = %q, want /loki/api/v1/query_range", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer super-secret" {
			t.Fatalf("authorization = %q", got)
		}
		if got := r.Header.Get("X-Scope-OrgID"); got != "team-a" {
			t.Fatalf("tenant header = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"status":"success","data":{"resultType":"streams","result":[{"stream":{"app":"api"},"values":[["1710000000000000000","hello world"]]}],"stats":{"summary":{"linesProcessedPerSecond":1}}}}`)
	}))
	defer server.Close()

	client, err := New(config.LokiConfig{
		URL:          server.URL,
		AuthMode:     "bearer",
		Token:        "super-secret",
		TenantID:     "team-a",
		Timeout:      5 * time.Second,
		Headers:      map[string]string{"X-Source": "obs"},
		DefaultLimit: 100,
	}, nil)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	result, err := client.QueryLogs(context.Background(), provider.QueryLogsRequest{
		Selector:  `{app="api"}`,
		Range:     provider.TimeRange{From: time.Unix(1710000000, 0).UTC(), To: time.Unix(1710000300, 0).UTC()},
		Limit:     100,
		Direction: "backward",
	})
	if err != nil {
		t.Fatalf("query logs: %v", err)
	}

	if len(result.Streams) != 1 {
		t.Fatalf("streams = %d, want 1", len(result.Streams))
	}
	if got := result.Streams[0].Entries[0].Line; got != "hello world" {
		t.Fatalf("line = %q, want hello world", got)
	}
}

func TestPreviewRedactsAuthorization(t *testing.T) {
	client, err := New(config.LokiConfig{
		URL:      "https://loki.example.com",
		AuthMode: "basic",
		Username: "diego",
		Password: "super-secret",
		Timeout:  5 * time.Second,
	}, nil)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	preview, err := client.PreviewListLabels(provider.ListLabelsRequest{
		Range: provider.TimeRange{
			From: time.Unix(1710000000, 0).UTC(),
			To:   time.Unix(1710000300, 0).UTC(),
		},
	})
	if err != nil {
		t.Fatalf("preview labels: %v", err)
	}

	if got := preview.Headers["Authorization"]; got != "Basic <redacted>" {
		t.Fatalf("authorization header = %q, want redacted value", got)
	}
}
