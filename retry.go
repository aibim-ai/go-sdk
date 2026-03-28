package aibim

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"time"
)

// RetryPolicy configures exponential backoff with jitter for transient errors.
type RetryPolicy struct {
	// MaxRetries is the maximum number of attempts (excluding the initial call).
	MaxRetries int
	// BaseDelay is the initial backoff duration.
	BaseDelay time.Duration
	// MaxDelay caps the backoff duration.
	MaxDelay time.Duration
}

// DefaultRetryPolicy returns a sensible default retry policy.
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxRetries: 3,
		BaseDelay:  500 * time.Millisecond,
		MaxDelay:   10 * time.Second,
	}
}

// Execute runs fn with retries. It retries on RateLimitError and AibimError
// with status >= 500. AuthError and BlockedError are never retried.
func (r *RetryPolicy) Execute(ctx context.Context, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt <= r.MaxRetries; attempt++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		// Never retry auth or blocked errors.
		var authErr *AuthError
		if errors.As(lastErr, &authErr) {
			return lastErr
		}
		var blockedErr *BlockedError
		if errors.As(lastErr, &blockedErr) {
			return lastErr
		}

		// Determine backoff duration.
		var wait time.Duration
		var rateLimitErr *RateLimitError
		if errors.As(lastErr, &rateLimitErr) {
			wait = rateLimitErr.RetryAfter
			if wait == 0 {
				wait = r.backoff(attempt)
			}
		} else {
			var aibimErr *AibimError
			if errors.As(lastErr, &aibimErr) && aibimErr.StatusCode < 500 {
				// Client errors other than rate-limit are not retried.
				return lastErr
			}
			wait = r.backoff(attempt)
		}

		if attempt == r.MaxRetries {
			break
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return lastErr
}

// backoff computes the delay for a given attempt using exponential backoff with jitter.
func (r *RetryPolicy) backoff(attempt int) time.Duration {
	delay := float64(r.BaseDelay) * math.Pow(2, float64(attempt))
	if delay > float64(r.MaxDelay) {
		delay = float64(r.MaxDelay)
	}
	// Add jitter: 50–100% of computed delay.
	jitter := delay*0.5 + delay*0.5*rand.Float64() //nolint:gosec // jitter does not need crypto rand
	return time.Duration(jitter)
}
