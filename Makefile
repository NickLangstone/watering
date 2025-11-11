.PHONY: help build build-arm7 build-arm64 run stop test clean deploy

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build for local development
	@echo "Building for local development..."
	@go build -o watering-dev ./cmd/watering
	@echo "Build complete: watering-dev"

build-arm7: ## Build for Raspberry Pi 3/4 (32-bit ARM)
	@echo "Building for Raspberry Pi 3/4 (32-bit ARM)..."
	@GOOS=linux GOARCH=arm GOARM=7 go build -o watering-arm7 ./cmd/watering
	@echo "Build complete: watering-arm7"

build-arm64: ## Build for Raspberry Pi 4/5 (64-bit ARM)
	@echo "Building for Raspberry Pi 4/5 (64-bit ARM)..."
	@GOOS=linux GOARCH=arm64 go build -o watering-arm64 ./cmd/watering
	@echo "Build complete: watering-arm64"

build-all: build-arm7 build-arm64 build ## Build for all platforms

run: build ## Build and run locally in development mode
	@echo "Starting watering system in development mode..."
	@./watering-dev -config=configs/config.yaml &

stop: ## Stop running watering system processes
	@echo "Stopping watering system..."
	@pkill -f watering-dev || echo "No watering-dev process found"
	@pkill -f "vite.*watering" || echo "No vite process found"
	@echo "Stop complete"

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -f watering-dev watering-arm7 watering-arm64 watering
	@rm -f watering.db
	@rm -rf logs/
	@echo "Clean complete"

deploy: build-arm7 ## Deploy to Raspberry Pi
	@./scripts/deploy.sh

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

lint: fmt vet ## Run linters

tidy: ## Tidy dependencies
	@echo "Tidying dependencies..."
	@go mod tidy

.DEFAULT_GOAL := help

