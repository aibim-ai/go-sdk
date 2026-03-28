package aibim

import (
	"testing"
	"time"
)

func TestNewProxy(t *testing.T) {
	p := NewProxy("https://proxy.aibim.ai", "api-key", "sk-key")
	if p == nil {
		t.Fatal("NewProxy returned nil")
	}
	if p.aibimURL != "https://proxy.aibim.ai" {
		t.Fatalf("expected aibimURL 'https://proxy.aibim.ai', got '%s'", p.aibimURL)
	}
	if p.apiKey != "api-key" {
		t.Fatalf("expected apiKey 'api-key', got '%s'", p.apiKey)
	}
	if p.providerAPIKey != "sk-key" {
		t.Fatalf("expected providerAPIKey 'sk-key', got '%s'", p.providerAPIKey)
	}
}

func TestNewProxyTrimsTrailingSlash(t *testing.T) {
	p := NewProxy("https://proxy.aibim.ai/", "k", "sk")
	if p.aibimURL != "https://proxy.aibim.ai" {
		t.Fatalf("expected trailing slash trimmed, got '%s'", p.aibimURL)
	}
}

func TestProxyWithTimeout(t *testing.T) {
	p := NewProxy("https://proxy.aibim.ai", "k", "sk")
	p2 := p.WithTimeout(5 * time.Second)
	if p2 == p {
		t.Fatal("WithTimeout should return a copy, not the same pointer")
	}
	if p2.httpClient.Timeout != 5*time.Second {
		t.Fatalf("expected timeout 5s, got %v", p2.httpClient.Timeout)
	}
	// Original should be unchanged.
	if p.httpClient.Timeout != 120*time.Second {
		t.Fatalf("original timeout should be 120s, got %v", p.httpClient.Timeout)
	}
}

func TestProxyWithMaxRetries(t *testing.T) {
	p := NewProxy("https://proxy.aibim.ai", "k", "sk")
	p2 := p.WithMaxRetries(5)
	if p2.retry.MaxRetries != 5 {
		t.Fatalf("expected max retries 5, got %d", p2.retry.MaxRetries)
	}
	// Original should be unchanged.
	if p.retry.MaxRetries != 3 {
		t.Fatalf("original max retries should be 3, got %d", p.retry.MaxRetries)
	}
}

func TestWrapUnwrap(t *testing.T) {
	type mockClient struct {
		BaseURL string
	}
	c := &mockClient{BaseURL: "https://api.openai.com"}

	// Should not be wrapped initially.
	if IsWrapped(c) {
		t.Fatal("should not be wrapped initially")
	}

	// Wrap the client.
	opts := &WrapOptions{
		URL:    "https://proxy.aibim.ai",
		APIKey: "aibim-key",
	}
	Wrap(c, opts)

	if !IsWrapped(c) {
		t.Fatal("should be wrapped after Wrap()")
	}
	if c.BaseURL != "https://proxy.aibim.ai" {
		t.Fatalf("expected wrapped URL 'https://proxy.aibim.ai', got '%s'", c.BaseURL)
	}

	// Unwrap restores the original URL.
	Unwrap(c)

	if IsWrapped(c) {
		t.Fatal("should not be wrapped after Unwrap()")
	}
	if c.BaseURL != "https://api.openai.com" {
		t.Fatalf("expected restored URL 'https://api.openai.com', got '%s'", c.BaseURL)
	}
}

func TestWrapTrimsTrailingSlash(t *testing.T) {
	type mockClient struct {
		BaseURL string
	}
	c := &mockClient{BaseURL: "https://api.openai.com"}
	Wrap(c, &WrapOptions{URL: "https://proxy.aibim.ai/", APIKey: "k"})
	if c.BaseURL != "https://proxy.aibim.ai" {
		t.Fatalf("expected trailing slash trimmed, got '%s'", c.BaseURL)
	}
	Unwrap(c) // cleanup
}

func TestWrapNilClientNoOp(t *testing.T) {
	// Should not panic.
	Wrap(nil, &WrapOptions{URL: "u", APIKey: "k"})
}

func TestWrapNilOptionsNoOp(t *testing.T) {
	type mockClient struct {
		BaseURL string
	}
	c := &mockClient{BaseURL: "https://api.openai.com"}
	Wrap(c, nil)
	if IsWrapped(c) {
		t.Fatal("Wrap with nil options should be a no-op")
	}
}

func TestUnwrapNilNoOp(t *testing.T) {
	// Should not panic.
	Unwrap(nil)
}

func TestIsWrappedNil(t *testing.T) {
	if IsWrapped(nil) {
		t.Fatal("IsWrapped(nil) should return false")
	}
}

func TestWrapConfigBaseURL(t *testing.T) {
	// Test the Config.BaseURL pattern (sashabaranov/go-openai style).
	type config struct {
		BaseURL string
	}
	type mockClient struct {
		Config config
	}
	c := &mockClient{Config: config{BaseURL: "https://api.openai.com"}}
	Wrap(c, &WrapOptions{URL: "https://proxy.aibim.ai", APIKey: "k"})
	if !IsWrapped(c) {
		t.Fatal("Config.BaseURL wrap should work")
	}
	if c.Config.BaseURL != "https://proxy.aibim.ai" {
		t.Fatalf("expected Config.BaseURL to be wrapped, got '%s'", c.Config.BaseURL)
	}
	Unwrap(c)
	if c.Config.BaseURL != "https://api.openai.com" {
		t.Fatalf("expected Config.BaseURL restored, got '%s'", c.Config.BaseURL)
	}
}
