.PHONY: run build test migrate seed clean help

# Default target
help:
	@echo "Available commands:"
	@echo "  run      - Run the application in development mode"
	@echo "  build    - Build the application binary"
	@echo "  test     - Run tests"
	@echo "  migrate  - Run database migrations"
	@echo "  seed     - Seed the database with sample data"
	@echo "  clean    - Clean build artifacts"
	@echo "  dev      - Run with hot reload (requires air)"

# Run the application
run:
	go run cmd/server/main.go

# Build the application
build:
	go build -o bin/pizza-api cmd/server/main.go

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Run database migrations
migrate:
	go run cmd/server/main.go

# Seed the database
seed:
	go run cmd/seed/main.go

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Development with hot reload (requires air)
dev:
	air

# Install air for hot reload
install-air:
	go install github.com/cosmtrek/air@latest

# Docker build
docker-build:
	docker build -t pizza-api-go .

# Docker run
docker-run:
	docker run -p 8000:8000 --env-file .env pizza-api-go

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod tidy
	go mod download

# Generate swagger docs (if using swag)
swagger:
	swag init -g cmd/server/main.go
