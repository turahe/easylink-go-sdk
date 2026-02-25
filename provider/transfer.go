package provider

import "context"

// TransferProvider is the provider-agnostic interface for transfer and balance operations.
// Implementations wrap concrete SDKs (EasyLink, Payara, etc.); business logic depends only on this interface.
// Swap the implementation to change provider without modifying business code.
//
// CreateTransfer success: see CreateTransferResponse for all fields. EasyLink create-domestic-transfer
// returns data: merchant_id, reference, disbursement_id, fee, amount, total_amount, account_holder_name, account_number, state, bank_id.
type TransferProvider interface {
	CreateTransfer(ctx context.Context, req *CreateTransferRequest) (*CreateTransferResponse, error)
	VerifyAccount(ctx context.Context, req *VerifyAccountRequest) (*VerifyAccountResponse, error)
	GetBalance(ctx context.Context) (*BalanceResponse, error)
}
