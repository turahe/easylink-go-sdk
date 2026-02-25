package easylink

import (
	"net/http"
	"time"
)

// Config holds SDK configuration. Use Option funcs to build.
type Config struct {
	BaseURL       string
	AppKey        string
	AppID         string
	AppSecret     string
	PrivateKeyPEM string
	HTTPClient    *http.Client
	Environment   Environment
	TokenPath     string
	RetryPolicy   *RetryPolicy
	Middlewares   []Middleware
}

// Option configures the Client.
type Option func(*Config)

// WithHTTPClient sets a custom *http.Client (e.g. for TLS, timeouts).
func WithHTTPClient(c *http.Client) Option {
	return func(cfg *Config) {
		cfg.HTTPClient = c
	}
}

// WithTimeout sets request timeout on the default client.
func WithTimeout(d time.Duration) Option {
	return func(cfg *Config) {
		if cfg.HTTPClient == nil {
			cfg.HTTPClient = &http.Client{Timeout: d}
		} else {
			cfg.HTTPClient.Timeout = d
		}
	}
}

// WithMiddleware appends a middleware (e.g. logging, tracing).
func WithMiddleware(m Middleware) Option {
	return func(cfg *Config) {
		cfg.Middlewares = append(cfg.Middlewares, m)
	}
}

// WithRetryPolicy sets retry strategy (retry on 5xx/timeout).
func WithRetryPolicy(p *RetryPolicy) Option {
	return func(cfg *Config) {
		cfg.RetryPolicy = p
	}
}

// WithEnvironment sets Sandbox or Production (base URL and token path).
func WithEnvironment(env Environment) Option {
	return func(cfg *Config) {
		cfg.Environment = env
		cfg.BaseURL = env.BaseURL()
		cfg.TokenPath = env.BaseURL() + env.TokenPath()
	}
}
