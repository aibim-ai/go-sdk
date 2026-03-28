package aibim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
	userAgent      = "aibim-go-sdk/1.0"
)

// httpClient is the internal HTTP transport shared by all high-level clients.
type httpClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	retry      *RetryPolicy
}

// newHTTPClient creates an httpClient with the given parameters.
func newHTTPClient(baseURL, apiKey string, timeout time.Duration, maxRetries int) *httpClient {
	if timeout == 0 {
		timeout = defaultTimeout
	}
	rp := DefaultRetryPolicy()
	if maxRetries > 0 {
		rp.MaxRetries = maxRetries
	}
	return &httpClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		retry: rp,
	}
}

// doRequest performs an HTTP request and returns the raw response.
// The caller is responsible for closing the response body.
func (c *httpClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	url := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("aibim: marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("aibim: create request: %w", err)
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-API-Key", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	var resp *http.Response
	retryErr := c.retry.Execute(ctx, func() error {
		// Reset body reader for retries.
		if body != nil {
			data, _ := json.Marshal(body) //nolint:errcheck // already validated above
			req.Body = io.NopCloser(bytes.NewReader(data))
		}

		var doErr error
		resp, doErr = c.httpClient.Do(req)
		if doErr != nil {
			return &AibimError{StatusCode: 0, Message: doErr.Error()}
		}

		return classifyHTTPError(resp)
	})

	if retryErr != nil {
		return nil, retryErr
	}
	return resp, nil
}

// doJSON performs an HTTP request, decodes the JSON response body into result,
// and closes the response body.
func (c *httpClient) doJSON(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	resp, err := c.doRequest(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if result == nil {
		return nil
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("aibim: read response: %w", err)
	}

	// The backend wraps responses in { success, data, error }. Try to unwrap.
	var envelope struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Error   string          `json:"error"`
	}
	if json.Unmarshal(data, &envelope) == nil && envelope.Data != nil {
		return json.Unmarshal(envelope.Data, result)
	}

	// Fallback: decode directly.
	return json.Unmarshal(data, result)
}

// classifyHTTPError maps non-2xx status codes to typed errors.
// Returns nil for 2xx responses.
func classifyHTTPError(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	msg := strings.TrimSpace(string(bodyBytes))
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}

	// Re-create body so callers can still read it if needed.
	resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return &AuthError{Message: msg}

	case http.StatusForbidden:
		// Attempt to parse as a block response.
		var blockInfo struct {
			RiskScore     float64  `json:"risk_score"`
			MatchedRules  []string `json:"matched_rules"`
			CorrelationID string   `json:"correlation_id"`
		}
		if json.Unmarshal(bodyBytes, &blockInfo) == nil && blockInfo.RiskScore > 0 {
			return &BlockedError{
				RiskScore:     blockInfo.RiskScore,
				MatchedRules:  blockInfo.MatchedRules,
				CorrelationID: blockInfo.CorrelationID,
			}
		}
		return &AibimError{StatusCode: resp.StatusCode, Message: msg}

	case http.StatusTooManyRequests:
		retryAfter := time.Duration(0)
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				retryAfter = time.Duration(secs) * time.Second
			}
		}
		return &RateLimitError{RetryAfter: retryAfter}

	default:
		return &AibimError{StatusCode: resp.StatusCode, Message: msg}
	}
}
