package easylink

import "fmt"

// APIError represents a structured error from the EasyLink API.
// Use Code and HTTPStatus for retry/alert logic; RawBody for debugging.
type APIError struct {
	Code       string // API/business error code (e.g. "10500003")
	Message    string // Human-readable message from API or StandardMessage() when known
	HTTPStatus int    // HTTP status code (0 if not from HTTP)
	RawBody    []byte // Raw response body for debugging
}

// StandardMessage returns the official EasyLink description for a known code, or empty string.
// Use when API returns a code but message is empty, or to normalize known errors.
func (e *APIError) StandardMessage() string {
	if e == nil {
		return ""
	}
	return EasyLinkErrorMessages[e.Code]
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	msg := e.Message
	if msg == "" {
		msg = e.StandardMessage()
	}
	if msg == "" {
		msg = "unknown error"
	}
	if e.HTTPStatus > 0 {
		return fmt.Sprintf("easylink api error: code=%s message=%s http_status=%d", e.Code, msg, e.HTTPStatus)
	}
	return fmt.Sprintf("easylink api error: code=%s message=%s", e.Code, msg)
}

// EasyLinkErrorMessages are official descriptions for known API error codes.
// Code is the string form (e.g. "10500003"). Use APIError.StandardMessage() to resolve.
var EasyLinkErrorMessages = map[string]string{
	"-1":         "API service unavailable or internal server error",
	"10500003":   "Invalid Field Format beneficiaryAccountNo",
	"10041006":   "Create transfer exception, please try again later.",
	"30010000":   "Merchant name already exists.",
	"30010001":   "Your app_id or app_secret is incorrect.",
	"30010007":   "Merchant config not found.",
	"30010008":   "Merchant exists under review fee config.",
	"30010009":   "Merchant fee config does not exist.",
	"30010010":   "Merchant does not exist.",
	"30010011":   "Missing required fields for merchant.",
	"30010012":   "Invalid field value for merchant.",
	"30010013":   "Merchant external ID already exists.",
	"30010014":   "Merchant fee not found.",
	"30010015":   "Error in merchant fee config.",
	"30010016":   "Merchant info not found.",
	"30010017":   "Customer info not found.",
	"30010018":   "Customer information was not authenticated successfully.",
	"30010019":   "The recharge virtual account of the merchant already exists.",
	"30010020":   "Merchant status is abnormal.",
	"30020000":   "Duplicate reference.",
	"30020001":   "Transaction not exist.",
	"30020002":   "Transaction status abnormal.",
	"30020003":   "Transaction amount limit error.",
	"30020004":   "Callback address is not configured.",
	"30020005":   "Transaction amount can not less than 50,000 IDR.",
	"40000000":   "Finance account balance not enough.",
	"40001000":   "Finance account subject already exists.",
	"40001001":   "Finance account subject not found.",
	"40002000":   "Finance balance account already exists.",
	"40002001":   "Finance balance account not found.",
	"40002002":   "Finance balance account is frozen.",
	"40002003":   "Failed to update finance balance account.",
	"40002004":   "Finance balance account balance not enough.",
	"581000001":  "Sign verify error.",
	"60001004":   "This recipient channel is currently not supported",
	"581000002":  "Your IP address is not allowed.",
}

// IsRetryable returns true for 5xx and timeouts where retry is typically safe.
func (e *APIError) IsRetryable() bool {
	if e.HTTPStatus >= 500 && e.HTTPStatus < 600 {
		return true
	}
	// Timeout often reported as 0 or 408
	if e.HTTPStatus == 408 {
		return true
	}
	return false
}

// ErrInvalidPrivateKey is returned when PEM does not contain a valid RSA private key.
var ErrInvalidPrivateKey = &APIError{Code: "INVALID_PRIVATE_KEY", Message: "failed to parse RSA private key"}

// ErrInvalidPublicKey is returned when PEM does not contain a valid RSA public key (e.g. for callback verification).
var ErrInvalidPublicKey = &APIError{Code: "INVALID_PUBLIC_KEY", Message: "failed to parse RSA public key"}
