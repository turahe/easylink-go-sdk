package types

import "encoding/json"

// BaseResponse is the common envelope: code=0 means success (doc-5864588).
type BaseResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// SupportedBankCodeResponse for GET /v2/data/supported-bank-code.
// TODO: Replace with exact API response structure from doc.
type SupportedBankCodeResponse struct {
	Banks []BankCodeItem `json:"banks,omitempty"`
}

type BankCodeItem struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

// SupportedInstCodeResponse for GET /v2/data/supported-inst-code.
// TODO: Replace with exact API response structure from doc.
type SupportedInstCodeResponse struct {
	Institutions []InstCodeItem `json:"institutions,omitempty"`
}

type InstCodeItem struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

// CreateDomesticTransferResponse for POST /v2/transfer/create-domestic-transfer.
// Success response data (code=0) contains:
//
//	{
//	  "merchant_id": "1000112",
//	  "reference": "easylink_17116045771000029",
//	  "disbursement_id": "202409202200620000019854",
//	  "fee": "1000",
//	  "amount": "4000000",
//	  "total_amount": "4001000.000000000000000000",
//	  "account_holder_name": "RAIDY WIJAYA",
//	  "account_number": "0315747263",
//	  "state": 2,
//	  "bank_id": "2"
//	}
type CreateDomesticTransferResponse struct {
	MerchantID        string        `json:"merchant_id"`
	Reference         string        `json:"reference"`
	DisbursementID    string        `json:"disbursement_id"`
	Fee               string        `json:"fee"`          // API returns string e.g. "1000"
	Amount            string        `json:"amount"`       // API returns string e.g. "4000000"
	TotalAmount       string        `json:"total_amount"` // API returns string e.g. "4001000.000000000000000000"
	AccountHolderName string        `json:"account_holder_name"`
	AccountNumber     string        `json:"account_number"`
	State             TransferState `json:"state"`
	BankID            string        `json:"bank_id"`
}

// CreateDomesticTransferOnlineResponse for POST /v2/transfer/create-domestic-transfer-online.
type CreateDomesticTransferOnlineResponse struct {
	ReferenceID       string        `json:"reference_id"`
	DisbursementID    string        `json:"disbursement_id,omitempty"`
	State             TransferState `json:"state"`
	SourceAmount      int64         `json:"source_amount"`
	DestinationAmount int64         `json:"destination_amount"`
	Fee               int64         `json:"fee"`
}

// VerifyBankAccountResponse for POST /v2/transfer/verify-bank-account.
// API returns data: bank_account_number, bank_account_name.
type VerifyBankAccountResponse struct {
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountName   string `json:"bank_account_name"`
}

// GetDomesticTransferResponse for GET /transfer/get-domestic-transfer.
type GetDomesticTransferResponse struct {
	ReferenceID       string        `json:"reference_id"`
	DisbursementID    string        `json:"disbursement_id"`
	State             TransferState `json:"state"`
	StateChangeTime   string        `json:"state_change_time,omitempty"`
	SourceAmount      int64         `json:"source_amount"`
	DestinationAmount int64         `json:"destination_amount"`
	Fee               int64         `json:"fee"`
	Reason            string        `json:"reason,omitempty"`
}

// RemittanceListItem represents one item in remittance list.
type RemittanceListItem struct {
	DisbursementID    string        `json:"disbursement_id"`
	ReferenceID       string        `json:"reference_id"`
	RemittanceType    string        `json:"remittance_type"`
	State             TransferState `json:"state"`
	SourceAmount      int64         `json:"source_amount"`
	DestinationAmount int64         `json:"destination_amount"`
	Fee               int64         `json:"fee"`
	StateChangeTime   string        `json:"state_change_time,omitempty"`
}

// RemittanceListResponse for GET /transfer/get-remittance-list.
type RemittanceListResponse struct {
	Total int                  `json:"total"`
	List  []RemittanceListItem `json:"list"`
}

// BalanceResponse for GET /finance-account/balances (single balance).
type BalanceResponse struct {
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"` // smallest unit
}
