package types

import "testing"

func TestTransferState_IsDomesticSuccess(t *testing.T) {
	if !TransferStateComplete.IsDomesticSuccess() {
		t.Error("TransferStateComplete should be domestic success")
	}
	if TransferStateCanceled.IsDomesticSuccess() {
		t.Error("Canceled should not be domestic success")
	}
	if TransferStateCreate.IsDomesticSuccess() {
		t.Error("Create should not be domestic success")
	}
}

func TestTransferState_IsCanceled(t *testing.T) {
	if !TransferStateCanceled.IsCanceled() {
		t.Error("TransferStateCanceled should be canceled")
	}
	if TransferStateComplete.IsCanceled() {
		t.Error("Complete should not be canceled")
	}
}
