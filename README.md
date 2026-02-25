# EasyLink Go SDK

Production-grade, modular Go SDK for the [EasyLink API](https://doc.easylink.id). Designed for use across multiple microservices in a distributed system: stateless, concurrency-safe, dependency-injection friendly, and framework-agnostic.

## Features

- **Stateless & concurrency-safe** – safe to share one `Client` across goroutines
- **Dependency injection** – inject `TransferService`, `DataService`, `FinanceService` via constructors
- **No business logic** – SDK handles only transport, signing, and request/response mapping
- **Resiliency** – configurable retry with exponential backoff (5xx, timeout)
- **Observability** – middleware hooks for logging, metrics, and OpenTelemetry tracing (no hardcoded logger)
- **Security** – RSA-SHA256 request signing per [EasyLink signature spec](https://doc.easylink.id/doc-5864588); timestamp and nonce for replay protection
- **Money handling** – amounts as `int64` in smallest currency unit (no `float64`)
- **Provider abstraction** – `TransferProvider` interface lets you swap EasyLink for another provider (e.g. Payara) without changing business logic

## Installation

```bash
go get github.com/easylink/easylink-go
```

Requires **Go 1.22+**.

## Configuration

Build the client with your credentials and options:

```go
client, err := easylink.NewClient(apiKey, appID, appSecret, privateKeyPEM,
    easylink.WithEnvironment(easylink.Sandbox),   // or Production
    easylink.WithTimeout(30*time.Second),
    easylink.WithRetryPolicy(easylink.DefaultRetryPolicy()),
    easylink.WithMiddleware(myMiddleware),
)
```

- **apiKey** – App Key (used for signing and `X-EasyLink-AppKey` header)
- **appID / appSecret** – used by the default token provider to obtain the access token
- **privateKeyPEM** – PEM-encoded RSA private key (PKCS#1 or PKCS#8) for request signing

For authenticated calls, set a token provider (token is valid 10 minutes; provider should cache):

```go
client.SetTokenProvider(easylink.NewDefaultTokenProvider(
    easylink.Sandbox.BaseURL(),
    easylink.Sandbox.BaseURL()+easylink.Sandbox.TokenPath(),
    appID, appSecret, nil,
))
```

## Environment setup

| Environment | Base URL |
|-------------|----------|
| **Sandbox** | `http://sandbox.easylink.id:9080` |
| **Production** | `https://openapi.easylink.id` |

Use `WithEnvironment(easylink.Sandbox)` or `easylink.Production`. The token path is derived from the environment; confirm the exact path in EasyLink docs if needed.

## Sandbox test data & payment_method

The **payment_method** parameter must match the receiving account type in both the **verify-account** and **transfer** interfaces:

| payment_method | Receiving account type |
|----------------|------------------------|
| **1** | Bank card |
| **2** | VA number (virtual account) |
| **3** | E-Wallet |

Example sandbox test data:

| Payment method name | payment_method | channel | bank_id | account_number   | account_holder_name            |
|--------------------|----------------|---------|---------|------------------|--------------------------------|
| Bank Card          | 1              | BRI     | 1       | 888801000157508  | Dummy                          |
| VA Number          | 2              | MANDIRI | 2       | 8730700000000001 | Andohar Erwin Juniarta         |
| E-Wallet           | 3              | Ovo     | 164     | 8000000000       | DUMMY VA                       |
| E-Wallet           | 3              | Dana    | 165     | 81650000000      | DAVID BECKHAM DAVID BECKHAM DA |
| E-Wallet           | 3              | Gopay   | 167     | 81670000000      | ANDY SUHNO                     |

When calling the sandbox:

- If the receiving account is a **bank card**, pass `payment_method` **1**.
- If the receiving account is a **VA number**, pass **2**.
- If the receiving account is an **e-wallet**, pass **3**.

Use `types.PaymentMethodBankTransfer` (1), `types.PaymentMethodVirtualAccountTransfer` (2), or `types.PaymentMethodWalletTransfer` (3) when building requests (e.g. `VerifyBankAccountRequest`). When using the provider abstraction, set `VerifyAccountRequest.PaymentMethod` to `"1"`, `"2"`, or `"3"` so the adapter forwards it correctly.

## Retry strategy

- Retries only on **retryable** conditions: HTTP 5xx, 408 (timeout), and Go `net` timeout/temporary errors.
- Default policy: up to 3 attempts, exponential backoff (500ms initial, 2x multiplier, max 10s).
- Customize via `WithRetryPolicy`:

```go
easylink.WithRetryPolicy(&easylink.RetryPolicy{
    MaxAttempts:    5,
    InitialBackoff: 1 * time.Second,
    MaxBackoff:     30 * time.Second,
    Multiplier:     2.0,
})
```

## Middleware usage

Middleware runs on every HTTP round trip (e.g. logging, tracing, metrics). To enable **internal SDK logging** (requests, retries, token fetch, sign errors), set a logger once: `easylink.SetDefaultLogger(slog.Default())` (or any `*slog.Logger`). If unset, no internal logs are emitted. For request/response logging you can also use `easylink.SlogMiddleware(logger)` or plug your own:

```go
obs := &easylink.ObservabilityMiddleware{
    OnRequest: func(ctx context.Context, req *http.Request) {
        // e.g. inject OpenTelemetry span, log request ID
    },
    OnResponse: func(ctx context.Context, req *http.Request, resp *http.Response, err error) {
        // e.g. record span result, log duration
    },
}
client.WithMiddleware(obs.Middleware())
```

You can implement `Middleware` yourself: it receives the next `RoundTripper` and must call it to execute the request.

## Provider abstraction (swappable backends)

Business logic can depend on the **provider-agnostic** `TransferProvider` interface instead of EasyLink-specific types. Later you can swap EasyLink for another provider (e.g. Payara) by changing only wiring, not domain code.

```go
// provider.TransferProvider – implement once per backend
type TransferProvider interface {
    CreateTransfer(ctx context.Context, req *CreateTransferRequest) (*CreateTransferResponse, error)
    VerifyAccount(ctx context.Context, req *VerifyAccountRequest) (*VerifyAccountResponse, error)
    GetBalance(ctx context.Context) (*BalanceResponse, error)
}
```

**Use the adapter in your services:**

```go
import (
    "github.com/easylink/easylink-go/easylink"
    "github.com/easylink/easylink-go/provider"
)

// Wiring: choose EasyLink (or later, e.g. payara.NewTransferProvider(...))
client, _ := easylink.NewClient(apiKey, appID, appSecret, privateKeyPEM, opts...)
client.SetTokenProvider(...)
var transferProvider provider.TransferProvider = easylink.NewTransferProvider(client)

// Business logic depends only on provider.TransferProvider and provider.* types
func RunPayment(ctx context.Context, tp provider.TransferProvider) error {
    // VerifyAccount: set PaymentMethod "1" (bank card), "2" (VA), or "3" (e-wallet) to match recipient
    if _, err := tp.VerifyAccount(ctx, &provider.VerifyAccountRequest{
        BankCode: "1", AccountNumber: "888801000157508", PaymentMethod: "1",
    }); err != nil {
        return err
    }
    _, err := tp.CreateTransfer(ctx, &provider.CreateTransferRequest{
        ReferenceID: "pay-1", SourceCurrency: "IDR", DestinationCurrency: "IDR",
        SourceAmount: 10000, DestinationAmount: 10000,
        BankCode: "014", BankAccountNumber: "123", BankAccountName: "John",
        PaymentMethod: "1",
    })
    return err
}
```

- **Types** – `provider.CreateTransferRequest`, `provider.VerifyAccountRequest`, `provider.BalanceResponse`, etc. live in the `provider` package and are backend-agnostic.
- **EasyLink adapter** – `easylink.NewTransferProvider(client)` returns an implementation of `provider.TransferProvider` that calls the EasyLink SDK under the hood.
- **Swapping** – Implement `provider.TransferProvider` for Payara (or another gateway) and inject that instead; no changes to `RunPayment` or similar logic.

## Multi-service usage pattern

The same SDK client can be used in different microservices without changing SDK code. Inject interfaces:

```go
// payment-service
transferSvc := transfer.NewTransferService(client)
dataSvc := data.NewDataService(client)

// withdrawal-service
transferSvc := transfer.NewTransferService(client)
financeSvc := finance.NewFinanceService(client)

// reconciliation-service
transferSvc := transfer.NewTransferService(client)  // GetRemittanceList, GetDomesticTransfer

// admin-service
dataSvc := data.NewDataService(client)
financeSvc := finance.NewFinanceService(client)
```

Each service depends only on the interfaces it needs (`TransferService`, `DataService`, `FinanceService`), so you can test with mocks and swap implementations.

## Provider switching readiness

- **TransferProvider** – use `provider.TransferProvider` in business logic and inject `easylink.NewTransferProvider(client)`; swap to another implementation (e.g. Payara) without changing call sites.
- **TokenProvider** – replace `DefaultTokenProvider` with your own (e.g. vault-backed, or different auth endpoint).
- **Signer** – use `NewClientWithSigner(apiKey, mySigner, opts...)` to supply a custom signer.
- **HTTP client** – use `WithHTTPClient` to set TLS config, proxy, or custom transport.

## Supported endpoints

| Method | Path | Package / usage |
|--------|------|------------------|
| GET | `/v2/data/supported-bank-code` | `data.DataService.GetSupportedBankCode` |
| GET | `/v2/data/supported-inst-code` | `data.DataService.GetSupportedInstCode` |
| POST | `/v2/transfer/create-domestic-transfer` | `transfer.TransferService.CreateDomesticTransfer` |
| POST | `/v2/transfer/create-domestic-transfer-online` | `transfer.TransferService.CreateDomesticTransferOnline` |
| POST | `/v2/transfer/verify-bank-account` | `transfer.TransferService.VerifyBankAccount` |
| GET | `/transfer/get-domestic-transfer` | `transfer.TransferService.GetDomesticTransfer` |
| GET | `/transfer/get-remittance-list` | `transfer.TransferService.GetRemittanceList` |
| GET | `/finance-account/balances` | `finance.FinanceService.GetBalances` |

## Money handling

- All amounts use **int64** in the **smallest currency unit** (e.g. sen for IDR, cents for USD). Do **not** use `float64` for money.
- Request/response types document this where relevant (e.g. `SourceAmount`, `DestinationAmount`, `Fee`, `BalanceItem.Amount`).

## Error handling

API errors are returned as `*easylink.APIError`:

```go
if err != nil {
    if apiErr, ok := err.(*easylink.APIError); ok {
        // apiErr.Code, apiErr.Message, apiErr.HTTPStatus, apiErr.RawBody
        if apiErr.IsRetryable() { ... }
    }
}
```

## Examples

- [example/payment_service](example/payment_service) – payment flow using `TransferService` and `DataService`
- [example/withdraw_service](example/withdraw_service) – withdrawal flow using `TransferService` and `FinanceService`
- [example/provider_usage](example/provider_usage) – business logic using `provider.TransferProvider` (EasyLink can be swapped for Payara without changing this code)

Run (after setting env vars):

```bash
export EASYLINK_APP_KEY=... EASYLINK_APP_ID=... EASYLINK_APP_SECRET=... EASYLINK_PRIVATE_KEY_PEM="..."
go run ./example/payment_service
go run ./example/withdraw_service
```

## Documentation

- [EasyLink API](https://doc.easylink.id)
- [Signature specification](https://doc.easylink.id/doc-5864588)
- [Transfer API flow](https://doc.easylink.id/doc-5846027)
