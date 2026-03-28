package aibim

import (
	"context"
	"net/url"
)

// DataClient provides access to detection events, stats, benchmarks,
// compliance frameworks, trust agents, threat intel, and DLP events.
type DataClient struct {
	http *httpClient
}

// Events returns detection events, optionally filtered by query parameters.
// Supported params: limit, offset, severity, decision, start_date, end_date.
func (d *DataClient) Events(ctx context.Context, params map[string]string) ([]map[string]interface{}, error) {
	path := "/api/v1/data/events"
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		path += "?" + q.Encode()
	}
	var result []map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RealtimeStats returns real-time detection statistics.
func (d *DataClient) RealtimeStats(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", "/api/v1/data/stats/realtime", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Benchmarks returns model benchmark results.
func (d *DataClient) Benchmarks(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", "/api/v1/data/benchmarks/models", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Compliance returns compliance framework status and scores.
func (d *DataClient) Compliance(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", "/api/v1/data/compliance/frameworks", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// TrustAgents returns trust scores for monitored AI agents.
func (d *DataClient) TrustAgents(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", "/api/v1/data/trust/agents", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ThreatFeed returns the latest threat intelligence feed entries.
func (d *DataClient) ThreatFeed(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", "/api/v1/data/threat-intel/feed", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DLPEvents returns data loss prevention events.
func (d *DataClient) DLPEvents(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := d.http.doJSON(ctx, "GET", "/api/v1/data/dlp/events", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
