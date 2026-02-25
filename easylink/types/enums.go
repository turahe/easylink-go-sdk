package types

// TransferState represents the transfer state from EasyLink (doc-5846027).
type TransferState int

const (
	TransferStateCreate                TransferState = 1
	TransferStateConfirm               TransferState = 2
	TransferStateHeld                  TransferState = 3
	TransferStateReview                TransferState = 4
	TransferStatePayout                TransferState = 5
	TransferStateSent                  TransferState = 6
	TransferStateComplete              TransferState = 7 // success for domestic
	TransferStateCanceled              TransferState = 8
	TransferStateFailed                TransferState = 9
	TransferStateRefundSuccess         TransferState = 10 // international remittance
	TransferStateProcessingBankPartner TransferState = 26
	TransferStateRemindRecipient       TransferState = 27 // success for international
)

// IsDomesticSuccess returns true for domestic transfer success (7).
func (s TransferState) IsDomesticSuccess() bool { return s == TransferStateComplete }

// IsCanceled returns true for canceled (8).
func (s TransferState) IsCanceled() bool { return s == TransferStateCanceled }
