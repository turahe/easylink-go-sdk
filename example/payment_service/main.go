// Package main demonstrates using the EasyLink SDK in a payment-service microservice.
// The SDK is stateless and reusable; inject TransferService and DataService via constructors.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/turahe/easylink-go-sdk/easylink"
	"github.com/turahe/easylink-go-sdk/easylink/data"
	"github.com/turahe/easylink-go-sdk/easylink/transfer"
	"github.com/turahe/easylink-go-sdk/easylink/types"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	easylink.SetDefaultLogger(logger)

	_ = godotenv.Load(".env", "example/.env")
	// Configuration from env (do not hardcode secrets in production)
	apiKey := os.Getenv("EASYLINK_APP_KEY")
	appID := os.Getenv("EASYLINK_APP_ID")
	appSecret := os.Getenv("EASYLINK_APP_SECRET")
	privateKeyPEM := []byte(os.Getenv("EASYLINK_PRIVATE_KEY_PEM"))
	if apiKey == "" || appID == "" || appSecret == "" || len(privateKeyPEM) == 0 {
		slog.Error("missing EASYLINK_APP_KEY, EASYLINK_APP_ID, EASYLINK_APP_SECRET, or EASYLINK_PRIVATE_KEY_PEM")
		os.Exit(1)
	}

	// Build client once (stateless, concurrency-safe)
	client, err := easylink.NewClient(apiKey, appID, appSecret, privateKeyPEM,
		easylink.WithEnvironment(easylink.Sandbox),
		easylink.WithTimeout(30*time.Second),
		easylink.WithRetryPolicy(easylink.DefaultRetryPolicy()),
	)
	if err != nil {
		slog.Error("new client failed", "error", err)
		os.Exit(1)
	}

	// Token provider for authenticated calls (token valid 10 min, cached)
	client.SetTokenProvider(easylink.NewDefaultTokenProvider(
		easylink.Sandbox.BaseURL(),
		easylink.Sandbox.BaseURL()+easylink.Sandbox.TokenPath(),
		appID, appSecret, nil,
	))

	// Inject services (no SDK code change; same client used across services)
	transferSvc := transfer.NewTransferService(client)
	dataSvc := data.NewDataService(client)

	ctx := context.Background()

	// Example: list supported banks before creating payment
	banks, err := dataSvc.GetSupportedBankCode(ctx)
	if err != nil {
		slog.Error("get supported banks failed", "error", err)
		return
	}
	slog.Info("supported banks", "count", len(banks.Banks))
	bankID := "164"
	accountNo := "8000000000"
	paymentMethod := types.PaymentMethodWalletTransfer

	// Example: verify beneficiary account
	verifyResp, err := transferSvc.VerifyBankAccount(ctx, types.VerifyBankAccountRequest{
		AccountNumber: accountNo,
		BankID:        bankID,
		PaymentMethod: types.PaymentMethod(paymentMethod),
	})
	if err != nil {
		slog.Error("verify bank account failed", "error", err)
		return
	}
	slog.Info("account verified", "account_name", verifyResp.BankAccountName)

	// Example: create domestic transfer (API: reference, bank_id, account_holder_name, account_number, amount, payment_method; description optional)
	createResp, err := transferSvc.CreateDomesticTransfer(ctx, types.CreateDomesticTransferRequest{
		Reference:         "TRX-" + time.Now().Format("20060102150405"),
		BankID:            bankID,
		AccountHolderName: verifyResp.BankAccountName,
		AccountNumber:     verifyResp.BankAccountNumber,
		Amount:            4000000,
		PaymentMethod:     types.PaymentMethodBankTransfer,
		Description:       nil, // omit to avoid "Description is invalid"; set to &"your description" if API accepts it
	})
	if err != nil {
		slog.Error("create domestic transfer failed", "error", err)
		return
	}
	slog.Info("transfer created", "reference_id", createResp.Reference, "state", createResp.State)
}
