package easylink

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Signer generates request signatures per EasyLink spec (doc-5864588):
// Params = common (X-EasyLink-AppKey, Nonce, Timestamp) + business (body).
// Sort by ASCII, concat key=urlencode(value)&, then sign(appKey + originStr + appKey) with RSA-SHA256, Base64.
type Signer interface {
	// SignRequest produces X-EasyLink-Sign for the given body (nil/empty for GET).
	// nonce and timestampMs are optional; if empty, SignRequest may generate them.
	SignRequest(body map[string]interface{}, nonce, timestampMs string) (sign string, nonceOut, timestampOut string, err error)
}

// RSASigner implements Signer using RSA private key (PKCS#1 or PKCS#8).
type RSASigner struct {
	appKey     string
	privateKey *rsa.PrivateKey
}

// NewRSASigner creates a signer from App Key and PEM-encoded private key.
// Supports "RSA PRIVATE KEY" (PKCS#1) and "PRIVATE KEY" (PKCS#8).
func NewRSASigner(appKey string, privateKeyPEM []byte) (*RSASigner, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, ErrInvalidPrivateKey
	}
	var key *rsa.PrivateKey
	switch block.Type {
	case "RSA PRIVATE KEY":
		k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		key = k
	case "PRIVATE KEY":
		k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		var ok bool
		key, ok = k.(*rsa.PrivateKey)
		if !ok {
			return nil, ErrInvalidPrivateKey
		}
	default:
		return nil, ErrInvalidPrivateKey
	}
	return &RSASigner{appKey: appKey, privateKey: key}, nil
}

// SignRequest implements Signer. Generates nonce and timestamp if not provided.
func (s *RSASigner) SignRequest(body map[string]interface{}, nonce, timestampMs string) (sign string, nonceOut, timestampOut string, err error) {
	if nonce == "" {
		nonce = uuid.New().String()
	}
	if timestampMs == "" {
		timestampMs = fmt.Sprintf("%d", time.Now().UnixMilli())
	}
	nonceOut = nonce
	timestampOut = timestampMs

	params := make(map[string]string)
	params["X-EasyLink-AppKey"] = s.appKey
	params["X-EasyLink-Nonce"] = nonce
	params["X-EasyLink-Timestamp"] = timestampMs
	if body != nil {
		flattenBody(params, "", body)
	}

	originStr := buildOriginString(params)
	signStr := s.appKey + originStr + s.appKey

	hash := sha256.Sum256([]byte(signStr))
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.privateKey, crypto.SHA256, hash[:])
	if err != nil {
		logError("easylink sign PKCS1v15 failed", "error", err)
		return "", "", "", err
	}
	logDebug("easylink request signed", "nonce", nonceOut)
	return base64.StdEncoding.EncodeToString(sig), nonceOut, timestampOut, nil
}

func flattenBody(dst map[string]string, prefix string, v interface{}) {
	if v == nil {
		return
	}
	// Only flatten maps; primitives and arrays are stringified per doc (numbers as string, etc.)
	switch m := v.(type) {
	case map[string]interface{}:
		for k, val := range m {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			flattenBody(dst, key, val)
		}
	case map[string]string:
		for k, val := range m {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			dst[key] = val
		}
	default:
		if prefix != "" {
			dst[prefix] = stringValue(v)
		}
	}
}

func stringValue(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return fmt.Sprintf("%.0f", x)
	case int:
		return fmt.Sprintf("%d", x)
	case int64:
		return fmt.Sprintf("%d", x)
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func buildOriginString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(params[k]))
	}
	return b.String()
}

// buildOriginStringNoEscape builds key=value&... without URL-encoding values.
// Used for callback verification per EasyLink doc (verification side does not use urlencode).
func buildOriginStringNoEscape(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(params[k])
	}
	return b.String()
}

// ParseEasyLinkPublicKey decodes EasyLink's PEM-encoded public key (used to verify callbacks).
// PEM type must be "PUBLIC KEY" (PKIX).
func ParseEasyLinkPublicKey(pemBytes []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidPublicKey
	}
	if block.Type != "PUBLIC KEY" {
		return nil, ErrInvalidPublicKey
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, ErrInvalidPublicKey
	}
	return rsaPub, nil
}

// VerifyCallbackSignature verifies the X-EasyLink-Sign header on EasyLink callbacks.
// Callbacks use X-EasyLink-AppKey and X-EasyLink-Timestamp (no Nonce). Body is the callback JSON payload.
// publicKey is EasyLink's public key (from ParseEasyLinkPublicKey).
// Returns true if the signature is valid.
func VerifyCallbackSignature(appKey, timestamp string, body map[string]interface{}, headerSignBase64 string, publicKey *rsa.PublicKey) (bool, error) {
	if publicKey == nil {
		return false, ErrInvalidPublicKey
	}
	params := make(map[string]string)
	params["X-EasyLink-AppKey"] = appKey
	params["X-EasyLink-Timestamp"] = timestamp
	if body != nil {
		flattenBody(params, "", body)
	}
	originStr := buildOriginStringNoEscape(params)
	signStr := appKey + originStr + appKey

	decodedSig, err := base64.StdEncoding.DecodeString(headerSignBase64)
	if err != nil {
		logError("easylink callback verify base64 decode failed", "error", err)
		return false, err
	}

	hash := sha256.Sum256([]byte(signStr))
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hash[:], decodedSig)
	if err != nil {
		logError("easylink callback verify failed", "error", err)
		return false, err
	}
	logInfo("easylink callback signature verified")
	return true, nil
}
