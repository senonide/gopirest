.PHONY: lint test build-debug build run server clean help dev-setup dev-start dev-stop dev-restart docker-build test-integration

# Default target
help:
	@echo "Available commands:"
	@echo ""
	@echo "Development:"
	@echo "  dev-setup      - Setup local development environment"
	@echo "  dev-start      - Start MongoDB with Docker Compose"
	@echo "  dev-stop       - Stop local development services"
	@echo "  dev-restart    - Restart local development services"
	@echo "  run            - Run the server directly with go run"
	@echo ""
	@echo "Building:"
	@echo "  build          - Build the server binary"
	@echo "  build-debug    - Build debug version"
	@echo "  docker-build   - Build Docker image"
	@echo "  server         - Build and run the server binary"
	@echo ""
	@echo "Testing:"
	@echo "  test           - Run unit tests with race detection"
	@echo "  test-verbose   - Run tests with verbose output"
	@echo "  test-integration - Run MongoDB integration tests"
	@echo ""
	@echo "Quality:"
	@echo "  lint           - Run golangci-lint"
	@echo "  lint-fix       - Run linter with auto-fix"
	@echo "  clean          - Clean build artifacts"
	@echo "  check          - Run all checks (deps, lint, test)"

# Development commands
dev-setup:
	@echo "Setting up local development environment..."
	@echo "✓ Using embedded configuration (no external config needed)"
	@echo "✓ Run 'make dev-start' to start MongoDB"

dev-start:
	@echo "Starting MongoDB with Docker Compose..."
	@docker compose up -d mongodb mongo-express
	@echo "✓ MongoDB is running on localhost:27017"
	@echo "✓ Mongo Express is available at http://localhost:8081"

dev-stop:
	@echo "Stopping development services..."
	@docker compose down

dev-restart: dev-stop dev-start

# Building commands
build-debug:
	@echo "Building debug version..."
	@mkdir -p build
	@go build -gcflags="all=-N -l" -o build/gopirest-debug cmd/server/main.go

build:
	@echo "Building production binary..."
	@mkdir -p build
	@go build -ldflags="-s -w" -o build/gopirest cmd/server/main.go

docker-build:
	@echo "Building Docker image..."
	@docker build -t gopirest:latest .

run:
	@echo "Starting server in development mode..."
	@GO_ENV=local go run cmd/server/main.go

server: build
	@echo "Starting gopirest server on port 8080..."
	@./build/gopirest

# Testing commands
test:
	@echo "Running unit tests..."
	@go test -race -count=1 ./...

test-verbose:
	@echo "Running tests with verbose output..."
	@go test -race -count=1 -v ./...

test-integration:
	@echo "Running MongoDB integration tests..."
	@chmod +x scripts/test_mongodb.sh
	@./scripts/test_mongodb.sh

# Quality commands
lint:
	@echo "Running linters..."
	@golangci-lint run --config .golangci.yml

lint-fix:
	@echo "Running linters with auto-fix..."
	@golangci-lint run --config .golangci.yml --fix

# Cleanup
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf build/
	@docker compose down -v 2>/dev/null || true
	@echo "✓ Build artifacts cleaned"
	@echo "✓ Docker volumes removed"

# Utility commands
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Example commands
example-config:
	@echo "Running configuration example..."
	@go run examples/config_example.go

# Full validation
check: deps lint test
	@echo "✓ All checks passed!"

# Development workflow
dev-full: dev-setup dev-start
	@echo "✓ Full development environment ready!"
	@echo "  - MongoDB: http://localhost:27017"
	@echo "  - Mongo Express: http://localhost:8081"
	@echo "  - Run 'make run' to start the API server"
