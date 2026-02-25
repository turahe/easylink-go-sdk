# EasyLink Go SDK - Makefile
# Requires Go 1.22+

.PHONY: build test test-cover lint clean fmt deps help run-example-payment run-example-withdraw run-example-provider

# Default target
all: build test

# Build all packages and examples
build:
	go build ./...

# Run tests
test:
	go test ./...

# Run tests with coverage
test-cover:
	go test -cover ./...
	go test -coverprofile=coverage.out ./easylink/... ./easylink/types/... 2>/dev/null || true

# Run tests with race detector
test-race:
	go test -race ./...

# Lint (go vet; optionally golangci-lint if installed)
lint:
	go vet ./...
	@which golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || true

# Format code
fmt:
	gofmt -s -w .
	go mod tidy

# Download and tidy dependencies
deps:
	go mod download
	go mod tidy

# Clean build artifacts and coverage
clean:
	go clean -testcache
	rm -f coverage.out coverage.html
	rm -rf bin/ out/ dist/ build/

# Run example: payment_service (set EASYLINK_* env vars first)
run-example-payment:
	go run ./example/payment_service

# Run example: withdraw_service
run-example-withdraw:
	go run ./example/withdraw_service

# Run example: provider_usage (provider-agnostic flow)
run-example-provider:
	go run ./example/provider_usage

# Generate coverage report (after test-cover)
coverage: test-cover
	@test -f coverage.out && go tool cover -html=coverage.out -o coverage.html && echo "Coverage report: coverage.html" || true

# Help
help:
	@echo "Targets:"
	@echo "  all                 build + test (default)"
	@echo "  build               build all packages"
	@echo "  test                run tests"
	@echo "  test-cover          run tests with coverage"
	@echo "  test-race           run tests with race detector"
	@echo "  lint                run go vet (and golangci-lint if installed)"
	@echo "  fmt                 format code and tidy go.mod"
	@echo "  deps                download and tidy dependencies"
	@echo "  clean               remove cache and coverage files"
	@echo "  coverage            generate coverage.html from test-cover"
	@echo "  run-example-payment run example/payment_service"
	@echo "  run-example-withdraw run example/withdraw_service"
	@echo "  run-example-provider run example/provider_usage"
	@echo "  help                show this help"
