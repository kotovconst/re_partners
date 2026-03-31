.PHONY: help
help: ## Show this help message
	@echo "Packing Service - Available Commands"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: run
run: ## Run the application
	@go run cmd/server/main.go

.PHONY: build
build: ## Build the application
	@echo "Building application..."
	@go build -o bin/packing-service cmd/server/main.go
	@echo "Build complete!"

.PHONY: test
test: ## Run all tests
	@echo "Running tests..."
	@go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: deps
deps: ## Download dependencies
	@go mod download
	@go mod tidy

.PHONY: fmt
fmt: ## Format code
	@go fmt ./...
	@gofmt -s -w .

.PHONY: lint
lint: ## Run linter
	@golangci-lint run ./...

.PHONY: clean
clean: ## Clean build artifacts
	@rm -rf bin/
	@rm -rf coverage.*
	@echo "Clean complete!"

.PHONY: docker-build
docker-build: ## Build Docker image
	@docker build -t packing-service:latest .

.PHONY: docker-run
docker-run: ## Run with Docker
	@docker run -p 8080:8080 packing-service:latest

.PHONY: db-setup
db-setup: ## Setup database
	@echo "Setting up database..."
	@psql -c "CREATE DATABASE IF NOT EXISTS packing_service;"
	@psql -d packing_service -f db/schema/packing_schema.sql
	@echo "Database setup complete!"

.PHONY: db-reset
db-reset: ## Reset database
	@echo "Resetting database..."
	@psql -c "DROP DATABASE IF EXISTS packing_service;"
	@psql -c "CREATE DATABASE packing_service;"
	@psql -d packing_service -f db/schema/packing_schema.sql
	@echo "Database reset complete!"