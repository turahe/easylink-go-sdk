package transfer

import (
	"context"

	"github.com/turahe/easylink-go-sdk/easylink/types"
)

// TransferService defines the transfer API surface. Implementations are pluggable (e.g. SDK client).
type TransferService interface {
	CreateDomesticTransfer(ctx context.Context, req types.CreateDomesticTransferRequest) (*types.CreateDomesticTransferResponse, error)
	CreateDomesticTransferOnline(ctx context.Context, req types.CreateDomesticTransferOnlineRequest) (*types.CreateDomesticTransferOnlineResponse, error)
	VerifyBankAccount(ctx context.Context, req types.VerifyBankAccountRequest) (*types.VerifyBankAccountResponse, error)
	GetDomesticTransfer(ctx context.Context, referenceID string) (*types.GetDomesticTransferResponse, error)
	GetRemittanceList(ctx context.Context, filter types.RemittanceFilter) (*types.RemittanceListResponse, error)
}
