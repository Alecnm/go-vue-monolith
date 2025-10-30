# Makefile for Go Vue Framework

.PHONY: test test-unit test-integration test-coverage test-verbose clean build dev help

# Default target
all: test build

# Run all tests
test:
	@echo "Running all tests..."
	go test ./...

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test ./internal/...

# Run integration tests only
test-integration:
	@echo "Running integration tests..."
	go test ./tests/integration/...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with verbose output
test-verbose:
	@echo "Running tests with verbose output..."
	go test -v ./...

# Run tests and generate coverage for CI
test-ci:
	@echo "Running tests for CI..."
	go test -race -covermode=atomic -coverprofile=coverage.out ./...

# Clean test artifacts
clean:
	@echo "Cleaning test artifacts..."
	rm -f coverage.out coverage.html

# Build the application
build:
	@echo "Building application..."
	go build -o ./bin/go-vue-framework.exe ./cmd/server/main.go

# Run in development mode
dev:
	@echo "Running in development mode..."
	go run ./cmd/server/main.go

# Run specific test package
test-package:
	@echo "Running tests for specific package..."
	@if [ -z "$(PKG)" ]; then \
		echo "Usage: make test-package PKG=./internal/auth"; \
		exit 1; \
	fi
	go test -v $(PKG)

# Run tests with race detection
test-race:
	@echo "Running tests with race detection..."
	go test -race ./...

# Benchmark tests
benchmark:
	@echo "Running benchmark tests..."
	go test -bench=. ./...

# Show test coverage in terminal
coverage:
	@echo "Showing test coverage..."
	go test -cover ./...

# Help target
help:
	@echo "Available targets:"
	@echo "  test           - Run all tests"
	@echo "  test-unit      - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  test-verbose   - Run tests with verbose output"
	@echo "  test-ci        - Run tests for CI with race detection"
	@echo "  test-race      - Run tests with race detection"
	@echo "  test-package   - Run tests for specific package (use PKG=path)"
	@echo "  benchmark      - Run benchmark tests"
	@echo "  coverage       - Show test coverage in terminal"
	@echo "  clean          - Clean test artifacts"
	@echo "  build          - Build the application"
	@echo "  dev            - Run in development mode"
	@echo "  help           - Show this help message"