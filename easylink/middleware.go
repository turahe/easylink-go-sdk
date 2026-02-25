package easylink

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// SlogMiddleware returns a Middleware that logs each request and response (method, path, status, duration)
// using the given *slog.Logger. Does not log request/response bodies (to avoid leaking secrets).
func SlogMiddleware(logger *slog.Logger) Middleware {
	if logger == nil {
		return NoopMiddleware()
	}
	return func(next RoundTripper) RoundTripper {
		return RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			start := time.Now()
			method := req.Method
			path := req.URL.Path
			resp, err := next.RoundTrip(req)
			dur := time.Since(start)
			if err != nil {
				logger.LogAttrs(req.Context(), slog.LevelError, "easylink request failed",
					slog.String("method", method),
					slog.String("path", path),
					slog.Duration("duration", dur),
					slog.Any("error", err))
				return nil, err
			}
			logger.LogAttrs(req.Context(), slog.LevelInfo, "easylink request",
				slog.String("method", method),
				slog.String("path", path),
				slog.Int("status", resp.StatusCode),
				slog.Duration("duration", dur))
			return resp, nil
		})
	}
}

// Middleware wraps an HTTP round trip. Use for logging, tracing, metrics.
// Next must be called to execute the chain and return the response.
type Middleware func(next RoundTripper) RoundTripper

// RoundTripper is the same as http.RoundTripper but allows wrapping without import cycle.
type RoundTripper interface {
	RoundTrip(*http.Request) (*http.Response, error)
}

// RoundTripperFunc adapts a function to RoundTripper.
type RoundTripperFunc func(*http.Request) (*http.Response, error)

func (f RoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// RequestContextKey is a type for context keys used by middlewares (e.g. trace ID).
type RequestContextKey string

const (
	// KeyRequestID can be set by middleware for correlation.
	KeyRequestID RequestContextKey = "request_id"
)

// Chain returns a RoundTripper that runs all middlewares around base.
func Chain(base http.RoundTripper, middlewares ...Middleware) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	r := base
	for i := len(middlewares) - 1; i >= 0; i-- {
		r = middlewares[i](r)
	}
	return r
}

// NoopMiddleware returns a middleware that just calls next (for tests or default).
func NoopMiddleware() Middleware {
	return func(next RoundTripper) RoundTripper {
		return next
	}
}

// ObservabilityMiddleware allows injecting a hook that receives request and response (or error).
// Do not log sensitive body in production; use for tracing/metrics only.
type ObservabilityMiddleware struct {
	OnRequest  func(ctx context.Context, req *http.Request)
	OnResponse func(ctx context.Context, req *http.Request, resp *http.Response, err error)
}

// Middleware returns a Middleware that calls the hooks.
func (o *ObservabilityMiddleware) Middleware() Middleware {
	return func(next RoundTripper) RoundTripper {
		return RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			ctx := req.Context()
			if o != nil && o.OnRequest != nil {
				o.OnRequest(ctx, req)
			}
			resp, err := next.RoundTrip(req)
			if o != nil && o.OnResponse != nil {
				o.OnResponse(ctx, req, resp, err)
			}
			return resp, err
		})
	}
}
