package aibim

import (
	"fmt"
	"time"
)

// AibimError represents a non-specific error returned by the AIBIM API.
type AibimError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Message is the error description from the response body.
	Message string
}

func (e *AibimError) Error() string {
	return fmt.Sprintf("aibim: %d %s", e.StatusCode, e.Message)
}

// BlockedError is returned when AIBIM blocks a request due to a security policy.
type BlockedError struct {
	// RiskScore is the computed risk score that triggered the block.
	RiskScore float64
	// MatchedRules lists the detection rules that matched.
	MatchedRules []string
	// CorrelationID is the trace identifier for the blocked request.
	CorrelationID string
}

func (e *BlockedError) Error() string {
	return fmt.Sprintf("aibim: blocked (score=%.2f)", e.RiskScore)
}

// AuthError is returned on 401 Unauthorized responses.
type AuthError struct {
	// Message describes the authentication failure.
	Message string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("aibim: auth error: %s", e.Message)
}

// RateLimitError is returned on 429 Too Many Requests responses.
type RateLimitError struct {
	// RetryAfter is the suggested wait duration before retrying.
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("aibim: rate limited (retry after %v)", e.RetryAfter)
}
