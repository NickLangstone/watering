.PHONY: help build build-arm7 build-arm64 run stop test clean deploy

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: build-web ## Build for local development (includes web frontend)
	@echo "Building backend for local development..."
	@go build -o watering-dev ./cmd/watering
	@echo "Build complete: watering-dev"

build-web: ## Build web frontend
	@echo "Building web frontend..."
	@cd web && \
		(source ~/.nvm/nvm.sh && nvm use 22 2>/dev/null || true) && \
		([ -d node_modules ] || npm install) && \
		npm run build
	@echo "Preparing web assets for embedding..."
	@mkdir -p cmd/watering/web
	@rm -rf cmd/watering/web/dist
	@cp -r web/dist cmd/watering/web/
	@echo "Web build complete"

build-arm6: build-web ## Build for all Raspberry Pi models (ARMv6, pure Go)
	@echo "Building for all Raspberry Pi models (ARMv6, pure Go SQLite)..."
	@GOOS=linux GOARCH=arm GOARM=6 go build -o watering-arm6 ./cmd/watering
	@echo "Build complete: watering-arm6 (works on all Pi models)"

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
	@rm -f watering-dev watering-arm6 watering-arm7 watering-arm64 watering
	@rm -f watering.db
	@rm -rf logs/ deploy/ deploy-web/ cmd/watering/web/
	@echo "Clean complete"

deploy: build-arm6 ## Deploy to Raspberry Pi (requires SSH access)
	@./scripts/deploy.sh arm6

deploy-manual: build-arm6 ## Show manual deployment instructions
	@./scripts/deploy-manual.sh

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

