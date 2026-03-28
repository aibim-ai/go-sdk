package aibim

import (
	"context"
)

// Guard provides standalone prompt analysis without proxying LLM traffic.
// Use it to check prompts before sending them to any LLM provider.
//
//	g := aibim.NewGuard("https://aibim.example.com", "aibim-key")
//	result, err := g.Analyze(ctx, "some user input")
//	if result.Decision == aibim.DecisionBlock { ... }
type Guard struct {
	http *httpClient
}

// NewGuard creates a Guard client for the AIBIM instance at baseURL.
func NewGuard(baseURL, apiKey string) *Guard {
	return &Guard{
		http: newHTTPClient(baseURL, apiKey, 0, 0),
	}
}

// Analyze sends a prompt for security analysis and returns the risk assessment.
func (g *Guard) Analyze(ctx context.Context, text string) (*AnalyzeResponse, error) {
	return g.AnalyzeWithModel(ctx, text, "")
}

// AnalyzeWithModel sends a prompt for security analysis, specifying the target
// model for context-aware detection.
func (g *Guard) AnalyzeWithModel(ctx context.Context, text, model string) (*AnalyzeResponse, error) {
	req := AnalyzeRequest{
		Prompt: text,
		Model:  model,
	}
	var result AnalyzeResponse
	if err := g.http.doJSON(ctx, "POST", "/api/v1/alerts/analyze", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Health returns the basic health status of the AIBIM instance.
func (g *Guard) Health(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := g.http.doJSON(ctx, "GET", "/health", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeepHealth returns a detailed health check including database and Redis status.
func (g *Guard) DeepHealth(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := g.http.doJSON(ctx, "GET", "/health/deep", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
