package aibim

import (
	"net/http"
	"testing"
)

func TestDecisionConstants(t *testing.T) {
	if DecisionAllow != "allow" {
		t.Fatalf("expected 'allow', got '%s'", DecisionAllow)
	}
	if DecisionWarn != "warn" {
		t.Fatalf("expected 'warn', got '%s'", DecisionWarn)
	}
	if DecisionBlock != "block" {
		t.Fatalf("expected 'block', got '%s'", DecisionBlock)
	}
}

func TestParseResponseMetaFromHeaders(t *testing.T) {
	resp := &http.Response{
		Header: http.Header{
			"X-Aibim-Decision":   {"block"},
			"X-Aibim-Score":      {"0.95"},
			"X-Aibim-Cache":      {"hit"},
			"X-Aibim-Cache-Tier": {"semantic"},
			"X-Correlation-Id":   {"abc-123"},
		},
	}
	meta := parseResponseMeta(resp)
	if meta.Decision != DecisionBlock {
		t.Fatalf("expected decision 'block', got '%s'", meta.Decision)
	}
	if meta.Score < 0.94 || meta.Score > 0.96 {
		t.Fatalf("expected score ~0.95, got %f", meta.Score)
	}
	if meta.Cache != "hit" {
		t.Fatalf("expected cache 'hit', got '%s'", meta.Cache)
	}
	if meta.CacheTier != "semantic" {
		t.Fatalf("expected cache tier 'semantic', got '%s'", meta.CacheTier)
	}
	if meta.CorrelationID != "abc-123" {
		t.Fatalf("expected correlation id 'abc-123', got '%s'", meta.CorrelationID)
	}
}

func TestParseResponseMetaDefaults(t *testing.T) {
	resp := &http.Response{
		Header: http.Header{},
	}
	meta := parseResponseMeta(resp)
	if meta.Decision != "" {
		t.Fatalf("expected empty decision, got '%s'", meta.Decision)
	}
	if meta.Score != 0 {
		t.Fatalf("expected score 0, got %f", meta.Score)
	}
	if meta.Cache != "" {
		t.Fatalf("expected empty cache, got '%s'", meta.Cache)
	}
	if meta.CorrelationID != "" {
		t.Fatalf("expected empty correlation id, got '%s'", meta.CorrelationID)
	}
}

func TestParseResponseMetaInvalidScore(t *testing.T) {
	resp := &http.Response{
		Header: http.Header{
			"X-Aibim-Score": {"not-a-number"},
		},
	}
	meta := parseResponseMeta(resp)
	if meta.Score != 0 {
		t.Fatalf("expected score 0 for invalid input, got %f", meta.Score)
	}
}

func TestResponseMetaFields(t *testing.T) {
	meta := ResponseMeta{
		Decision:      DecisionAllow,
		Score:         0.1,
		Cache:         "miss",
		CacheTier:     "exact",
		CorrelationID: "xyz-789",
	}
	if meta.Decision != DecisionAllow {
		t.Fatalf("unexpected decision: %s", meta.Decision)
	}
	if meta.CorrelationID != "xyz-789" {
		t.Fatalf("unexpected correlation id: %s", meta.CorrelationID)
	}
}

func TestAnalyzeRequestFields(t *testing.T) {
	req := AnalyzeRequest{
		Prompt: "test prompt",
		Model:  "gpt-4",
	}
	if req.Prompt != "test prompt" {
		t.Fatalf("unexpected prompt: %s", req.Prompt)
	}
	if req.Model != "gpt-4" {
		t.Fatalf("unexpected model: %s", req.Model)
	}
}

func TestAnalyzeResponseFields(t *testing.T) {
	resp := AnalyzeResponse{
		RiskScore:     0.85,
		IsSuspicious:  true,
		Decision:      DecisionBlock,
		MatchedRules:  []string{"INJECT_001", "JAILBREAK_003"},
		CorrelationID: "corr-1",
		LatencyMs:     12.5,
	}
	if resp.RiskScore != 0.85 {
		t.Fatalf("unexpected risk score: %f", resp.RiskScore)
	}
	if !resp.IsSuspicious {
		t.Fatal("expected IsSuspicious to be true")
	}
	if len(resp.MatchedRules) != 2 {
		t.Fatalf("expected 2 matched rules, got %d", len(resp.MatchedRules))
	}
}

func TestWrapOptionsFields(t *testing.T) {
	opts := WrapOptions{
		URL:    "https://proxy.aibim.ai",
		APIKey: "my-key",
	}
	if opts.URL != "https://proxy.aibim.ai" {
		t.Fatalf("unexpected URL: %s", opts.URL)
	}
	if opts.APIKey != "my-key" {
		t.Fatalf("unexpected APIKey: %s", opts.APIKey)
	}
}

func TestClientConfigFields(t *testing.T) {
	cfg := ClientConfig{
		BaseURL:    "https://aibim.example.com",
		APIKey:     "key-123",
		Timeout:    30,
		MaxRetries: 5,
	}
	if cfg.BaseURL != "https://aibim.example.com" {
		t.Fatalf("unexpected BaseURL: %s", cfg.BaseURL)
	}
	if cfg.MaxRetries != 5 {
		t.Fatalf("unexpected MaxRetries: %d", cfg.MaxRetries)
	}
}
