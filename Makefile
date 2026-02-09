.PHONY: help build run migrate-up migrate-down migrate-status migrate-create dev clean test

# Variables
APP_NAME=menu-crud-api
CMD_SERVER=cmd/server/main.go
CMD_MIGRATION=cmd/migration/main.go
MIGRATIONS_DIR=./migrations

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@go build -o bin/server $(CMD_SERVER)
	@go build -o bin/migration $(CMD_MIGRATION)
	@echo "Build completed!"

run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run $(CMD_SERVER)

dev: ## Run in development mode with hot reload (requires air)
	@echo "Running in development mode..."
	@air

migrate-up: ## Run all pending migrations
	@echo "Running migrations..."
	@go run $(CMD_MIGRATION) -dir $(MIGRATIONS_DIR) up

migrate-down: ## Rollback last migration
	@echo "Rolling back migration..."
	@go run $(CMD_MIGRATION) -dir $(MIGRATIONS_DIR) down

migrate-status: ## Show migration status
	@echo "Migration status:"
	@go run $(CMD_MIGRATION) -dir $(MIGRATIONS_DIR) status

migrate-create: ## Create a new migration file (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration $(NAME)..."
	@goose -dir $(MIGRATIONS_DIR) create $(NAME) sql

migrate-reset: ## Reset database (down all, then up all)
	@echo "Resetting database..."
	@go run $(CMD_MIGRATION) -dir $(MIGRATIONS_DIR) reset

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean completed!"

test: ## Run tests
	@echo "Running tests..."
	@go test -v -cover ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@docker-compose up -d

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@docker-compose down

docker-logs: ## Show Docker logs
	@docker-compose logs -f

install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/pressly/goose/v3/cmd/goose@latest
	@go install github.com/air-verse/air@latest
	@echo "Tools installed!"
