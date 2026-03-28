package aibim

import (
	"strings"
	"testing"
	"time"
)

func TestAibimErrorMessage(t *testing.T) {
	err := &AibimError{StatusCode: 500, Message: "internal server error"}
	msg := err.Error()
	if !strings.Contains(msg, "500") {
		t.Fatalf("expected error to contain '500', got '%s'", msg)
	}
	if !strings.Contains(msg, "internal server error") {
		t.Fatalf("expected error to contain message, got '%s'", msg)
	}
}

func TestAibimErrorZeroStatus(t *testing.T) {
	err := &AibimError{StatusCode: 0, Message: "connection refused"}
	msg := err.Error()
	if !strings.Contains(msg, "0") {
		t.Fatalf("expected error to contain '0', got '%s'", msg)
	}
}

func TestBlockedErrorMessage(t *testing.T) {
	err := &BlockedError{
		RiskScore:     0.95,
		MatchedRules:  []string{"INJECT_001", "JAILBREAK_003"},
		CorrelationID: "abc-123",
	}
	msg := err.Error()
	if !strings.Contains(msg, "blocked") {
		t.Fatalf("expected error to contain 'blocked', got '%s'", msg)
	}
	if !strings.Contains(msg, "0.95") {
		t.Fatalf("expected error to contain score, got '%s'", msg)
	}
}

func TestBlockedErrorFields(t *testing.T) {
	err := &BlockedError{
		RiskScore:     0.8,
		MatchedRules:  []string{"RULE_A"},
		CorrelationID: "corr-1",
	}
	if err.RiskScore != 0.8 {
		t.Fatalf("unexpected risk score: %f", err.RiskScore)
	}
	if len(err.MatchedRules) != 1 || err.MatchedRules[0] != "RULE_A" {
		t.Fatalf("unexpected matched rules: %v", err.MatchedRules)
	}
	if err.CorrelationID != "corr-1" {
		t.Fatalf("unexpected correlation id: %s", err.CorrelationID)
	}
}

func TestAuthErrorMessage(t *testing.T) {
	err := &AuthError{Message: "invalid API key"}
	msg := err.Error()
	if !strings.Contains(msg, "auth") {
		t.Fatalf("expected error to contain 'auth', got '%s'", msg)
	}
	if !strings.Contains(msg, "invalid API key") {
		t.Fatalf("expected error to contain message, got '%s'", msg)
	}
}

func TestRateLimitErrorMessage(t *testing.T) {
	err := &RateLimitError{RetryAfter: 30 * time.Second}
	msg := err.Error()
	if !strings.Contains(msg, "rate limited") {
		t.Fatalf("expected error to contain 'rate limited', got '%s'", msg)
	}
	if !strings.Contains(msg, "30") {
		t.Fatalf("expected error to contain retry duration, got '%s'", msg)
	}
}

func TestRateLimitErrorZeroDuration(t *testing.T) {
	err := &RateLimitError{RetryAfter: 0}
	msg := err.Error()
	if !strings.Contains(msg, "rate limited") {
		t.Fatalf("expected error to contain 'rate limited', got '%s'", msg)
	}
}

func TestErrorsImplementErrorInterface(t *testing.T) {
	var _ error = &AibimError{}
	var _ error = &BlockedError{}
	var _ error = &AuthError{}
	var _ error = &RateLimitError{}
}
