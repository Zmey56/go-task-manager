.PHONY: all build test coverage coverage-html clean run run-dev help lint format check deps tidy bench

# Build configuration
BINARY_NAME=go-backend
BUILD_DIR=bin
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html

# Go configuration
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GORUN=$(GOCMD) run
GOCLEAN=$(GOCMD) clean
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Build flags
LDFLAGS=-ldflags "-s -w"
BUILD_FLAGS=-v

# Colors for output
GREEN=\033[0;32m
YELLOW=\033[0;33m
RED=\033[0;31m
NC=\033[0m # No Color

# Default target
all: clean build test ## Build and test the application

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}'

# Build targets
build: ## Build the application
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server
	@echo "$(GREEN)Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

build-local: ## Build the application in current directory
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	$(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BINARY_NAME) ./cmd/server
	@echo "$(GREEN)Build complete: $(BINARY_NAME)$(NC)"

# Run targets
run: build ## Build and run the application
	@echo "$(GREEN)Running $(BINARY_NAME)...$(NC)"
	./$(BUILD_DIR)/$(BINARY_NAME)

run-dev: ## Run the application in development mode (without building binary)
	@echo "$(GREEN)Running in development mode...$(NC)"
	$(GORUN) ./cmd/server

# Test targets
test: ## Run all tests
	@echo "$(GREEN)Running tests...$(NC)"
	$(GOTEST) -v $(shell go list ./... | grep -v /examples)

test-short: ## Run tests in short mode (skip long-running tests)
	@echo "$(GREEN)Running short tests...$(NC)"
	$(GOTEST) -v -short $(shell go list ./... | grep -v /examples)

test-race: ## Run tests with race detector
	@echo "$(GREEN)Running tests with race detector...$(NC)"
	$(GOTEST) -v -race $(shell go list ./... | grep -v /examples)

coverage: ## Generate test coverage report
	@echo "$(GREEN)Generating coverage report...$(NC)"
	$(GOTEST) -coverprofile=$(COVERAGE_FILE) $(shell go list ./... | grep -v /examples)
	$(GOCMD) tool cover -func=$(COVERAGE_FILE)
	@echo "$(GREEN)Coverage report saved to $(COVERAGE_FILE)$(NC)"

coverage-html: coverage ## Generate HTML coverage report
	@echo "$(GREEN)Generating HTML coverage report...$(NC)"
	$(GOCMD) tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "$(GREEN)HTML coverage report saved to $(COVERAGE_HTML)$(NC)"
	@echo "$(YELLOW)Open $(COVERAGE_HTML) in a browser to view the report$(NC)"

bench: ## Run benchmarks
	@echo "$(GREEN)Running benchmarks...$(NC)"
	$(GOTEST) -bench=. -benchmem $(shell go list ./... | grep -v /examples)

# Code quality targets
lint: ## Run linter (requires golangci-lint)
	@echo "$(GREEN)Running linter...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(NC)"; \
		exit 1; \
	fi

format: ## Format source code
	@echo "$(GREEN)Formatting code...$(NC)"
	$(GOFMT) ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "$(YELLOW)goimports not installed. Install with: go install golang.org/x/tools/cmd/goimports@latest$(NC)"; \
	fi
	@echo "$(GREEN)Code formatted$(NC)"

vet: ## Run go vet
	@echo "$(GREEN)Running go vet...$(NC)"
	$(GOVET) ./...

check: vet ## Run all static analysis checks
	@echo "$(GREEN)Running static analysis...$(NC)"
	@if command -v staticcheck >/dev/null 2>&1; then \
		staticcheck ./...; \
	else \
		echo "$(YELLOW)staticcheck not installed. Install with: go install honnef.co/go/tools/cmd/staticcheck@latest$(NC)"; \
	fi

# Dependency management
deps: ## Download dependencies
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	$(GOMOD) download
	@echo "$(GREEN)Dependencies downloaded$(NC)"

tidy: ## Tidy and verify dependencies
	@echo "$(GREEN)Tidying dependencies...$(NC)"
	$(GOMOD) tidy
	$(GOMOD) verify
	@echo "$(GREEN)Dependencies tidied$(NC)"

# Clean targets
clean: ## Clean build artifacts
	@echo "$(GREEN)Cleaning build artifacts...$(NC)"
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)
	rm -f $(COVERAGE_FILE)
	rm -f $(COVERAGE_HTML)
	rm -f data.json.backup
	@echo "$(GREEN)Clean complete$(NC)"

clean-all: clean ## Clean all artifacts including runtime data
	@echo "$(YELLOW)Cleaning all artifacts including runtime data...$(NC)"
	rm -f data.json
	@echo "$(GREEN)Full clean complete$(NC)"

# Docker targets (for future use)
docker-build: ## Build Docker image
	@echo "$(GREEN)Building Docker image...$(NC)"
	docker build -t $(BINARY_NAME):latest .

docker-run: ## Run Docker container
	@echo "$(GREEN)Running Docker container...$(NC)"
	docker run -p 8080:8080 $(BINARY_NAME):latest

# Development helpers
watch: ## Watch for changes and rebuild (requires entr)
	@echo "$(GREEN)Watching for changes...$(NC)"
	@if command -v entr >/dev/null 2>&1; then \
		find . -name '*.go' | entr -r make run-dev; \
	else \
		echo "$(YELLOW)entr not installed. Install with: brew install entr$(NC)"; \
		exit 1; \
	fi

# Information targets
version: ## Show Go version
	@$(GOCMD) version

env: ## Show Go environment
	@$(GOCMD) env

info: ## Show project information
	@echo "$(GREEN)Project Information$(NC)"
	@echo "  Binary:     $(BINARY_NAME)"
	@echo "  Build Dir:  $(BUILD_DIR)"
	@echo "  Main:       ./cmd/server"
	@echo "  Go Version: $$($(GOCMD) version | cut -d' ' -f3)"
	@echo ""
	@echo "$(GREEN)Source Files$(NC)"
	@find ./cmd ./internal -name '*.go' ! -name '*_test.go' 2>/dev/null | wc -l | xargs echo "  Go files:"
	@find ./cmd ./internal -name '*_test.go' 2>/dev/null | wc -l | xargs echo "  Test files:"
	@echo ""
	@echo "$(GREEN)Package Structure$(NC)"
	@echo "  cmd/server/       - Application entry point"
	@echo "  internal/cache/   - In-memory cache"
	@echo "  internal/handlers/- HTTP handlers"
	@echo "  internal/logger/  - Structured logging"
	@echo "  internal/metrics/ - Prometheus metrics"
	@echo "  internal/middleware/ - HTTP middleware"
	@echo "  internal/models/  - Data models"
	@echo "  internal/persistence/ - File persistence"
	@echo "  internal/server/  - HTTP server"
	@echo "  internal/store/   - Data store"
	@echo "  internal/validation/ - Request validation"
