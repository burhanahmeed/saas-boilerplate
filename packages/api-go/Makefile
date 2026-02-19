.PHONY: build run test clean dev migrate-up migrate-down

# Build variables
APP_NAME=api-go
BUILD_DIR=bin
GO_FILES=$(shell find . -name '*.go' -type f)

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

# Run the application
run: build
	@echo "Running $(APP_NAME)..."
	@./$(BUILD_DIR)/$(APP_NAME)

# Run directly with go run
dev:
	@echo "Running $(APP_NAME) in development mode..."
	@go run ./cmd/server

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# Run migrations up
migrate-up:
	@echo "Running migrations up..."
	@go run ./migrations/migrate.go up

# Run migrations down
migrate-down:
	@echo "Running migrations down..."
	@go run ./migrations/migrate.go down

# Create new migration
migration-create:
	@read -p "Migration name: " name; \
	timestamp=$$(date +%Y%m%d%H%M%S); \
	filename="migrations/$${timestamp}_$${name}.up.sql"; \
	echo "-- Migration: $$name" > $$filename; \
	echo "CREATE INDEX IF NOT EXISTS concurrently;" >> $$filename; \
	echo "Created migration: $$filename"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Build for production (Linux)
build-linux:
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./cmd/server

# Build for production (macOS)
build-mac:
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/server
	@GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(APP_NAME)-darwin-arm64 ./cmd/server

# Build for production (Windows)
build-windows:
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/server

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .

# Run with docker compose
docker-up:
	@echo "Starting services with docker compose..."
	@docker-compose up -d

# Stop docker compose
docker-down:
	@echo "Stopping docker compose..."
	@docker-compose down

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  run            - Build and run the application"
	@echo "  dev            - Run directly with go run"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  clean          - Clean build artifacts"
	@echo "  migrate-up     - Run migrations up"
	@echo "  migrate-down   - Run migrations down"
	@echo "  deps           - Install dependencies"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter"
	@echo "  build-linux    - Build for Linux"
	@echo "  build-mac      - Build for macOS"
	@echo "  build-windows  - Build for Windows"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-up      - Start with docker compose"
	@echo "  docker-down    - Stop docker compose"
