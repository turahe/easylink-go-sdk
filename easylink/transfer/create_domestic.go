package transfer

import (
	"context"

	"github.com/turahe/easylink-go-sdk/easylink"
	"github.com/turahe/easylink-go-sdk/easylink/types"
)

type transferService struct {
	client *easylink.Client
}

// NewTransferService returns a TransferService that uses the given client.
// Use in payment-service, withdrawal-service, reconciliation-service, admin-service without changing SDK code.
func NewTransferService(client *easylink.Client) TransferService {
	return &transferService{client: client}
}

func (s *transferService) CreateDomesticTransfer(ctx context.Context, req types.CreateDomesticTransferRequest) (*types.CreateDomesticTransferResponse, error) {
	return s.client.CreateDomesticTransfer(ctx, req)
}

func (s *transferService) CreateDomesticTransferOnline(ctx context.Context, req types.CreateDomesticTransferOnlineRequest) (*types.CreateDomesticTransferOnlineResponse, error) {
	return s.client.CreateDomesticTransferOnline(ctx, req)
}

func (s *transferService) VerifyBankAccount(ctx context.Context, req types.VerifyBankAccountRequest) (*types.VerifyBankAccountResponse, error) {
	return s.client.VerifyBankAccount(ctx, req)
}

func (s *transferService) GetDomesticTransfer(ctx context.Context, referenceID string) (*types.GetDomesticTransferResponse, error) {
	return s.client.GetDomesticTransfer(ctx, referenceID)
}

func (s *transferService) GetRemittanceList(ctx context.Context, filter types.RemittanceFilter) (*types.RemittanceListResponse, error) {
	return s.client.GetRemittanceList(ctx, filter)
}
