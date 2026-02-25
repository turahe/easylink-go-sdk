package easylink

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"testing"
)

func TestNewRSASigner_InvalidPEM(t *testing.T) {
	tests := []struct {
		name string
		pem  []byte
	}{
		{"empty", nil},
		{"garbage", []byte("not pem")},
		{"wrong type", pemEncode("PUBLIC KEY", []byte("x"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewRSASigner("appkey", tt.pem)
			if err == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(err, ErrInvalidPrivateKey) {
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.Code != "INVALID_PRIVATE_KEY" {
					t.Errorf("expected ErrInvalidPrivateKey or APIError INVALID_PRIVATE_KEY, got %v", err)
				}
			}
		})
	}
}

func TestNewRSASigner_ValidKey(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})
	signer, err := NewRSASigner("my-app-key", pemBytes)
	if err != nil {
		t.Fatalf("NewRSASigner: %v", err)
	}
	if signer == nil {
		t.Fatal("signer is nil")
	}
	// Sign with body
	body := map[string]interface{}{
		"reference_id": "ref1",
		"amount":       float64(1000),
	}
	sign, nonce, ts, err := signer.SignRequest(body, "", "")
	if err != nil {
		t.Fatalf("SignRequest: %v", err)
	}
	if sign == "" || nonce == "" || ts == "" {
		t.Errorf("sign=%q nonce=%q ts=%q", sign, nonce, ts)
	}
	// Sign with nil body (GET)
	sign2, nonce2, ts2, err := signer.SignRequest(nil, "fixed-nonce", "1234567890000")
	if err != nil {
		t.Fatalf("SignRequest(nil body): %v", err)
	}
	if sign2 == "" {
		t.Error("sign empty for GET")
	}
	if nonce2 != "fixed-nonce" || ts2 != "1234567890000" {
		t.Errorf("nonce=%q ts=%q", nonce2, ts2)
	}
}

func TestNewRSASigner_PKCS8(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("MarshalPKCS8: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	})
	signer, err := NewRSASigner("key", pemBytes)
	if err != nil {
		t.Fatalf("NewRSASigner: %v", err)
	}
	if signer == nil {
		t.Fatal("signer is nil")
	}
	_, _, _, err = signer.SignRequest(nil, "n", "1")
	if err != nil {
		t.Fatalf("SignRequest: %v", err)
	}
}

func pemEncode(typ string, b []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b})
}

func TestParseEasyLinkPublicKey_Invalid(t *testing.T) {
	_, err := ParseEasyLinkPublicKey([]byte("not pem"))
	if err == nil {
		t.Fatal("expected error")
	}
	_, err = ParseEasyLinkPublicKey(pemEncode("RSA PRIVATE KEY", []byte("x")))
	if err == nil {
		t.Fatal("expected error for wrong PEM type")
	}
}

func TestVerifyCallbackSignature_RoundTrip(t *testing.T) {
	// Simulate EasyLink: sign with private key; we verify with public key.
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	pubPEM := pemEncode("PUBLIC KEY", pubDER)

	pubKey, err := ParseEasyLinkPublicKey(pubPEM)
	if err != nil {
		t.Fatalf("ParseEasyLinkPublicKey: %v", err)
	}

	appKey := "test-app-key"
	timestamp := "1234567890000"
	body := map[string]interface{}{
		"reference_id": "R123",
		"state":        7,
	}

	// Build the same string VerifyCallbackSignature builds (no Nonce for callback)
	params := make(map[string]string)
	params["X-EasyLink-AppKey"] = appKey
	params["X-EasyLink-Timestamp"] = timestamp
	flattenBody(params, "", body)
	originStr := buildOriginStringNoEscape(params)
	signStr := appKey + originStr + appKey

	hash := sha256.Sum256([]byte(signStr))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, hash[:])
	if err != nil {
		t.Fatalf("SignPKCS1v15: %v", err)
	}
	headerSignBase64 := base64.StdEncoding.EncodeToString(sig)

	ok, err := VerifyCallbackSignature(appKey, timestamp, body, headerSignBase64, pubKey)
	if err != nil {
		t.Fatalf("VerifyCallbackSignature: %v", err)
	}
	if !ok {
		t.Error("VerifyCallbackSignature expected true")
	}

	// Tampered body should fail
	ok, _ = VerifyCallbackSignature(appKey, timestamp, map[string]interface{}{"reference_id": "other"}, headerSignBase64, pubKey)
	if ok {
		t.Error("expected verification to fail for tampered body")
	}

	// Nil public key
	_, err = VerifyCallbackSignature(appKey, timestamp, body, headerSignBase64, nil)
	if err == nil {
		t.Error("expected error for nil public key")
	}
}
