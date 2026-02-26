package easylink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/turahe/easylink-go-sdk/easylink/types"
)

// TokenProvider returns a valid access token for API calls. Implementations should cache and refresh.
type TokenProvider interface {
	Token(ctx context.Context) (string, error)
}

// Client is the stateless, concurrency-safe HTTP client for EasyLink API.
// Supports dependency injection via Option and is reusable across microservices.
type Client struct {
	mu            sync.RWMutex
	baseURL       string
	apiKey        string
	appID         string
	appSecret     string
	httpClient    *http.Client
	signer        Signer
	tokenProvider TokenProvider
	middlewares   []Middleware
	retryPolicy   *RetryPolicy
}

// NewClient builds a Client. At least apiKey and privateKeyPEM (or signer) are required.
// For authenticated calls, provide TokenProvider (e.g. NewDefaultTokenProvider).
func NewClient(apiKey, appID, appSecret string, privateKeyPEM []byte, opts ...Option) (*Client, error) {
	signer, err := NewRSASigner(apiKey, privateKeyPEM)
	if err != nil {
		return nil, err
	}
	cfg := &Config{
		BaseURL:       Production.BaseURL(),
		AppKey:        apiKey,
		AppID:         appID,
		AppSecret:     appSecret,
		PrivateKeyPEM: string(privateKeyPEM),
		Environment:   Production,
		TokenPath:     Production.BaseURL() + Production.TokenPath(),
		HTTPClient:    &http.Client{Timeout: 30 * time.Second},
	}
	for _, o := range opts {
		o(cfg)
	}
	c := &Client{
		baseURL:     cfg.BaseURL,
		apiKey:      cfg.AppKey,
		appID:       cfg.AppID,
		appSecret:   cfg.AppSecret,
		httpClient:  cfg.HTTPClient,
		signer:      signer,
		middlewares: cfg.Middlewares,
		retryPolicy: cfg.RetryPolicy,
	}
	if cfg.HTTPClient != nil {
		transport := cfg.HTTPClient.Transport
		if transport == nil {
			transport = http.DefaultTransport
		}
		c.httpClient = &http.Client{
			Transport: Chain(transport, c.middlewares...),
			Timeout:   cfg.HTTPClient.Timeout,
		}
	}
	return c, nil
}

// NewClientWithSigner builds a Client with a custom Signer (e.g. for testing).
func NewClientWithSigner(apiKey string, signer Signer, opts ...Option) (*Client, error) {
	cfg := &Config{
		BaseURL:     Production.BaseURL(),
		AppKey:      apiKey,
		Environment: Production,
		HTTPClient:  &http.Client{Timeout: 30 * time.Second},
	}
	for _, o := range opts {
		o(cfg)
	}
	c := &Client{
		baseURL:     cfg.BaseURL,
		apiKey:      cfg.AppKey,
		httpClient:  cfg.HTTPClient,
		signer:      signer,
		middlewares: cfg.Middlewares,
		retryPolicy: cfg.RetryPolicy,
	}
	if cfg.HTTPClient != nil {
		transport := cfg.HTTPClient.Transport
		if transport == nil {
			transport = http.DefaultTransport
		}
		c.httpClient = &http.Client{
			Transport: Chain(transport, c.middlewares...),
			Timeout:   cfg.HTTPClient.Timeout,
		}
	}
	return c, nil
}

// SetTokenProvider sets the provider used for Bearer token (e.g. obtain access token).
func (c *Client) SetTokenProvider(p TokenProvider) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tokenProvider = p
}

// WithHTTPClient overrides the HTTP client (applies to new Client only; use Option when constructing).
func (c *Client) WithHTTPClient(client *http.Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if client != nil {
		transport := client.Transport
		if transport == nil {
			transport = http.DefaultTransport
		}
		c.httpClient = &http.Client{
			Transport: Chain(transport, c.middlewares...),
			Timeout:   client.Timeout,
		}
	}
}

// WithMiddleware appends a middleware (e.g. logging, tracing).
func (c *Client) WithMiddleware(m Middleware) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.middlewares = append(c.middlewares, m)
	transport := c.httpClient.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	c.httpClient = &http.Client{
		Transport: Chain(transport, c.middlewares...),
		Timeout:   c.httpClient.Timeout,
	}
}

// WithTimeout sets the HTTP client timeout.
func (c *Client) WithTimeout(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.httpClient = &http.Client{
		Transport: c.httpClient.Transport,
		Timeout:   d,
	}
}

// WithRetryPolicy sets retry policy for subsequent requests.
func (c *Client) WithRetryPolicy(p *RetryPolicy) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.retryPolicy = p
}

// WithEnvironment updates base URL to Sandbox or Production.
func (c *Client) WithEnvironment(env Environment) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.baseURL = env.BaseURL()
}

// BaseURL returns the current API base URL (e.g. for token provider).
func (c *Client) BaseURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.baseURL
}

// do executes an HTTP request with signature and optional Bearer token. Retries on 5xx if retryPolicy set.
func (c *Client) do(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	c.mu.RLock()
	baseURL, apiKey, signer, tokenProvider, retryPolicy, httpClient := c.baseURL, c.apiKey, c.signer, c.tokenProvider, c.retryPolicy, c.httpClient
	c.mu.RUnlock()

	u := baseURL + path
	logInfo("easylink request start", "method", method, "path", path)
	start := time.Now()

	var bodyBytes []byte
	var bodyMap map[string]interface{}
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(bodyBytes, &bodyMap); err != nil {
			bodyMap = nil
		}
	}
	sign, nonce, ts, err := signer.SignRequest(bodyMap, "", "")
	if err != nil {
		logError("easylink sign failed", "path", path, "error", err)
		return err
	}

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return err
	}
	if len(bodyBytes) > 0 {
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		req.ContentLength = int64(len(bodyBytes))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-EasyLink-AppKey", apiKey)
	req.Header.Set("X-EasyLink-Nonce", nonce)
	req.Header.Set("X-EasyLink-Timestamp", ts)
	req.Header.Set("X-EasyLink-Sign", sign)
	if tokenProvider != nil {
		tok, err := tokenProvider.Token(ctx)
		if err != nil {
			logError("easylink token failed", "path", path, "error", err)
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	var resp *http.Response
	doReq := func() (*http.Response, error) {
		return httpClient.Do(req)
	}
	if retryPolicy != nil {
		resp, err = DoWithRetry(retryPolicy, doReq)
	} else {
		resp, err = doReq()
	}
	if err != nil {
		logError("easylink request failed", "method", method, "path", path, "error", err)
		return err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	dur := time.Since(start)
	if resp.StatusCode >= 400 {
		logError("easylink response error", "method", method, "path", path, "status", resp.StatusCode, "duration_ms", dur.Milliseconds())
		apiErr := &APIError{
			HTTPStatus: resp.StatusCode,
			RawBody:    raw,
		}
		var envelope struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &envelope)
		apiErr.Code = fmt.Sprintf("%d", envelope.Code)
		apiErr.Message = envelope.Message
		if apiErr.Message == "" {
			apiErr.Message = fmt.Sprintf("HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
		}
		return apiErr
	}

	logInfo("easylink request ok", "method", method, "path", path, "status", resp.StatusCode, "duration_ms", dur.Milliseconds())

	if result != nil {
		var envelope struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return err
		}
		if envelope.Code != 0 {
			logError("easylink api code non-zero", "path", path, "code", envelope.Code, "message", envelope.Message)
			return &APIError{
				Code:    fmt.Sprintf("%d", envelope.Code),
				Message: envelope.Message,
				RawBody: raw,
			}
		}
		if len(envelope.Data) > 0 {
			if err := json.Unmarshal(envelope.Data, result); err != nil {
				// Some APIs put payload at top level; try full body
				if fallbackErr := json.Unmarshal(raw, result); fallbackErr != nil {
					return err
				}
			}
		} else {
			// No "data" key: try unmarshaling full response into result (e.g. { "code": 0, "balances": [] })
			if err := json.Unmarshal(raw, result); err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}

// doGet executes GET with query params. Signing uses only header params (no body).
func (c *Client) doGet(ctx context.Context, path string, query url.Values, result interface{}) error {
	c.mu.RLock()
	baseURL, apiKey, signer, tokenProvider, retryPolicy, httpClient := c.baseURL, c.apiKey, c.signer, c.tokenProvider, c.retryPolicy, c.httpClient
	c.mu.RUnlock()

	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	logInfo("easylink get start", "path", path)
	start := time.Now()

	sign, nonce, ts, err := signer.SignRequest(nil, "", "")
	if err != nil {
		logError("easylink sign failed", "path", path, "error", err)
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-EasyLink-AppKey", apiKey)
	req.Header.Set("X-EasyLink-Nonce", nonce)
	req.Header.Set("X-EasyLink-Timestamp", ts)
	req.Header.Set("X-EasyLink-Sign", sign)
	if tokenProvider != nil {
		tok, err := tokenProvider.Token(ctx)
		if err != nil {
			logError("easylink token failed", "path", path, "error", err)
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	var resp *http.Response
	doReq := func() (*http.Response, error) { return httpClient.Do(req) }
	if retryPolicy != nil {
		resp, err = DoWithRetry(retryPolicy, doReq)
	} else {
		resp, err = doReq()
	}
	if err != nil {
		logError("easylink get failed", "path", path, "error", err)
		return err
	}
	defer resp.Body.Close()
	fmt.Println(resp.Body)

	raw, _ := io.ReadAll(resp.Body)
	dur := time.Since(start)
	if resp.StatusCode >= 400 {
		logError("easylink get response error", "path", path, "status", resp.StatusCode, "duration_ms", dur.Milliseconds())
		apiErr := &APIError{HTTPStatus: resp.StatusCode, RawBody: raw}
		var envelope struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &envelope)
		apiErr.Code = fmt.Sprintf("%d", envelope.Code)
		apiErr.Message = envelope.Message
		if apiErr.Message == "" {
			apiErr.Message = fmt.Sprintf("HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
		}
		return apiErr
	}

	logInfo("easylink get ok", "path", path, "status", resp.StatusCode, "duration_ms", dur.Milliseconds())

	if result != nil {
		var envelope struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return err
		}
		if envelope.Code != 0 {
			logError("easylink get api code non-zero", "path", path, "code", envelope.Code, "message", envelope.Message)
			return &APIError{Code: fmt.Sprintf("%d", envelope.Code), Message: envelope.Message, RawBody: raw}
		}
		if len(envelope.Data) > 0 {
			if err := json.Unmarshal(envelope.Data, result); err != nil {
				if fallbackErr := json.Unmarshal(raw, result); fallbackErr != nil {
					return err
				}
			}
		} else {
			if err := json.Unmarshal(raw, result); err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}

// GetSupportedBankCode returns supported bank codes (GET /v2/data/supported-bank-code).
func (c *Client) GetSupportedBankCode(ctx context.Context) (*types.SupportedBankCodeResponse, error) {
	var out types.SupportedBankCodeResponse
	if err := c.doGet(ctx, "/v2/data/supported-bank-code", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSupportedInstCode returns supported institution codes (GET /v2/data/supported-inst-code).
func (c *Client) GetSupportedInstCode(ctx context.Context) (*types.SupportedInstCodeResponse, error) {
	var out types.SupportedInstCodeResponse
	if err := c.doGet(ctx, "/v2/data/supported-inst-code", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateDomesticTransfer calls POST /v2/transfer/create-domestic-transfer.
func (c *Client) CreateDomesticTransfer(ctx context.Context, req types.CreateDomesticTransferRequest) (*types.CreateDomesticTransferResponse, error) {
	var out types.CreateDomesticTransferResponse
	if err := c.do(ctx, http.MethodPost, "/v2/transfer/create-domestic-transfer", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateDomesticTransferOnline calls POST /v2/transfer/create-domestic-transfer-online.
func (c *Client) CreateDomesticTransferOnline(ctx context.Context, req types.CreateDomesticTransferOnlineRequest) (*types.CreateDomesticTransferOnlineResponse, error) {
	var out types.CreateDomesticTransferOnlineResponse
	if err := c.do(ctx, http.MethodPost, "/v2/transfer/create-domestic-transfer-online", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifyBankAccount calls POST /v2/transfer/verify-bank-account.
func (c *Client) VerifyBankAccount(ctx context.Context, req types.VerifyBankAccountRequest) (*types.VerifyBankAccountResponse, error) {
	var out types.VerifyBankAccountResponse
	if err := c.do(ctx, http.MethodPost, "/v2/transfer/verify-bank-account", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDomesticTransfer calls GET /transfer/get-domestic-transfer.
func (c *Client) GetDomesticTransfer(ctx context.Context, referenceID string) (*types.GetDomesticTransferResponse, error) {
	q := url.Values{}
	q.Set("reference_id", referenceID)
	var out types.GetDomesticTransferResponse
	if err := c.doGet(ctx, "/transfer/get-domestic-transfer", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRemittanceList calls GET /transfer/get-remittance-list.
func (c *Client) GetRemittanceList(ctx context.Context, filter types.RemittanceFilter) (*types.RemittanceListResponse, error) {
	q := url.Values{}
	if filter.Page > 0 {
		q.Set("page", fmt.Sprintf("%d", filter.Page))
	}
	if filter.PageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", filter.PageSize))
	}
	if filter.StartTime != "" {
		q.Set("start_time", filter.StartTime)
	}
	if filter.EndTime != "" {
		q.Set("end_time", filter.EndTime)
	}
	if filter.ReferenceID != "" {
		q.Set("reference_id", filter.ReferenceID)
	}
	if filter.State != nil {
		q.Set("state", fmt.Sprintf("%d", *filter.State))
	}
	var out types.RemittanceListResponse
	if err := c.doGet(ctx, "/transfer/get-remittance-list", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBalances calls GET /finance-account/balances.
func (c *Client) GetBalance(ctx context.Context) (*types.BalanceResponse, error) {
	var out types.BalanceResponse
	if err := c.doGet(ctx, "/finance-account/balances", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
