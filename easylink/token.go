package easylink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// DefaultTokenProvider obtains and caches access token from EasyLink token endpoint.
// Token is valid for 10 minutes (per doc). Thread-safe.
type DefaultTokenProvider struct {
	mu         sync.Mutex
	baseURL    string
	tokenPath  string
	appID      string
	appSecret  string
	httpClient *http.Client
	token      string
	expiresAt  time.Time
}

// NewDefaultTokenProvider creates a token provider that calls the Obtain Access Token endpoint.
// Pass full token URL as tokenPath (e.g. env.BaseURL()+env.TokenPath() → http://sandbox.easylink.id:9080/get-access-token).
// Request: POST with JSON body {"app_id": "...", "app_secret": "..."}.
func NewDefaultTokenProvider(baseURL, tokenPath, appID, appSecret string, httpClient *http.Client) *DefaultTokenProvider {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &DefaultTokenProvider{
		baseURL:    baseURL,
		tokenPath:  tokenPath,
		appID:      appID,
		appSecret:  appSecret,
		httpClient: httpClient,
	}
}

// Token returns a valid access token, refreshing if expired or missing.
func (p *DefaultTokenProvider) Token(ctx context.Context) (string, error) {
	p.mu.Lock()
	if p.token != "" && time.Now().Before(p.expiresAt) {
		tok := p.token
		p.mu.Unlock()
		logDebug("easylink token cache hit")
		return tok, nil
	}
	p.mu.Unlock()

	logInfo("easylink token fetch")
	tok, expires, err := p.fetchToken(ctx)
	if err != nil {
		logError("easylink token fetch failed", "error", err)
		return "", err
	}

	p.mu.Lock()
	p.token = tok
	p.expiresAt = expires
	p.mu.Unlock()
	logInfo("easylink token fetched", "expires_in_min", int(time.Until(expires).Minutes()))
	return tok, nil
}

func (p *DefaultTokenProvider) fetchToken(ctx context.Context) (token string, expiresAt time.Time, err error) {
	// EasyLink: POST /get-access-token with {"app_id", "app_secret"}
	body := map[string]string{
		"app_id":     p.appID,
		"app_secret": p.appSecret,
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenPath, bytes.NewReader(raw))
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", time.Time{}, err
	}
	defer resp.Body.Close()

	var out struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", time.Time{}, err
	}
	if out.Code != 0 {
		return "", time.Time{}, &APIError{
			Code:    fmt.Sprintf("%d", out.Code),
			Message: out.Message,
		}
	}

	// EasyLink /get-access-token returns data as a string (the token); some APIs return { access_token, expires_in }.
	var accessToken string
	var expiresIn int64
	if len(out.Data) > 0 && out.Data[0] == '"' {
		if err := json.Unmarshal(out.Data, &accessToken); err != nil {
			return "", time.Time{}, err
		}
		expiresIn = 600 // doc: token valid 10 minutes
	} else {
		var data struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int64  `json:"expires_in"`
		}
		if err := json.Unmarshal(out.Data, &data); err != nil {
			return "", time.Time{}, err
		}
		accessToken = data.AccessToken
		expiresIn = data.ExpiresIn
	}
	if accessToken == "" {
		return "", time.Time{}, &APIError{Code: "NO_TOKEN", Message: "empty access_token in response"}
	}

	expires := time.Now().Add(time.Duration(expiresIn) * time.Second)
	if expiresIn > 60 {
		expires = time.Now().Add(time.Duration(expiresIn-60) * time.Second)
	}
	return accessToken, expires, nil
}
