package aibim

import (
	"context"
	"fmt"
)

// RulesClient provides detection rule management operations.
type RulesClient struct {
	http *httpClient
}

// List returns all detection rules for the current tenant.
func (r *RulesClient) List(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := r.http.doJSON(ctx, "GET", "/api/v1/rules", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Create adds a new detection rule. The body should contain the rule definition
// fields expected by the AIBIM API (e.g. name, pattern, severity, action).
func (r *RulesClient) Create(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := r.http.doJSON(ctx, "POST", "/api/v1/rules", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Delete removes a detection rule by ID. Uses soft-delete on the backend.
func (r *RulesClient) Delete(ctx context.Context, ruleID string) error {
	return r.http.doJSON(ctx, "DELETE", fmt.Sprintf("/api/v1/rules/%s", ruleID), nil, nil)
}
