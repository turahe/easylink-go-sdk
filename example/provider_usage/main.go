// Package main demonstrates provider-agnostic business logic using provider.TransferProvider.
// The same code can run with EasyLink or another provider (e.g. Payara); only wiring changes.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/turahe/easylink-go-sdk/easylink"
	"github.com/turahe/easylink-go-sdk/provider"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	easylink.SetDefaultLogger(logger)

	_ = godotenv.Load(".env", "example/.env")
	// Wiring: use EasyLink (could be swapped for payara.NewTransferProvider(...) without changing run() below)
	client, err := newEasyLinkClient()
	if err != nil {
		slog.Error("setup failed", "error", err)
		os.Exit(1)
	}
	var tp provider.TransferProvider = easylink.NewTransferProvider(client)

	ctx := context.Background()
	if err := run(ctx, tp); err != nil {
		slog.Error("run failed", "error", err)
		os.Exit(1)
	}
}

// run contains business logic that depends only on provider.TransferProvider and provider.* types.
// No EasyLink-specific imports; swapping provider is a wiring-only change.
func run(ctx context.Context, tp provider.TransferProvider) error {
	// Check balance
	bal, err := tp.GetBalance(ctx)
	if err != nil {
		return err
	}
	slog.Info("balance", "amount", bal.Amount)

	// Verify account then create transfer.
	// Sandbox: use credentials that work with your EasyLink app (see README sandbox table).
	bankID := "164"
	accountNo := "8000000000"
	paymentMethod := "3"

	verifyReq := &provider.VerifyAccountRequest{
		BankCode:      bankID,
		AccountNumber: accountNo,
		PaymentMethod: paymentMethod,
	}
	verifyResp, err := tp.VerifyAccount(ctx, verifyReq)
	if err != nil {
		return err
	}
	if !verifyResp.Valid {
		slog.Info("account invalid")
		return nil
	}

	// Create transfer to the verified account (same bank_id as verify).
	// Amount must be >= 50,000 IDR (API 30020005). Omit Remark so description is not sent (avoids "Description is invalid").
	createReq := &provider.CreateTransferRequest{
		ReferenceID:         "TRX-001-" + time.Now().Format("20060102150405"),
		SourceCurrency:      "IDR",
		DestinationCurrency: "IDR",
		SourceAmount:        500000,
		DestinationAmount:   500000,
		BankCode:            verifyReq.BankCode,
		BankAccountNumber:   verifyResp.BankAccountNumber,
		BankAccountName:     verifyResp.BankAccountName,
		Remark:              "", // leave empty so description is omitted in API request
		PaymentMethod:       paymentMethod,
	}
	resp, err := tp.CreateTransfer(ctx, createReq)
	if err != nil {
		return err
	}
	slog.Info("transfer created", "reference_id", resp.ReferenceID, "provider_id", resp.ProviderTransferID, "state", resp.State)
	return nil
}

func newEasyLinkClient() (*easylink.Client, error) {
	apiKey := os.Getenv("EASYLINK_APP_KEY")
	appID := os.Getenv("EASYLINK_APP_ID")
	appSecret := os.Getenv("EASYLINK_APP_SECRET")
	privateKeyPEM := []byte(os.Getenv("EASYLINK_PRIVATE_KEY_PEM"))
	if apiKey == "" || appID == "" || appSecret == "" || len(privateKeyPEM) == 0 {
		slog.Error("missing EASYLINK_APP_KEY, EASYLINK_APP_ID, EASYLINK_APP_SECRET, or EASYLINK_PRIVATE_KEY_PEM")
		os.Exit(1)
	}

	client, err := easylink.NewClient(apiKey, appID, appSecret, privateKeyPEM,
		easylink.WithEnvironment(easylink.Sandbox),
		easylink.WithTimeout(30*time.Second),
		easylink.WithRetryPolicy(easylink.DefaultRetryPolicy()),
	)
	if err != nil {
		return nil, err
	}
	client.SetTokenProvider(easylink.NewDefaultTokenProvider(
		easylink.Sandbox.BaseURL(),
		easylink.Sandbox.BaseURL()+easylink.Sandbox.TokenPath(),
		appID, appSecret, nil,
	))
	return client, nil
}
