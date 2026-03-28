package aibim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"
)

// Proxy routes LLM requests through an AIBIM security proxy. It is the
// primary entry point for applications that want transparent security
// scanning of their LLM traffic.
//
//	proxy := aibim.NewProxy("https://aibim.example.com", "aibim-key", "sk-openai-key")
//	resp, meta, err := proxy.ChatCompletion(ctx, body)
type Proxy struct {
	aibimURL       string
	apiKey         string
	providerAPIKey string
	httpClient     *http.Client
	retry          *RetryPolicy
}

// NewProxy creates a Proxy that routes LLM traffic through the AIBIM instance
// at aibimURL. apiKey authenticates with AIBIM; providerAPIKey is forwarded to
// the upstream LLM provider.
func NewProxy(aibimURL, apiKey, providerAPIKey string) *Proxy {
	return &Proxy{
		aibimURL:       strings.TrimRight(aibimURL, "/"),
		apiKey:         apiKey,
		providerAPIKey: providerAPIKey,
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // LLM calls can be slow
		},
		retry: DefaultRetryPolicy(),
	}
}

// WithTimeout returns a copy of the Proxy with the given HTTP timeout.
func (p *Proxy) WithTimeout(d time.Duration) *Proxy {
	cp := *p
	cp.httpClient = &http.Client{Timeout: d}
	return &cp
}

// WithMaxRetries returns a copy of the Proxy with the given max retry count.
func (p *Proxy) WithMaxRetries(n int) *Proxy {
	cp := *p
	rp := *p.retry
	rp.MaxRetries = n
	cp.retry = &rp
	return &cp
}

// ChatCompletion sends a chat completion request through the AIBIM proxy.
// The body should match the provider's expected JSON structure (e.g. OpenAI
// chat completions).
func (p *Proxy) ChatCompletion(ctx context.Context, body map[string]interface{}) (map[string]interface{}, *ResponseMeta, error) {
	return p.Request(ctx, http.MethodPost, "/v1/chat/completions", body)
}

// Completions sends a legacy completions request through the AIBIM proxy.
func (p *Proxy) Completions(ctx context.Context, body map[string]interface{}) (map[string]interface{}, *ResponseMeta, error) {
	return p.Request(ctx, http.MethodPost, "/v1/completions", body)
}

// Embeddings sends an embeddings request through the AIBIM proxy.
func (p *Proxy) Embeddings(ctx context.Context, body map[string]interface{}) (map[string]interface{}, *ResponseMeta, error) {
	return p.Request(ctx, http.MethodPost, "/v1/embeddings", body)
}

// Request sends an arbitrary request through the AIBIM proxy. Use this for
// provider-specific endpoints not covered by the convenience methods.
func (p *Proxy) Request(ctx context.Context, method, path string, body map[string]interface{}) (map[string]interface{}, *ResponseMeta, error) {
	url := p.aibimURL + path

	var result map[string]interface{}
	var meta ResponseMeta

	err := p.retry.Execute(ctx, func() error {
		var reqBody io.Reader
		if body != nil {
			data, marshalErr := json.Marshal(body)
			if marshalErr != nil {
				return fmt.Errorf("aibim: marshal request: %w", marshalErr)
			}
			reqBody = bytes.NewReader(data)
		}

		req, reqErr := http.NewRequestWithContext(ctx, method, url, reqBody)
		if reqErr != nil {
			return fmt.Errorf("aibim: create request: %w", reqErr)
		}

		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("X-API-Key", p.apiKey)
		req.Header.Set("Authorization", "Bearer "+p.providerAPIKey)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, doErr := p.httpClient.Do(req)
		if doErr != nil {
			return &AibimError{StatusCode: 0, Message: doErr.Error()}
		}
		defer resp.Body.Close()

		meta = parseResponseMeta(resp)

		if classErr := classifyHTTPError(resp); classErr != nil {
			return classErr
		}

		respData, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return fmt.Errorf("aibim: read response: %w", readErr)
		}

		if len(respData) > 0 {
			if jsonErr := json.Unmarshal(respData, &result); jsonErr != nil {
				return fmt.Errorf("aibim: decode response: %w", jsonErr)
			}
		}

		return nil
	})

	if err != nil {
		return nil, &meta, err
	}
	return result, &meta, nil
}

// ---------------------------------------------------------------------------
// Wrap / Unwrap helpers
// ---------------------------------------------------------------------------

// wrappedClients tracks original base URLs for wrapped clients.
var wrappedClients sync.Map

// Wrap modifies a third-party LLM client (e.g. *openai.Client from
// sashabaranov/go-openai) to route traffic through AIBIM. It uses reflection
// to find and replace the base URL field. This is best-effort: if the client
// struct does not have a recognized URL field, Wrap is a no-op.
//
// Supported field names: BaseURL, baseURL, APIBase, Config.BaseURL.
func Wrap(client interface{}, opts *WrapOptions) {
	if client == nil || opts == nil {
		return
	}

	v := reflect.ValueOf(client)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	elem := v.Elem()

	// Try direct fields.
	for _, fieldName := range []string{"BaseURL", "baseURL", "APIBase"} {
		if f := elem.FieldByName(fieldName); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
			wrappedClients.Store(client, f.String())
			f.SetString(strings.TrimRight(opts.URL, "/"))
			return
		}
	}

	// Try Config.BaseURL (sashabaranov/go-openai pattern).
	if cfg := elem.FieldByName("Config"); cfg.IsValid() && cfg.Kind() == reflect.Struct {
		if f := cfg.FieldByName("BaseURL"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
			wrappedClients.Store(client, f.String())
			f.SetString(strings.TrimRight(opts.URL, "/"))
			return
		}
	}

	// Try config (unexported) via interface if settable.
	if cfg := elem.FieldByName("config"); cfg.IsValid() && cfg.Kind() == reflect.Struct {
		if f := cfg.FieldByName("BaseURL"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
			wrappedClients.Store(client, f.String())
			f.SetString(strings.TrimRight(opts.URL, "/"))
			return
		}
	}
}

// Unwrap restores a previously Wrap()-ed client to its original base URL.
func Unwrap(client interface{}) {
	if client == nil {
		return
	}
	originalURL, ok := wrappedClients.LoadAndDelete(client)
	if !ok {
		return
	}

	v := reflect.ValueOf(client)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	elem := v.Elem()

	orig := originalURL.(string)

	for _, fieldName := range []string{"BaseURL", "baseURL", "APIBase"} {
		if f := elem.FieldByName(fieldName); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
			f.SetString(orig)
			return
		}
	}
	if cfg := elem.FieldByName("Config"); cfg.IsValid() && cfg.Kind() == reflect.Struct {
		if f := cfg.FieldByName("BaseURL"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
			f.SetString(orig)
			return
		}
	}
}

// IsWrapped reports whether the given client has been Wrap()-ed.
func IsWrapped(client interface{}) bool {
	if client == nil {
		return false
	}
	_, ok := wrappedClients.Load(client)
	return ok
}
