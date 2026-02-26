package easylink

import (
	"context"
	"strconv"

	"github.com/turahe/easylink-go-sdk/easylink/types"
	"github.com/turahe/easylink-go-sdk/provider"
)

// EasyLinkTransferProvider adapts *Client to provider.TransferProvider.
// Use this in business logic that should remain provider-agnostic; swap with
// another implementation (e.g. Payara) without changing call sites.
type EasyLinkTransferProvider struct {
	client *Client
}

// NewTransferProvider returns a TransferProvider implemented by EasyLink.
// Inject this into services that should not depend on EasyLink-specific types.
func NewTransferProvider(client *Client) provider.TransferProvider {
	return &EasyLinkTransferProvider{client: client}
}

// CreateTransfer implements provider.TransferProvider.
func (p *EasyLinkTransferProvider) CreateTransfer(ctx context.Context, req *provider.CreateTransferRequest) (*provider.CreateTransferResponse, error) {
	if req == nil {
		logError("easylink provider CreateTransfer nil request")
		return nil, errNilRequest
	}
	logDebug("easylink provider CreateTransfer", "reference_id", req.ReferenceID)
	resp, err := p.client.CreateDomesticTransfer(ctx, types.CreateDomesticTransferRequest{
		Reference:         req.ReferenceID,
		BankID:            req.BankCode,
		AccountHolderName: req.BankAccountName,
		AccountNumber:     req.BankAccountNumber,
		Amount:            req.DestinationAmount,
		PaymentMethod:     paymentMethodFromString(req.PaymentMethod),
		Description:       stringPtrIfNonEmpty(req.Remark),
	})
	if err != nil {
		return nil, err
	}
	return &provider.CreateTransferResponse{
		ReferenceID:        resp.Reference,
		ProviderTransferID: resp.DisbursementID,
		State:              int(resp.State),
		SourceAmount:       parseInt64(resp.Amount),
		DestinationAmount:  parseInt64(resp.Amount),
		Fee:                parseInt64(resp.Fee),
		MerchantID:         resp.MerchantID,
		TotalAmount:        resp.TotalAmount,
		AccountHolderName:  resp.AccountHolderName,
		AccountNumber:      resp.AccountNumber,
		BankID:             resp.BankID,
	}, nil
}

// VerifyAccount implements provider.TransferProvider.
func (p *EasyLinkTransferProvider) VerifyAccount(ctx context.Context, req *provider.VerifyAccountRequest) (*provider.VerifyAccountResponse, error) {
	if req == nil {
		logError("easylink provider VerifyAccount nil request")
		return nil, errNilRequest
	}
	logDebug("easylink provider VerifyAccount", "bank_id", req.BankCode)
	pm := paymentMethodFromString(req.PaymentMethod)
	resp, err := p.client.VerifyBankAccount(ctx, types.VerifyBankAccountRequest{
		AccountNumber: req.AccountNumber,
		BankID:        req.BankCode,
		PaymentMethod: pm,
	})
	if err != nil {
		return nil, err
	}
	return &provider.VerifyAccountResponse{
		BankAccountNumber: resp.BankAccountNumber,
		BankAccountName:   resp.BankAccountName,
		Valid:             true, // success response indicates valid account
	}, nil
}

// paymentMethodFromString maps provider "1"/"2"/"3" to types.PaymentMethod; default 1 (bank transfer).
func paymentMethodFromString(s string) types.PaymentMethod {
	switch s {
	case "2":
		return types.PaymentMethodVirtualAccountTransfer
	case "3":
		return types.PaymentMethodWalletTransfer
	default:
		return types.PaymentMethodBankTransfer
	}
}

func stringPtrIfNonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func parseInt64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// GetBalance implements provider.TransferProvider.
func (p *EasyLinkTransferProvider) GetBalance(ctx context.Context) (*provider.BalanceResponse, error) {
	logDebug("easylink provider GetBalance")
	resp, err := p.client.GetBalance(ctx)
	if err != nil {
		return nil, err
	}
	return &provider.BalanceResponse{
		Amount: resp.Amount,
	}, nil
}

var errNilRequest = &APIError{Code: "NIL_REQUEST", Message: "request must not be nil"}
