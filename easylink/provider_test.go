package easylink

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/turahe/easylink-go-sdk/provider"
)

func TestEasyLinkTransferProvider_VerifyAccount_NilRequest(t *testing.T) {
	client, err := NewClientWithSigner("key", &mockSigner{}, WithEnvironment(Sandbox))
	if err != nil {
		t.Fatalf("NewClientWithSigner: %v", err)
	}
	tp := NewTransferProvider(client)
	_, err = tp.VerifyAccount(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for nil request")
	}
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "NIL_REQUEST" {
		t.Errorf("expected NIL_REQUEST APIError, got %v", err)
	}
}

func TestEasyLinkTransferProvider_CreateTransfer_NilRequest(t *testing.T) {
	client, err := NewClientWithSigner("key", &mockSigner{}, WithEnvironment(Sandbox))
	if err != nil {
		t.Fatalf("NewClientWithSigner: %v", err)
	}
	tp := NewTransferProvider(client)
	_, err = tp.CreateTransfer(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for nil request")
	}
	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "NIL_REQUEST" {
		t.Errorf("expected NIL_REQUEST APIError, got %v", err)
	}
}

func TestEasyLinkTransferProvider_GetBalance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/finance-account/balances" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    0,
			"message": "",
			"data": map[string]interface{}{
				"amount": 1000000,
			},
		})
	}))
	defer server.Close()

	client, err := NewClientWithSigner("key", &mockSigner{},
		WithEnvironment(Sandbox),
		WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("NewClientWithSigner: %v", err)
	}
	// Override base URL to hit test server
	client.mu.Lock()
	client.baseURL = server.URL
	client.mu.Unlock()

	tp := NewTransferProvider(client)
	bal, err := tp.GetBalance(context.Background())
	if err != nil {
		t.Fatalf("GetBalance: %v", err)
	}
	if bal.Amount != 1000000 {
		t.Errorf("balance Amount = %d, want 1000000", bal.Amount)
	}
}

func TestEasyLinkTransferProvider_VerifyAccount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/transfer/verify-bank-account" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    0,
			"message": "",
			"data": map[string]interface{}{
				"bank_account_number": "888801000157508",
				"bank_account_name":   "RAIDY WIJAYA",
			},
		})
	}))
	defer server.Close()

	client, err := NewClientWithSigner("key", &mockSigner{},
		WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("NewClientWithSigner: %v", err)
	}
	client.mu.Lock()
	client.baseURL = server.URL
	client.mu.Unlock()

	tp := NewTransferProvider(client)
	resp, err := tp.VerifyAccount(context.Background(), &provider.VerifyAccountRequest{
		BankCode:      "014",
		AccountNumber: "123",
	})
	if err != nil {
		t.Fatalf("VerifyAccount: %v", err)
	}
	if resp.BankAccountName != "RAIDY WIJAYA" || resp.BankAccountNumber != "888801000157508" || !resp.Valid {
		t.Errorf("resp = %+v", resp)
	}
}

// mockSigner implements Signer for tests (no real crypto).
type mockSigner struct{}

func (m *mockSigner) SignRequest(body map[string]interface{}, nonce, timestampMs string) (sign string, nonceOut, timestampOut string, err error) {
	if nonce == "" {
		nonce = "mock-nonce"
	}
	if timestampMs == "" {
		timestampMs = "1234567890000"
	}
	return "mock-signature", nonce, timestampMs, nil
}
