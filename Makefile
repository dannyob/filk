.PHONY: build test test-unit test-integration test-e2e test-all clean coverage help

# Build all binaries
build:
	@echo "Building binaries..."
	@mkdir -p bin
	go build -o bin/filk-make-car ./cmd/filk-make-car
	go build -o bin/filk-find-sp ./cmd/filk-find-sp
	go build -o bin/filk-make-deal ./cmd/filk-make-deal
	@echo "✅ Built 3 binaries in bin/"

# Install to $GOPATH/bin
install:
	@echo "Installing binaries..."
	go install ./cmd/...
	@echo "✅ Installed to $$(go env GOPATH)/bin"

# Unit tests only (fast, no external dependencies)
test: test-unit

test-unit:
	@echo "Running unit tests..."
	go test ./cmd/... ./pkg/... ./internal/...

# Integration tests (require Singularity packages)
test-integration:
	@echo "Running integration tests..."
	go test -tags=integration ./test/integration/...

# E2E tests (require built binaries)
test-e2e: build
	@echo "Running E2E tests..."
	go test -tags=e2e -v ./test/e2e/...

# Run all tests
test-all: test-unit test-integration test-e2e
	@echo "✅ All tests passed"

# Coverage report
coverage:
	@echo "Generating coverage report..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f *.car
	find . -name "*.test" -delete
	@echo "✅ Cleaned"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✅ Formatted"

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@which golangci-lint > /dev/null || (echo "❌ golangci-lint not installed. Install from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run
	@echo "✅ Lint passed"

# Run mod tidy
tidy:
	@echo "Tidying go.mod..."
	go mod tidy
	@echo "✅ Tidied"

# Help
help:
	@echo "filk - Filecoin onboarding tools"
	@echo ""
	@echo "Available targets:"
	@echo "  make build            - Build all binaries"
	@echo "  make install          - Install binaries to \$$GOPATH/bin"
	@echo "  make test             - Run unit tests (fast)"
	@echo "  make test-unit        - Run unit tests only"
	@echo "  make test-integration - Run integration tests"
	@echo "  make test-e2e         - Run end-to-end tests"
	@echo "  make test-all         - Run all tests"
	@echo "  make coverage         - Generate coverage report"
	@echo "  make clean            - Clean build artifacts"
	@echo "  make fmt              - Format code"
	@echo "  make lint             - Lint code (requires golangci-lint)"
	@echo "  make tidy             - Run go mod tidy"
	@echo "  make help             - Show this help"
