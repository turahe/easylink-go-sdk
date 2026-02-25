package easylink

import (
	"net/http"
	"testing"
)

func TestChain_NilBase(t *testing.T) {
	r := Chain(nil)
	if r == nil {
		t.Fatal("Chain(nil) should use DefaultTransport")
	}
}

func TestChain_NoMiddlewares(t *testing.T) {
	base := http.DefaultTransport
	r := Chain(base)
	if r != base {
		t.Error("Chain(base) with no middlewares should return base")
	}
}

func TestChain_WithNoopMiddleware(t *testing.T) {
	base := http.DefaultTransport
	r := Chain(base, NoopMiddleware())
	if r == nil {
		t.Fatal("Chain should not return nil")
	}
	// NoopMiddleware returns next as-is, so RoundTrip should delegate to base
	req, _ := http.NewRequest(http.MethodGet, "http://example.com", nil)
	// We don't actually run the request; just ensure Chain builds without panic
	_ = r
	_ = req
}

func TestNoopMiddleware(t *testing.T) {
	m := NoopMiddleware()
	if m == nil {
		t.Fatal("NoopMiddleware() must not return nil")
	}
	base := RoundTripperFunc(func(*http.Request) (*http.Response, error) { return nil, nil })
	wrapped := m(base)
	if wrapped == nil {
		t.Error("NoopMiddleware should return non-nil RoundTripper")
	}
}
