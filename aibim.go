package aibim

import (
	"context"
)

// Client is the full-featured AIBIM management client. It provides access to
// authentication, tenant configuration, detection rules, alerts, and data
// endpoints. For proxying LLM traffic, use Proxy instead.
//
//	client := aibim.NewClient(&aibim.ClientConfig{
//	    BaseURL: "https://aibim.example.com",
//	    APIKey:  "your-api-key",
//	})
//	events, err := client.Data.Events(ctx, nil)
type Client struct {
	// Auth provides authentication operations (login, register, refresh, validate).
	Auth *AuthClient
	// Rules provides detection rule management (list, create, delete).
	Rules *RulesClient
	// Tenant provides tenant configuration and API key management.
	Tenant *TenantClient
	// Data provides access to events, stats, benchmarks, and threat intel.
	Data *DataClient
	// Alerts provides alert listing, rule management, and stats.
	Alerts *AlertsClient

	http *httpClient
}

// NewClient creates a Client configured with the given options.
func NewClient(config *ClientConfig) *Client {
	if config == nil {
		config = &ClientConfig{}
	}
	hc := newHTTPClient(config.BaseURL, config.APIKey, config.Timeout, config.MaxRetries)
	return &Client{
		Auth:   &AuthClient{http: hc},
		Rules:  &RulesClient{http: hc},
		Tenant: &TenantClient{http: hc},
		Data:   &DataClient{http: hc},
		Alerts: &AlertsClient{http: hc},
		http:   hc,
	}
}

// Health returns the basic health status of the AIBIM instance.
func (c *Client) Health(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := c.http.doJSON(ctx, "GET", "/health", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeepHealth returns a detailed health check including database and Redis status.
func (c *Client) DeepHealth(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := c.http.doJSON(ctx, "GET", "/health/deep", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
