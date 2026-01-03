.PHONY: help run build build-prod test test-coverage test-verbose clean swagger fmt lint docker-build docker-run install-tools

# Variables
APP_NAME=bookmark-management
BINARY_NAME=bookmark-management
MAIN_PATH=cmd/main.go
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Default target
help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

# Development
run: ## Run the application
	@echo "Starting $(APP_NAME)..."
	$(GORUN) $(MAIN_PATH)

dev: ## Run with hot reload (requires air)
	@echo "Starting $(APP_NAME) with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Error: air is not installed. Install it with: go install github.com/air-verse/air@latest"; \
		exit 1; \
	fi

# Building
build: ## Build the application
	@echo "Building $(APP_NAME)..."
	$(GOBUILD) -o bin/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: bin/$(BINARY_NAME)"

build-prod: ## Build for production with optimizations
	@echo "Building $(APP_NAME) for production..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) \
		-ldflags="-w -s" \
		-a -installsuffix cgo \
		-o bin/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Production build complete: bin/$(BINARY_NAME)"

# Testing
test: ## Run all tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...
	@echo "Coverage report generated: $(COVERAGE_FILE)"
	@$(GOCMD) tool cover -func=$(COVERAGE_FILE)

test-coverage-html: test-coverage ## Generate HTML coverage report
	@echo "Generating HTML coverage report..."
	@$(GOCMD) tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "HTML coverage report generated: $(COVERAGE_HTML)"
	@open $(COVERAGE_HTML) 2>/dev/null || xdg-open $(COVERAGE_HTML) 2>/dev/null || echo "Open $(COVERAGE_HTML) in your browser"

test-verbose: ## Run tests with verbose output
	@echo "Running tests with verbose output..."
	$(GOTEST) -v -race ./...

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	$(GOTEST) -v ./internal/service/... ./internal/handler/...

test-integration: ## Run integration tests only
	@echo "Running integration tests..."
	$(GOTEST) -v ./internal/test/...

# Code Quality
fmt: ## Format Go code
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "Code formatted"

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "Error: golangci-lint is not installed. Install it from: https://golangci-lint.run/usage/install/"; \
		exit 1; \
	fi

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOVET) ./...

check: fmt vet lint ## Run all code quality checks

# Dependencies
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	@echo "Dependencies downloaded"

deps-tidy: ## Tidy dependencies
	@echo "Tidying dependencies..."
	$(GOMOD) tidy
	@echo "Dependencies tidied"

deps-verify: ## Verify dependencies
	@echo "Verifying dependencies..."
	$(GOMOD) verify
	@echo "Dependencies verified"

deps-update: ## Update all dependencies
	@echo "Updating dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy
	@echo "Dependencies updated"

# Swagger
swagger: ## Generate Swagger documentation
	@echo "Generating Swagger documentation..."
	@if command -v swag > /dev/null; then \
		swag init -g internal/api/api.go -o docs; \
		echo "Swagger documentation generated in docs/"; \
	else \
		echo "Error: swag is not installed. Install it with: go install github.com/swaggo/swag/cmd/swag@latest"; \
		exit 1; \
	fi

# Docker
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .
	@echo "Docker image built: $(APP_NAME):latest"

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -p 8000:8000 --env-file .env $(APP_NAME):latest

docker-stop: ## Stop Docker container
	@echo "Stopping Docker container..."
	docker stop $$(docker ps -q --filter ancestor=$(APP_NAME):latest)

# Database (for future use)
db-migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	# Add migration command here

db-migrate-down: ## Run database migrations down
	@echo "Running migrations down..."
	# Add migration command here

# Mocks
mocks: ## Generate mocks for testing
	@echo "Generating mocks..."
	@if command -v mockery > /dev/null; then \
		$(GOCMD) generate ./...; \
		echo "Mocks generated"; \
	else \
		echo "Error: mockery is not installed. Install it with: go install github.com/vektra/mockery/v2@latest"; \
		exit 1; \
	fi

# Installation
install-tools: ## Install development tools
	@echo "Installing development tools..."
	@echo "Installing swag..."
	@$(GOCMD) install github.com/swaggo/swag/cmd/swag@latest
	@echo "Installing golangci-lint..."
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin
	@echo "Installing air..."
	@$(GOCMD) install github.com/air-verse/air@latest
	@echo "Installing mockery..."
	@$(GOCMD) install github.com/vektra/mockery/v2@latest
	@echo "All tools installed"

# Cleanup
clean: ## Clean build artifacts and cache
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f $(COVERAGE_FILE) $(COVERAGE_HTML)
	@$(GOCMD) clean -cache -testcache
	@echo "Cleaned"

clean-all: clean ## Clean everything including dependencies
	@echo "Cleaning all..."
	@rm -rf vendor/
	@echo "All cleaned"

# Utility
version: ## Show Go version
	@$(GOCMD) version

info: ## Show project information
	@echo "Project: $(APP_NAME)"
	@echo "Binary: $(BINARY_NAME)"
	@echo "Main: $(MAIN_PATH)"
	@echo ""
	@echo "Go version:"
	@$(GOCMD) version
	@echo ""
	@echo "Dependencies:"
	@$(GOMOD) graph | wc -l | xargs echo "Total dependencies:"

# CI/CD
ci: deps fmt vet lint test ## Run CI pipeline
	@echo "CI pipeline completed successfully"

# Production
prod-build: clean build-prod ## Clean and build for production
	@echo "Production build ready"

# Quick start
setup: deps install-tools swagger ## Setup project for development
	@echo "Project setup complete"
	@echo "Run 'make run' to start the application"
