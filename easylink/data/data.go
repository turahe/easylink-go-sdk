package data

import (
	"context"

	"github.com/easylink/easylink-go/easylink/types"
)

// DataService provides supported bank and institution codes.
type DataService interface {
	GetSupportedBankCode(ctx context.Context) (*types.SupportedBankCodeResponse, error)
	GetSupportedInstCode(ctx context.Context) (*types.SupportedInstCodeResponse, error)
}
