package types

// PaymentMethod is an enum for payment method (1=bank transfer, 2=virtual account, 3=wallet).
// API expects string "1", "2", "3".
type PaymentMethod int

const (
	PaymentMethodBankTransfer           PaymentMethod = 1 // BANK_TRANSFER
	PaymentMethodVirtualAccountTransfer PaymentMethod = 2 // VIRTUAL_ACCOUNT_TRANSFER
	PaymentMethodWalletTransfer         PaymentMethod = 3 // WALLET_TRANSFER
)

// MarshalJSON encodes PaymentMethod as API string "1", "2", "3".
func (p PaymentMethod) MarshalJSON() ([]byte, error) {
	s := ""
	switch p {
	case PaymentMethodBankTransfer:
		s = "1"
	case PaymentMethodVirtualAccountTransfer:
		s = "2"
	case PaymentMethodWalletTransfer:
		s = "3"
	default:
		s = "1" // default to bank transfer for zero/unknown
	}
	return []byte(`"` + s + `"`), nil
}

// UnmarshalJSON decodes API string "1","2","3" into PaymentMethod.
func (p *PaymentMethod) UnmarshalJSON(data []byte) error {
	if len(data) >= 2 && data[0] == '"' && data[len(data)-1] == '"' {
		switch string(data[1 : len(data)-1]) {
		case "1":
			*p = PaymentMethodBankTransfer
		case "2":
			*p = PaymentMethodVirtualAccountTransfer
		case "3":
			*p = PaymentMethodWalletTransfer
		default:
			*p = PaymentMethodBankTransfer
		}
		return nil
	}
	*p = PaymentMethodBankTransfer
	return nil
}

// CreateDomesticTransferRequest is the request for POST /v2/transfer/create-domestic-transfer.
// Request body example:
//
//	{
//	    "reference": "easylink_17116045771112001",
//	    "bank_id": "2",
//	    "account_holder_name": "RAIDY WIJAYA",
//	    "account_number": "1040000008446",
//	    "amount": "4000000",
//	    "payment_method": "1",
//	    "description": "domestic transfer bni 0315747263 009 v2"
//	}
type CreateDomesticTransferRequest struct {
	Reference         string        `json:"reference"`
	BankID            string        `json:"bank_id"`
	AccountHolderName string        `json:"account_holder_name"`
	AccountNumber     string        `json:"account_number"`
	Amount            int64         `json:"amount"` // smallest unit (e.g. IDR rupiah); API may accept string
	PaymentMethod     PaymentMethod `json:"payment_method"`
	Description       *string       `json:"description,omitempty"` // omit when empty to avoid "Description is invalid"
}

// CreateDomesticTransferOnlineRequest is the request for POST /v2/transfer/create-domestic-transfer-online.
// Same body shape as create-domestic-transfer: reference, bank_id, account_holder_name, account_number, amount, payment_method, description.
type CreateDomesticTransferOnlineRequest struct {
	Reference         string        `json:"reference"`
	BankID            string        `json:"bank_id"`
	AccountHolderName string        `json:"account_holder_name"`
	AccountNumber     string        `json:"account_number"`
	Amount            int64         `json:"amount"` // smallest unit (e.g. IDR rupiah)
	PaymentMethod     PaymentMethod `json:"payment_method"`
	Description       *string       `json:"description,omitempty"`
}

// VerifyBankAccountRequest is the request for POST /v2/transfer/verify-bank-account.
// API fields: account_number, bank_id, payment_method ("1"=bank, "2"=virtual account, "3"=wallet).
type VerifyBankAccountRequest struct {
	AccountNumber  string        `json:"account_number"`
	BankID         string        `json:"bank_id"`
	PaymentMethod  PaymentMethod `json:"payment_method"`
}

// RemittanceFilter is used for GET /transfer/get-remittance-list query params.
type RemittanceFilter struct {
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"page_size,omitempty"`
	StartTime   string `json:"start_time,omitempty"`
	EndTime     string `json:"end_time,omitempty"`
	ReferenceID string `json:"reference_id,omitempty"`
	State       *int   `json:"state,omitempty"`
}
