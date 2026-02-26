// Package main demonstrates using the EasyLink SDK in a withdrawal-service microservice.
// Same SDK, different service: inject TransferService and FinanceService.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/turahe/easylink-go-sdk/easylink"
	"github.com/turahe/easylink-go-sdk/easylink/finance"
	"github.com/turahe/easylink-go-sdk/easylink/transfer"
	"github.com/turahe/easylink-go-sdk/easylink/types"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	easylink.SetDefaultLogger(logger)

	_ = godotenv.Load(".env", "example/.env")
	apiKey := os.Getenv("EASYLINK_APP_KEY")
	appID := os.Getenv("EASYLINK_APP_ID")
	appSecret := os.Getenv("EASYLINK_APP_SECRET")
	privateKeyPEM := []byte(os.Getenv("EASYLINK_PRIVATE_KEY_PEM"))
	if apiKey == "" || appID == "" || appSecret == "" || len(privateKeyPEM) == 0 {
		slog.Error("missing EASYLINK_* env vars")
		os.Exit(1)
	}

	client, err := easylink.NewClient(apiKey, appID, appSecret, privateKeyPEM,
		easylink.WithEnvironment(easylink.Sandbox), // use Sandbox for testing; set Production for live
		easylink.WithTimeout(30*time.Second),
		easylink.WithRetryPolicy(easylink.DefaultRetryPolicy()),
	)
	if err != nil {
		slog.Error("new client failed", "error", err)
		os.Exit(1)
	}

	client.SetTokenProvider(easylink.NewDefaultTokenProvider(
		easylink.Sandbox.BaseURL(),
		easylink.Sandbox.BaseURL()+easylink.Sandbox.TokenPath(),
		appID, appSecret, nil,
	))

	transferSvc := transfer.NewTransferService(client)
	financeSvc := finance.NewFinanceService(client)
	ctx := context.Background()

	// Check balance before withdrawal
	balance, err := financeSvc.GetBalance(ctx)
	if err != nil {
		slog.Error("get balances failed", "error", err)
		return
	}
	slog.Info("balance", "amount", balance.Amount)

	bankID := "1"
	accountNo := "888801000157508"
	paymentMethod := types.PaymentMethodBankTransfer
	amount := int64(5000000)

	// Create domestic transfer (online flow) — same request shape as create-domestic-transfer
	req := types.CreateDomesticTransferOnlineRequest{
		Reference:         "TRX-" + time.Now().Format("20060102150405"),
		BankID:            bankID,
		AccountHolderName: accountNo,
		AccountNumber:     accountNo,
		Amount:            amount,
		PaymentMethod:     paymentMethod,
		Description:       nil,
	}
	resp, err := transferSvc.CreateDomesticTransferOnline(ctx, req)
	if err != nil {
		slog.Error("create domestic transfer online failed", "error", err)
		return
	}
	slog.Info("withdrawal created", "reference", resp.ReferenceID, "state", resp.State)

	// Get transfer status
	status, err := transferSvc.GetDomesticTransfer(ctx, req.Reference)
	if err != nil {
		slog.Error("get domestic transfer failed", "error", err)
		return
	}
	slog.Info("transfer status", "state", status.State)
}
