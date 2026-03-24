package loki

import (
	"context"
	"crypto/tls"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/jdiegosierra/agent-observability-cli/internal/logging"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	cfg        config.LokiConfig
	logger     *logging.Logger
}

func New(cfg config.LokiConfig, logger *logging.Logger) (*Client, error) {
	if strings.TrimSpace(cfg.URL) == "" {
		return nil, clierror.NewValidation("missing Loki URL", "set OBS_LOKI_URL or configure profiles.<name>.loki.url")
	}

	parsed, err := url.Parse(cfg.URL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid Loki URL", "use a full URL such as https://loki.example.com", map[string]any{"url": cfg.URL})
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.InsecureSkipTLSVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	return &Client{
		baseURL: parsed,
		cfg:     cfg,
		logger:  logger,
		httpClient: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
	}, nil
}

func (c *Client) Name() string {
	return "loki"
}

func (c *Client) Capabilities(context.Context) provider.Capabilities {
	return provider.Capabilities{
		Provider:            c.Name(),
		Description:         "Loki log queries with machine-first JSON output and dry-run previews.",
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
}

func (c *Client) QueryLogs(ctx context.Context, req provider.QueryLogsRequest) (provider.QueryLogsResult, error) {
	_, values := c.buildQueryRange(req)
	httpReq, err := c.newRequest(ctx, http.MethodGet, "/loki/api/v1/query_range", values, req.RequestID)
	if err != nil {
		return provider.QueryLogsResult{}, err
	}

	var response lokiQueryRangeResponse
	if err := c.doJSON(httpReq, &response); err != nil {
		return provider.QueryLogsResult{}, err
	}

	streams := make([]provider.LogStream, 0, len(response.Data.Result))
	for _, item := range response.Data.Result {
		entries := make([]provider.LogEntry, 0, len(item.Values))
		for _, pair := range item.Values {
			if len(pair) != 2 {
				continue
			}
			ts, err := parseNanoTimestamp(pair[0])
			if err != nil {
				return provider.QueryLogsResult{}, err
			}
			entries = append(entries, provider.LogEntry{Timestamp: ts, Line: pair[1]})
		}
		streams = append(streams, provider.LogStream{Labels: item.Stream, Entries: entries})
	}

	result := provider.QueryLogsResult{
		Provider:  c.Name(),
		QueryType: "range",
		Range:     req.Range,
		Streams:   streams,
		Stats:     response.Data.Stats,
	}
	if req.Raw {
		result.Raw = response.Data
	}

	return result, nil
}

func (c *Client) PreviewQueryLogs(req provider.QueryLogsRequest) (provider.Preview, error) {
	path, values := c.buildQueryRange(req)
	return c.preview("query.logs", path, values, req.RequestID, req), nil
}

func (c *Client) TailLogs(ctx context.Context, req provider.TailLogsRequest) (<-chan provider.TailEvent, <-chan error) {
	events := make(chan provider.TailEvent)
	errs := make(chan error, 1)

	go func() {
		defer close(events)
		defer close(errs)

		cursor := time.Now().UTC().Add(-req.Since)
		if req.Since <= 0 {
			cursor = time.Now().UTC().Add(-5 * time.Minute)
		}
		delay := req.DelayFor
		if delay <= 0 {
			delay = 5 * time.Second
		}

		seenAtCursor := map[string]struct{}{}
		polls := 0
		for {
			if req.MaxPolls > 0 && polls >= req.MaxPolls {
				return
			}

			now := time.Now().UTC()
			result, err := c.QueryLogs(ctx, provider.QueryLogsRequest{
				Selector:  req.Selector,
				Range:     provider.TimeRange{From: cursor, To: now},
				Limit:     req.Limit,
				Direction: "forward",
				Raw:       req.Raw,
				RequestID: req.RequestID,
			})
			if err != nil {
				errs <- err
				return
			}

			maxTimestamp := cursor
			nextSeen := map[string]struct{}{}
			for _, stream := range result.Streams {
				for _, entry := range stream.Entries {
					if entry.Timestamp.Before(cursor) {
						continue
					}

					id := tailEventID(stream.Labels, entry)
					if entry.Timestamp.Equal(cursor) {
						if _, exists := seenAtCursor[id]; exists {
							continue
						}
						nextSeen[id] = struct{}{}
					}

					if entry.Timestamp.After(maxTimestamp) {
						maxTimestamp = entry.Timestamp
						nextSeen = map[string]struct{}{id: {}}
					} else if entry.Timestamp.Equal(maxTimestamp) {
						nextSeen[id] = struct{}{}
					}

					select {
					case <-ctx.Done():
						if stderrors.Is(ctx.Err(), context.DeadlineExceeded) {
							errs <- clierror.NewTimeout("tail command timed out", "increase --timeout or use --max-polls to keep the stream bounded")
						}
						return
					case events <- provider.TailEvent{Provider: c.Name(), Timestamp: entry.Timestamp, Labels: stream.Labels, Line: entry.Line}:
					}
				}
			}

			cursor = maxTimestamp
			seenAtCursor = nextSeen
			polls++

			if req.MaxPolls > 0 && polls >= req.MaxPolls {
				return
			}

			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				if stderrors.Is(ctx.Err(), context.DeadlineExceeded) {
					errs <- clierror.NewTimeout("tail command timed out", "increase --timeout or use --max-polls to keep the stream bounded")
				}
				return
			case <-timer.C:
			}
		}
	}()

	return events, errs
}

func (c *Client) PreviewTailLogs(req provider.TailLogsRequest) (provider.Preview, error) {
	path, values := c.buildTailPreview(req)
	return c.preview("tail.logs", path, values, req.RequestID, req), nil
}

func (c *Client) ListLabels(ctx context.Context, req provider.ListLabelsRequest) (provider.LabelsResult, error) {
	path, values := c.buildLabels(req)
	httpReq, err := c.newRequest(ctx, http.MethodGet, path, values, req.RequestID)
	if err != nil {
		return provider.LabelsResult{}, err
	}

	var response lokiStringListResponse
	if err := c.doJSON(httpReq, &response); err != nil {
		return provider.LabelsResult{}, err
	}

	sort.Strings(response.Data)
	return provider.LabelsResult{Provider: c.Name(), Range: req.Range, Labels: response.Data}, nil
}

func (c *Client) PreviewListLabels(req provider.ListLabelsRequest) (provider.Preview, error) {
	path, values := c.buildLabels(req)
	return c.preview("labels.list", path, values, req.RequestID, req), nil
}

func (c *Client) ListLabelValues(ctx context.Context, req provider.ListLabelValuesRequest) (provider.LabelValuesResult, error) {
	path, values := c.buildLabelValues(req)
	httpReq, err := c.newRequest(ctx, http.MethodGet, path, values, req.RequestID)
	if err != nil {
		return provider.LabelValuesResult{}, err
	}

	var response lokiStringListResponse
	if err := c.doJSON(httpReq, &response); err != nil {
		return provider.LabelValuesResult{}, err
	}

	sort.Strings(response.Data)
	return provider.LabelValuesResult{Provider: c.Name(), Label: req.Label, Range: req.Range, Values: response.Data}, nil
}

func (c *Client) PreviewListLabelValues(req provider.ListLabelValuesRequest) (provider.Preview, error) {
	path, values := c.buildLabelValues(req)
	return c.preview("labels.values", path, values, req.RequestID, req), nil
}

func (c *Client) ListSeries(ctx context.Context, req provider.ListSeriesRequest) (provider.SeriesResult, error) {
	path, values := c.buildSeries(req)
	httpReq, err := c.newRequest(ctx, http.MethodGet, path, values, req.RequestID)
	if err != nil {
		return provider.SeriesResult{}, err
	}

	var response lokiSeriesResponse
	if err := c.doJSON(httpReq, &response); err != nil {
		return provider.SeriesResult{}, err
	}

	return provider.SeriesResult{Provider: c.Name(), Match: req.Match, Range: req.Range, Series: response.Data}, nil
}

func (c *Client) PreviewListSeries(req provider.ListSeriesRequest) (provider.Preview, error) {
	path, values := c.buildSeries(req)
	return c.preview("series.list", path, values, req.RequestID, req), nil
}

func (c *Client) Doctor(ctx context.Context) ([]provider.DoctorCheck, error) {
	checks := []provider.DoctorCheck{}

	readyReq, err := c.newRequest(ctx, http.MethodGet, "/ready", nil, "")
	if err != nil {
		return nil, err
	}
	readyReq.Header.Del("Authorization")

	resp, err := c.httpClient.Do(readyReq)
	if err != nil {
		checks = append(checks, provider.DoctorCheck{Name: "ready", Status: "fail", Message: err.Error()})
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		status := "ok"
		message := resp.Status
		if resp.StatusCode >= 400 {
			status = "fail"
		}
		checks = append(checks, provider.DoctorCheck{Name: "ready", Status: status, Message: message})
	}

	rangeWindow := provider.TimeRange{From: time.Now().UTC().Add(-15 * time.Minute), To: time.Now().UTC()}
	labels, err := c.ListLabels(ctx, provider.ListLabelsRequest{Range: rangeWindow})
	if err != nil {
		checks = append(checks, provider.DoctorCheck{Name: "labels_api", Status: "fail", Message: err.Error()})
	} else {
		checks = append(checks, provider.DoctorCheck{Name: "labels_api", Status: "ok", Message: fmt.Sprintf("retrieved %d labels", len(labels.Labels))})
	}

	return checks, nil
}

func (c *Client) PreviewDoctor() (provider.Preview, error) {
	values := url.Values{}
	return c.preview("doctor", "/ready", values, "", map[string]any{"checks": []string{"/ready", "/loki/api/v1/labels"}}), nil
}

func (c *Client) buildQueryRange(req provider.QueryLogsRequest) (string, url.Values) {
	values := url.Values{}
	values.Set("query", req.Selector)
	values.Set("start", strconv.FormatInt(req.Range.From.UTC().UnixNano(), 10))
	values.Set("end", strconv.FormatInt(req.Range.To.UTC().UnixNano(), 10))
	values.Set("limit", strconv.Itoa(req.Limit))
	values.Set("direction", strings.ToLower(req.Direction))
	return "/loki/api/v1/query_range", values
}

func (c *Client) buildTailPreview(req provider.TailLogsRequest) (string, url.Values) {
	now := time.Now().UTC()
	values := url.Values{}
	values.Set("query", req.Selector)
	values.Set("start", strconv.FormatInt(now.Add(-req.Since).UnixNano(), 10))
	values.Set("end", strconv.FormatInt(now.UnixNano(), 10))
	values.Set("limit", strconv.Itoa(req.Limit))
	values.Set("direction", "forward")
	return "/loki/api/v1/query_range", values
}

func (c *Client) buildLabels(req provider.ListLabelsRequest) (string, url.Values) {
	values := url.Values{}
	values.Set("start", strconv.FormatInt(req.Range.From.UTC().UnixNano(), 10))
	values.Set("end", strconv.FormatInt(req.Range.To.UTC().UnixNano(), 10))
	return "/loki/api/v1/labels", values
}

func (c *Client) buildLabelValues(req provider.ListLabelValuesRequest) (string, url.Values) {
	values := url.Values{}
	values.Set("start", strconv.FormatInt(req.Range.From.UTC().UnixNano(), 10))
	values.Set("end", strconv.FormatInt(req.Range.To.UTC().UnixNano(), 10))
	escaped := url.PathEscape(req.Label)
	return "/loki/api/v1/label/" + escaped + "/values", values
}

func (c *Client) buildSeries(req provider.ListSeriesRequest) (string, url.Values) {
	values := url.Values{}
	values.Set("start", strconv.FormatInt(req.Range.From.UTC().UnixNano(), 10))
	values.Set("end", strconv.FormatInt(req.Range.To.UTC().UnixNano(), 10))
	values.Add("match[]", req.Match)
	return "/loki/api/v1/series", values
}

func (c *Client) preview(operation, endpoint string, values url.Values, requestID string, request any) provider.Preview {
	query := map[string]string{}
	for key := range values {
		query[key] = values.Get(key)
	}

	return provider.Preview{
		Provider:   c.Name(),
		Operation:  operation,
		Method:     http.MethodGet,
		URL:        c.absoluteURL(endpoint, values),
		Query:      query,
		Headers:    c.previewHeaders(requestID),
		DryRunSafe: true,
		Request:    request,
	}
}

func (c *Client) previewHeaders(requestID string) map[string]string {
	headers := map[string]string{"Accept": "application/json"}
	if c.cfg.TenantID != "" {
		headers["X-Scope-OrgID"] = c.cfg.TenantID
	}
	if requestID != "" {
		headers["X-Request-Id"] = requestID
	}
	for key, value := range c.cfg.Headers {
		headers[key] = value
	}
	switch c.cfg.AuthMode {
	case "bearer":
		headers["Authorization"] = "Bearer <redacted>"
	case "basic":
		headers["Authorization"] = "Basic <redacted>"
	}
	return headers
}

func (c *Client) absoluteURL(endpoint string, values url.Values) string {
	resolved := *c.baseURL
	resolved.Path = strings.TrimRight(resolved.Path, "/") + endpoint
	resolved.RawQuery = values.Encode()
	return resolved.String()
}

func (c *Client) newRequest(ctx context.Context, method, endpoint string, values url.Values, requestID string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.absoluteURL(endpoint, values), nil)
	if err != nil {
		return nil, clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to build the Loki request", "retry the command or run with --dry-run to inspect the request", nil)
	}

	req.Header.Set("Accept", "application/json")
	if requestID != "" {
		req.Header.Set("X-Request-Id", requestID)
	}
	if c.cfg.TenantID != "" {
		req.Header.Set("X-Scope-OrgID", c.cfg.TenantID)
	}
	for key, value := range c.cfg.Headers {
		req.Header.Set(key, value)
	}

	switch c.cfg.AuthMode {
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	case "basic":
		req.SetBasicAuth(c.cfg.Username, c.cfg.Password)
	}

	return req, nil
}

func (c *Client) doJSON(req *http.Request, dest any) error {
	start := time.Now()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(req.Context().Err(), context.DeadlineExceeded) {
			return clierror.NewTimeout("Loki request timed out", "increase --timeout or narrow the query range")
		}
		return clierror.Wrap(err, clierror.ExitConnectivity, clierror.ConnectivityError, "unable to reach Loki", "check network access, TLS settings and the configured URL", map[string]any{"url": req.URL.String()})
	}
	defer resp.Body.Close()

	if c.logger != nil {
		c.logger.Debug("loki request completed", map[string]any{
			"method":      req.Method,
			"url":         req.URL.String(),
			"status_code": resp.StatusCode,
			"duration_ms": time.Since(start).Milliseconds(),
		})
	}

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = resp.Status
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return clierror.NewAuth("authentication failed against Loki", "check the configured auth mode, token, username/password and tenant ID")
		}
		return clierror.NewAPI(fmt.Sprintf("Loki API returned %s: %s", resp.Status, message), "rerun with --dry-run to inspect the request and narrow the time range if needed")
	}

	if err := jsonNewDecoder(resp.Body).Decode(dest); err != nil {
		return clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to decode the Loki response", "retry the command or add --raw to inspect the provider payload", nil)
	}

	return nil
}

func parseNanoTimestamp(value string) (time.Time, error) {
	nanos, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return time.Time{}, clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to parse a Loki timestamp", "retry the command and inspect the raw provider response", map[string]any{"value": value})
	}
	return time.Unix(0, nanos).UTC(), nil
}

func tailEventID(labels map[string]string, entry provider.LogEntry) string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	builder := strings.Builder{}
	builder.WriteString(entry.Timestamp.Format(time.RFC3339Nano))
	builder.WriteString("|")
	builder.WriteString(entry.Line)
	for _, key := range keys {
		builder.WriteString("|")
		builder.WriteString(key)
		builder.WriteString("=")
		builder.WriteString(labels[key])
	}
	return builder.String()
}

type lokiQueryRangeResponse struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string                 `json:"resultType"`
		Result     []lokiQueryRangeStream `json:"result"`
		Stats      map[string]any         `json:"stats"`
	} `json:"data"`
}

type lokiQueryRangeStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

type lokiStringListResponse struct {
	Status string   `json:"status"`
	Data   []string `json:"data"`
}

type lokiSeriesResponse struct {
	Status string              `json:"status"`
	Data   []map[string]string `json:"data"`
}

type decoder interface {
	Decode(v any) error
}

func jsonNewDecoder(r io.Reader) decoder {
	return jsonDecoder{decoder: json.NewDecoder(r)}
}

type jsonDecoder struct {
	decoder *json.Decoder
}

func (d jsonDecoder) Decode(v any) error {
	return d.decoder.Decode(v)
}
