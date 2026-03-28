// Package aibim provides a Go SDK for the AIBIM AI security proxy.
//
// AIBIM intercepts LLM traffic to detect prompt injection, enforce governance
// policies, and monitor behavioral drift. This SDK lets Go applications route
// requests through an AIBIM instance and inspect security metadata returned in
// response headers.
package aibim

import (
	"net/http"
	"strconv"
	"time"
)

// Decision represents the security verdict AIBIM attaches to a proxied request.
type Decision string

const (
	// DecisionAllow means the request passed all detection layers.
	DecisionAllow Decision = "allow"
	// DecisionWarn means the request raised warnings but was forwarded.
	DecisionWarn Decision = "warn"
	// DecisionBlock means the request was blocked by the detection pipeline.
	DecisionBlock Decision = "block"
)

// ResponseMeta carries the security metadata extracted from AIBIM response headers.
type ResponseMeta struct {
	// Decision is the overall security verdict (allow / warn / block).
	Decision Decision
	// Score is the aggregated risk score (0.0 – 1.0).
	Score float64
	// Cache indicates whether the response was served from semantic cache.
	Cache string
	// CacheTier is the cache tier that served the response, if any.
	CacheTier string
	// CorrelationID is the unique identifier for end-to-end tracing.
	CorrelationID string
}

// AnalyzeRequest is the payload sent to POST /api/v1/alerts/analyze.
type AnalyzeRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model,omitempty"`
}

// AnalyzeResponse is the structured result of a prompt analysis.
type AnalyzeResponse struct {
	RiskScore     float64  `json:"risk_score"`
	IsSuspicious  bool     `json:"is_suspicious"`
	Decision      Decision `json:"decision"`
	MatchedRules  []string `json:"matched_rules"`
	CorrelationID string   `json:"correlation_id,omitempty"`
	LatencyMs     float64  `json:"latency_ms,omitempty"`
}

// ClientConfig holds configuration for the full-featured Client.
type ClientConfig struct {
	// BaseURL is the AIBIM instance URL (e.g. "https://aibim.example.com").
	BaseURL string
	// APIKey is the AIBIM API key used for authentication.
	APIKey string
	// Timeout is the HTTP request timeout. Defaults to 30s if zero.
	Timeout time.Duration
	// MaxRetries is the maximum number of retry attempts on transient errors.
	// Defaults to 3 if zero.
	MaxRetries int
}

// WrapOptions holds configuration for the Wrap helper.
type WrapOptions struct {
	// URL is the AIBIM proxy base URL.
	URL string
	// APIKey is the AIBIM API key.
	APIKey string
}

// parseResponseMeta extracts AIBIM security metadata from HTTP response headers.
func parseResponseMeta(resp *http.Response) ResponseMeta {
	meta := ResponseMeta{
		Decision:      Decision(resp.Header.Get("x-aibim-decision")),
		Cache:         resp.Header.Get("x-aibim-cache"),
		CacheTier:     resp.Header.Get("x-aibim-cache-tier"),
		CorrelationID: resp.Header.Get("x-correlation-id"),
	}
	if s := resp.Header.Get("x-aibim-score"); s != "" {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			meta.Score = v
		}
	}
	return meta
}
