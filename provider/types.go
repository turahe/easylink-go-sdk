// Package provider defines a provider-agnostic abstraction for transfer and balance operations.
// Implementations (e.g. EasyLink, Payara) can be swapped without changing business logic.
// All amounts use int64 in smallest currency unit; do not use float64 for money.
package provider

// CreateTransferRequest is a provider-agnostic request to create a transfer.
// Amounts are in smallest currency unit (e.g. sen, cents).
// PaymentMethod: "1"=bank card, "2"=VA, "3"=e-wallet (for create-domestic-transfer).
type CreateTransferRequest struct {
	ReferenceID         string
	SourceCurrency      string
	DestinationCurrency string
	SourceAmount        int64
	DestinationAmount   int64
	BankCode            string
	BankAccountNumber   string
	BankAccountName     string
	Remark              string
	PaymentMethod       string // "1", "2", or "3" for create-domestic-transfer
}

// CreateTransferResponse is a provider-agnostic transfer creation result.
// State is provider-specific (e.g. EasyLink 1–9, 26, 27); business logic should compare via constants or provider-specific helpers.
// EasyLink create-domestic-transfer success data includes: merchant_id, reference, disbursement_id, fee, amount, total_amount, account_holder_name, account_number, state, bank_id.
type CreateTransferResponse struct {
	ReferenceID        string // API: reference
	ProviderTransferID string // API: disbursement_id
	State              int    // API: state
	SourceAmount       int64  // parsed from API amount
	DestinationAmount  int64  // parsed from API amount
	Fee                int64  // parsed from API fee

	// Extra success fields from EasyLink create-domestic-transfer data (optional, provider may leave empty)
	MerchantID        string // API: merchant_id
	TotalAmount       string // API: total_amount (e.g. "4001000.000000000000000000")
	AccountHolderName string // API: account_holder_name
	AccountNumber     string // API: account_number
	BankID            string // API: bank_id
}

// VerifyAccountRequest is a provider-agnostic bank account verification request.
type VerifyAccountRequest struct {
	BankCode      string
	AccountNumber string
	PaymentMethod string
}

// VerifyAccountResponse is a provider-agnostic account verification result.
// Maps from API data: bank_account_number, bank_account_name.
type VerifyAccountResponse struct {
	BankAccountNumber string // normalized account number from API
	BankAccountName   string // account holder name
	Valid             bool   // true when verification succeeded
}

// BalanceResponse is a provider-agnostic single balance result.
type BalanceResponse struct {
	Amount int64 // smallest unit
}
