package easylink

import (
	"bytes"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestIsRetryableStatus(t *testing.T) {
	tests := []struct {
		code int
		want bool
	}{
		{500, true},
		{502, true},
		{599, true},
		{408, true},
		{400, false},
		{404, false},
		{200, false},
	}
	for _, tt := range tests {
		if got := IsRetryableStatus(tt.code); got != tt.want {
			t.Errorf("IsRetryableStatus(%d) = %v, want %v", tt.code, got, tt.want)
		}
	}
}

func TestRetryPolicy_Backoff(t *testing.T) {
	policy := &RetryPolicy{
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     1 * time.Second,
		Multiplier:     2.0,
	}
	if d := policy.Backoff(0); d != 0 {
		t.Errorf("Backoff(0) = %v, want 0", d)
	}
	if d := policy.Backoff(1); d != 100*time.Millisecond {
		t.Errorf("Backoff(1) = %v, want 100ms", d)
	}
	if d := policy.Backoff(2); d != 200*time.Millisecond {
		t.Errorf("Backoff(2) = %v, want 200ms", d)
	}
	if policy.Backoff(20) > policy.MaxBackoff {
		t.Errorf("Backoff(20) should be capped at MaxBackoff")
	}
	// nil policy
	if d := (*RetryPolicy)(nil).Backoff(1); d != 0 {
		t.Errorf("nil policy Backoff(1) = %v, want 0", d)
	}
}

func TestDefaultRetryPolicy(t *testing.T) {
	p := DefaultRetryPolicy()
	if p == nil {
		t.Fatal("DefaultRetryPolicy() returned nil")
	}
	if p.MaxAttempts != 3 {
		t.Errorf("MaxAttempts = %d, want 3", p.MaxAttempts)
	}
	if p.InitialBackoff != 500*time.Millisecond {
		t.Errorf("InitialBackoff = %v", p.InitialBackoff)
	}
}

func TestDoWithRetry_NilPolicy(t *testing.T) {
	called := false
	resp, err := DoWithRetry(nil, func() (*http.Response, error) {
		called = true
		return &http.Response{StatusCode: 200}, nil
	})
	if err != nil {
		t.Fatalf("DoWithRetry(nil, ...) err = %v", err)
	}
	if !called {
		t.Error("do() was not called")
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d", resp.StatusCode)
	}
}

func TestDoWithRetry_SuccessFirstTry(t *testing.T) {
	policy := DefaultRetryPolicy()
	calls := 0
	resp, err := DoWithRetry(policy, func() (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200}, nil
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d", resp.StatusCode)
	}
}

func TestDoWithRetry_RetryThenSuccess(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:    2,
		InitialBackoff: 1 * time.Millisecond,
		MaxBackoff:     10 * time.Millisecond,
		Multiplier:     2,
	}
	calls := 0
	resp, err := DoWithRetry(policy, func() (*http.Response, error) {
		calls++
		if calls < 2 {
			return &http.Response{StatusCode: 502, Body: io.NopCloser(bytes.NewReader(nil))}, nil
		}
		return &http.Response{StatusCode: 200}, nil
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d", resp.StatusCode)
	}
}

func TestDoWithRetry_ExhaustRetries(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:    2,
		InitialBackoff: 1 * time.Millisecond,
		MaxBackoff:     5 * time.Millisecond,
		Multiplier:     2,
	}
	calls := 0
	resp, err := DoWithRetry(policy, func() (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 503, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})
	if err != nil {
		t.Fatalf("unexpected err = %v", err)
	}
	if resp == nil {
		t.Fatal("resp is nil")
	}
	if resp.StatusCode != 503 {
		t.Errorf("StatusCode = %d", resp.StatusCode)
	}
	// Should have tried 3 times (0, 1, 2 then give up and return last response)
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}
