.PHONY: help build clean test test-coverage test-coverage-html debug debug-tui install-tools lint lint-fix hot-reload

# Variables
BINARY_NAME=mngfiles
BUILD_DIR=.build
COVERAGE_FILE=$(BUILD_DIR)/coverage.out
COVERAGE_HTML=$(BUILD_DIR)/coverage.html
DEBUG_PORT=2345

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: lint ## Build the binary
	@mkdir -p $(BUILD_DIR)
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "Binary created at $(BUILD_DIR)/$(BINARY_NAME)"

clean: ## Remove build artifacts
	@echo "Cleaning build directory..."
	@rm -rf $(BUILD_DIR)

test: ## Run tests
	@mkdir -p $(BUILD_DIR)
	@echo "Running tests..."
	@go test ./... -v

test-coverage: ## Run tests with coverage
	@mkdir -p $(BUILD_DIR)
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=$(COVERAGE_FILE)
	@go tool cover -func=$(COVERAGE_FILE)

test-coverage-html: test-coverage ## Run tests with coverage and open HTML report
	@echo "Generating HTML coverage report..."
	@go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "Opening coverage report in browser..."
	@open $(COVERAGE_HTML)

lint: ## Run golangci-lint
	@echo "Running linter..."
	@golangci-lint run

lint-fix: ## Run golangci-lint with auto-fix
	@echo "Running linter with auto-fix..."
	@golangci-lint run --fix

debug: ## Debug CLI mode with dlv (headless mode for TUI compatibility)
	@echo "Starting debugger in headless mode on port $(DEBUG_PORT)..."
	@echo "Connect with: dlv connect 127.0.0.1:$(DEBUG_PORT)"
	@dlv debug --headless --listen=:$(DEBUG_PORT) --api-version=2 .

debug-tui: ## Debug TUI mode with dlv (headless mode required for Bubble Tea)
	@echo "Starting TUI debugger in headless mode on port $(DEBUG_PORT)..."
	@echo "Connect with: dlv connect 127.0.0.1:$(DEBUG_PORT)"
	@echo "Note: Pass 'tui' argument after connecting to test TUI mode"
	@dlv debug --headless --listen=:$(DEBUG_PORT) --api-version=2 . -- tui

install-tools: ## Install development tools (dlv, golangci-lint)
	@echo "Installing delve debugger..."
	@go install github.com/go-delve/delve/cmd/dlv@latest
	@echo "Installing golangci-lint..."
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin
	@echo "Tools installed successfully"

hot-reload: ## auto builds and auto reloads tui
	@./scripts/hot-reload.sh
