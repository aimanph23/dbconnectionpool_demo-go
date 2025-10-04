.PHONY: build run test clean install help

# Application name
APP_NAME=connection-pool-demo

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(APP_NAME) main.go
	@echo "Build complete: ./$(APP_NAME)"

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	@go run main.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Install dependencies
install:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(APP_NAME)
	@rm -rf bin/
	@echo "Clean complete"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete"

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run
	@echo "Lint complete"

# Run the application with hot reload (requires air)
dev:
	@echo "Starting development server with hot reload..."
	@air

# Create database schema
db-schema:
	@echo "Creating database schema..."
	@psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME) -f sql/schema.sql
	@echo "Schema created"

# Load sample data
db-data:
	@echo "Loading sample data..."
	@psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME) -f sql/data.sql
	@echo "Sample data loaded"

# Help command
help:
	@echo "Available commands:"
	@echo "  make build      - Build the application"
	@echo "  make run        - Run the application"
	@echo "  make test       - Run tests"
	@echo "  make install    - Install dependencies"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make fmt        - Format code"
	@echo "  make lint       - Run linter"
	@echo "  make dev        - Run with hot reload (requires air)"
	@echo "  make db-schema  - Create database schema"
	@echo "  make db-data    - Load sample data"
	@echo "  make help       - Show this help message"

