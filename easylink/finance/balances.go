package finance

import (
	"context"

	"github.com/easylink/easylink-go/easylink"
	"github.com/easylink/easylink-go/easylink/types"
)

// FinanceService provides finance-account operations (e.g. balances).
type FinanceService interface {
	GetBalance(ctx context.Context) (*types.BalanceResponse, error)
}

type financeService struct {
	client *easylink.Client
}

// NewFinanceService returns a FinanceService that uses the given client.
func NewFinanceService(client *easylink.Client) FinanceService {
	return &financeService{client: client}
}

func (s *financeService) GetBalance(ctx context.Context) (*types.BalanceResponse, error) {
	return s.client.GetBalance(ctx)
}
