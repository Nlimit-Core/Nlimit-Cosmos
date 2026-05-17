.PHONY: help test build fmt lint clean docker-up docker-down

help:
	@echo "Available commands:"
	@echo "  make test         - Run tests"
	@echo "  make build        - Build project"
	@echo "  make fmt          - Format code"
	@echo "  make lint         - Lint code"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-up    - Start Docker services"
	@echo "  make docker-down  - Stop Docker services"

.DEFAULT_GOAL := help

test:
	@echo "Running tests..."
	go test ./...

build:
	@echo "Building orchestrator..."
	cd orchestrator && go build -o ../bin/orchestrator ./cmd

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Linting code..."
	golangci-lint run ./...

clean:
	@echo "Cleaning..."
	rm -rf bin/
	go clean

docker-up:
	@echo "Starting Docker services..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker services..."
	docker-compose down

docker-logs:
	@echo "Showing logs..."
	docker-compose logs -f
