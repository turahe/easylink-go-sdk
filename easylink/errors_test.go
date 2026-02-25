package easylink

import (
	"errors"
	"strings"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	t.Run("with_http_status", func(t *testing.T) {
		e := &APIError{Code: "E001", Message: "bad request", HTTPStatus: 400}
		s := e.Error()
		if s == "" || !strings.Contains(s, "E001") || !strings.Contains(s, "400") {
			t.Errorf("Error() = %q, want something containing code and status", s)
		}
	})
	t.Run("without_http_status", func(t *testing.T) {
		e := &APIError{Code: "E002", Message: "invalid key"}
		s := e.Error()
		if s == "" || !strings.Contains(s, "E002") {
			t.Errorf("Error() = %q", s)
		}
	})
}

func TestAPIError_IsRetryable(t *testing.T) {
	tests := []struct {
		name       string
		HTTPStatus int
		want       bool
	}{
		{"5xx", 500, true},
		{"502", 502, true},
		{"599", 599, true},
		{"408 timeout", 408, true},
		{"4xx", 400, false},
		{"404", 404, false},
		{"0", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &APIError{HTTPStatus: tt.HTTPStatus}
			if got := e.IsRetryable(); got != tt.want {
				t.Errorf("IsRetryable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrInvalidPrivateKey(t *testing.T) {
	if ErrInvalidPrivateKey == nil {
		t.Fatal("ErrInvalidPrivateKey must not be nil")
	}
	if ErrInvalidPrivateKey.Code != "INVALID_PRIVATE_KEY" || ErrInvalidPrivateKey.Message == "" {
		t.Errorf("ErrInvalidPrivateKey = %+v", ErrInvalidPrivateKey)
	}
	var err error = ErrInvalidPrivateKey
	if !errors.Is(err, ErrInvalidPrivateKey) {
		t.Error("errors.Is(err, ErrInvalidPrivateKey) should be true when err is ErrInvalidPrivateKey")
	}
}
