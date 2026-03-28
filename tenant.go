package aibim

import (
	"context"
	"fmt"
)

// TenantClient provides tenant configuration and API key management.
type TenantClient struct {
	http *httpClient
}

// Me returns the current tenant's profile information.
func (t *TenantClient) Me(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "GET", "/api/v1/tenant/me", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetConfig returns the tenant's current configuration.
func (t *TenantClient) GetConfig(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "GET", "/api/v1/tenant/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateConfig updates the tenant's configuration. The body should contain
// the configuration fields to update.
func (t *TenantClient) UpdateConfig(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "PUT", "/api/v1/tenant/config", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetDetectionMode returns the tenant's current detection mode.
func (t *TenantClient) GetDetectionMode(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "GET", "/api/v1/tenant/detection-mode", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetDetectionMode updates the tenant's detection mode. The body should
// contain the mode field (e.g. "monitor", "enforce", "learning").
func (t *TenantClient) SetDetectionMode(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "PUT", "/api/v1/tenant/detection-mode", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListAPIKeys returns all API keys for the current tenant.
func (t *TenantClient) ListAPIKeys(ctx context.Context) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	if err := t.http.doJSON(ctx, "GET", "/api/v1/tenant/keys", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAPIKey creates a new API key for the current tenant.
func (t *TenantClient) CreateAPIKey(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "POST", "/api/v1/tenant/keys", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAPIKey deletes an API key by ID.
func (t *TenantClient) DeleteAPIKey(ctx context.Context, keyID string) error {
	return t.http.doJSON(ctx, "DELETE", fmt.Sprintf("/api/v1/tenant/keys/%s", keyID), nil, nil)
}

// GetUsage returns the tenant's current usage statistics.
func (t *TenantClient) GetUsage(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := t.http.doJSON(ctx, "GET", "/api/v1/tenant/usage", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
