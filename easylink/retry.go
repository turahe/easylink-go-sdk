package easylink

import (
	"net/http"
	"time"
)

// RetryPolicy configures retry behavior. Retry only on 5xx and timeout.
type RetryPolicy struct {
	MaxAttempts    int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	Multiplier     float64
}

// DefaultRetryPolicy returns a reasonable default (3 attempts, exponential backoff).
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts:    3,
		InitialBackoff: 500 * time.Millisecond,
		MaxBackoff:     10 * time.Second,
		Multiplier:     2.0,
	}
}

// IsRetryableStatus returns true for 5xx and 408 (timeout).
func IsRetryableStatus(code int) bool {
	return (code >= 500 && code < 600) || code == 408
}

// Backoff returns the delay for the given attempt (0-based). Caps at MaxBackoff.
func (p *RetryPolicy) Backoff(attempt int) time.Duration {
	if p == nil || attempt <= 0 {
		return 0
	}
	d := p.InitialBackoff
	for i := 1; i < attempt; i++ {
		d = time.Duration(float64(d) * p.Multiplier)
		if d > p.MaxBackoff {
			return p.MaxBackoff
		}
	}
	if d > p.MaxBackoff {
		return p.MaxBackoff
	}
	return d
}

// DoWithRetry runs do() and retries on retryable errors (5xx, timeout).
// It does not parse response body; the caller (e.g. client) should use APIError.IsRetryable() or status code.
func DoWithRetry(policy *RetryPolicy, do func() (*http.Response, error)) (*http.Response, error) {
	if policy == nil {
		return do()
	}
	var lastErr error
	for attempt := 0; attempt <= policy.MaxAttempts; attempt++ {
		resp, err := do()
		if err != nil {
			lastErr = err
			if attempt < policy.MaxAttempts && isRetryableErr(err) {
				backoff := policy.Backoff(attempt + 1)
				logInfo("easylink retry after error", "attempt", attempt+1, "max_attempts", policy.MaxAttempts, "backoff_ms", backoff.Milliseconds(), "error", err)
				time.Sleep(backoff)
				continue
			}
			return nil, err
		}
		if attempt < policy.MaxAttempts && IsRetryableStatus(resp.StatusCode) {
			_ = resp.Body.Close()
			backoff := policy.Backoff(attempt + 1)
			logInfo("easylink retry after status", "attempt", attempt+1, "status", resp.StatusCode, "backoff_ms", backoff.Milliseconds())
			time.Sleep(backoff)
			continue
		}
		return resp, nil
	}
	return nil, lastErr
}

func isRetryableErr(err error) bool {
	// Timeout and temporary network errors
	if err == nil {
		return false
	}
	type temporary interface{ Temporary() bool }
	type timeout interface{ Timeout() bool }
	if t, ok := err.(timeout); ok && t.Timeout() {
		return true
	}
	if t, ok := err.(temporary); ok && t.Temporary() {
		return true
	}
	return false
}
