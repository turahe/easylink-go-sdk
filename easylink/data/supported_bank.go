package data

import (
	"context"

	"github.com/turahe/easylink-go-sdk/easylink"
	"github.com/turahe/easylink-go-sdk/easylink/types"
)

type dataService struct {
	client *easylink.Client
}

// NewDataService returns a DataService that uses the given client.
// Injectable into any microservice (e.g. admin-service, payment-service).
func NewDataService(client *easylink.Client) DataService {
	return &dataService{client: client}
}

func (s *dataService) GetSupportedBankCode(ctx context.Context) (*types.SupportedBankCodeResponse, error) {
	return s.client.GetSupportedBankCode(ctx)
}

func (s *dataService) GetSupportedInstCode(ctx context.Context) (*types.SupportedInstCodeResponse, error) {
	return s.client.GetSupportedInstCode(ctx)
}
