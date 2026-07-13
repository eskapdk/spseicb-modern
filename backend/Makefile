.PHONY: run test test-coverage lint migrate-up migrate-down help

.DEFAULT_GOAL := help

help:
	@echo "Available commands:"
	@echo "  make run            - Run application"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make lint           - Run linter"
	@echo "  make migrate-up     - Run migrations"
	@echo "  make migrate-down   - Rollback last migration"

run:
	@echo "Starting backend server..."
	go run cmd/api/main.go

test:
	@echo "Running tests..."
	go test -v -race ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint:
	@echo "Running linter..."
	golangci-lint run

migrate-up:
	@echo "Running migrations..."
	migrate -path migrations -database "postgresql://spseicb:spseicb123@localhost:5432/spseicb_dev?sslmode=disable" up

migrate-down:
	@echo "Rolling back last migration..."
	migrate -path migrations -database "postgresql://spseicb:spseicb123@localhost:5432/spseicb_dev?sslmode=disable" down 1