package aibim

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultRetryPolicy(t *testing.T) {
	rp := DefaultRetryPolicy()
	if rp.MaxRetries != 3 {
		t.Fatalf("expected MaxRetries 3, got %d", rp.MaxRetries)
	}
	if rp.BaseDelay != 500*time.Millisecond {
		t.Fatalf("expected BaseDelay 500ms, got %v", rp.BaseDelay)
	}
	if rp.MaxDelay != 10*time.Second {
		t.Fatalf("expected MaxDelay 10s, got %v", rp.MaxDelay)
	}
}

func TestRetryPolicyExecuteSuccess(t *testing.T) {
	rp := DefaultRetryPolicy()
	callCount := 0
	err := rp.Execute(context.Background(), func() error {
		callCount++
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if callCount != 1 {
		t.Fatalf("expected exactly 1 call on success, got %d", callCount)
	}
}

func TestRetryPolicyNoRetryOnAuthError(t *testing.T) {
	rp := DefaultRetryPolicy()
	callCount := 0
	err := rp.Execute(context.Background(), func() error {
		callCount++
		return &AuthError{Message: "unauthorized"}
	})
	if callCount != 1 {
		t.Fatalf("expected exactly 1 call (no retry) for AuthError, got %d", callCount)
	}
	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected AuthError, got %T", err)
	}
}

func TestRetryPolicyNoRetryOnBlockedError(t *testing.T) {
	rp := DefaultRetryPolicy()
	callCount := 0
	err := rp.Execute(context.Background(), func() error {
		callCount++
		return &BlockedError{RiskScore: 0.9}
	})
	if callCount != 1 {
		t.Fatalf("expected exactly 1 call (no retry) for BlockedError, got %d", callCount)
	}
	var blockedErr *BlockedError
	if !errors.As(err, &blockedErr) {
		t.Fatalf("expected BlockedError, got %T", err)
	}
}

func TestRetryPolicyNoRetryOnClientError(t *testing.T) {
	rp := DefaultRetryPolicy()
	callCount := 0
	err := rp.Execute(context.Background(), func() error {
		callCount++
		return &AibimError{StatusCode: 400, Message: "bad request"}
	})
	if callCount != 1 {
		t.Fatalf("expected exactly 1 call (no retry) for 400 error, got %d", callCount)
	}
	var aibimErr *AibimError
	if !errors.As(err, &aibimErr) {
		t.Fatalf("expected AibimError, got %T", err)
	}
}

func TestRetryPolicyRetriesServerError(t *testing.T) {
	rp := &RetryPolicy{
		MaxRetries: 2,
		BaseDelay:  1 * time.Millisecond,
		MaxDelay:   5 * time.Millisecond,
	}
	callCount := 0
	err := rp.Execute(context.Background(), func() error {
		callCount++
		if callCount < 3 {
			return &AibimError{StatusCode: 500, Message: "server error"}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected success after retries, got %v", err)
	}
	if callCount != 3 {
		t.Fatalf("expected 3 calls (1 initial + 2 retries), got %d", callCount)
	}
}

func TestRetryPolicyRespectsContext(t *testing.T) {
	rp := &RetryPolicy{
		MaxRetries: 10,
		BaseDelay:  100 * time.Millisecond,
		MaxDelay:   1 * time.Second,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	err := rp.Execute(ctx, func() error {
		return &AibimError{StatusCode: 500, Message: "server error"}
	})
	if err == nil {
		t.Fatal("expected an error when context is cancelled")
	}
}
