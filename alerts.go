package aibim

import (
	"context"
	"net/url"
)

// AlertsClient provides access to security alerts, alert rules, and alert stats.
type AlertsClient struct {
	http *httpClient
}

// List returns security alerts, optionally filtered by query parameters.
// Supported params: limit, offset, severity, status.
func (a *AlertsClient) List(ctx context.Context, params map[string]string) ([]map[string]interface{}, error) {
	path := "/api/v1/alerts"
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		path += "?" + q.Encode()
	}
	var result []map[string]interface{}
	if err := a.http.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListRules returns configured alert rules.
func (a *AlertsClient) ListRules(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := a.http.doJSON(ctx, "GET", "/api/v1/alerts/rules", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateRule creates a new alert rule. The body should contain the rule
// definition fields (e.g. name, condition, severity, action).
func (a *AlertsClient) CreateRule(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "POST", "/api/v1/alerts/rules", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Stats returns aggregated alert statistics.
func (a *AlertsClient) Stats(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := a.http.doJSON(ctx, "GET", "/api/v1/alerts/stats", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
