.PHONY: help build run docker-build docker-up docker-down docker-logs test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Go application
	go build -o netria .

run: ## Run the application locally
	go run main.go

test: ## Run tests
	go test -v ./...

deps: ## Download Go dependencies
	go mod download
	go mod tidy

docker-build: ## Build Docker image
	docker-compose build

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

docker-restart: ## Restart Docker containers
	docker-compose restart

docker-clean: ## Stop and remove containers, networks, and volumes
	docker-compose down -v

clean: ## Clean build artifacts
	rm -f netria
	rm -rf logs/

lint: ## Run linter
	golangci-lint run

fmt: ## Format Go code
	go fmt ./...

.DEFAULT_GOAL := help
