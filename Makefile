# Makefile for Go Fiber Backend

.PHONY: help run build clean test dev install deps

# Default target
help:
	@echo "Available commands:"
	@echo "  run     - Run the application"
	@echo "  build   - Build the application"
	@echo "  dev     - Run in development mode with hot reload (if air is installed)"
	@echo "  test    - Run tests"
	@echo "  clean   - Clean build artifacts"
	@echo "  install - Install dependencies"
	@echo "  deps    - Download dependencies"
	@echo "  format  - Format code"
	@echo "  lint    - Lint code (if golangci-lint is installed)"

# Run the application
run:
	@echo "🚀 Starting Go Fiber Backend..."
	go run main.go

# Build the application
build:
	@echo "🔨 Building application..."
	go build -o app main.go
	@echo "✅ Build complete! Run with ./app"

# Development mode (requires air: go install github.com/cosmtrek/air@latest)
dev:
	@if command -v air > /dev/null; then \
		echo "🔄 Starting development mode with hot reload..."; \
		air; \
	else \
		echo "⚠️  Air not found. Installing air for hot reload..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# Install dependencies
install: deps

# Download dependencies
deps:
	@echo "📦 Downloading dependencies..."
	go mod download
	go mod tidy

# Run tests
test:
	@echo "🧪 Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "🧹 Cleaning up..."
	go clean
	rm -f app

# Format code
format:
	@echo "💄 Formatting code..."
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	@if command -v golangci-lint > /dev/null; then \
		echo "🔍 Linting code..."; \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint not found. Install with: brew install golangci-lint"; \
		echo "Running basic go vet instead..."; \
		go vet ./...; \
	fi

# Show project info
info:
	@echo "📋 Project Information:"
	@echo "  Name: temp-backend"
	@echo "  Language: Go"
	@echo "  Framework: Fiber v2"
	@echo "  Port: 3000"
	@echo "  Health Check: http://localhost:3000/api/v1/health"
