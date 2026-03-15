.PHONY: help build run dev docker-up docker-down seed migrate lint test clean

APP_NAME := metro-platform
BINARY   := bin/$(APP_NAME)
MAIN     := ./cmd/server
SEED     := ./scripts/seed.go

# Load .env if it exists
ifneq (,$(wildcard .env))
	include .env
	export
endif

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

## ── Build ────────────────────────────────────────────────────────────────────
build: ## Compile binary
	@echo "Building $(APP_NAME)..."
	@mkdir -p bin
	go build -ldflags="-s -w" -o $(BINARY) $(MAIN)
	@echo "Binary: $(BINARY)"

## ── Run ─────────────────────────────────────────────────────────────────────
run: build ## Build and run the server
	./$(BINARY)

dev: ## Run with live reload (requires air: go install github.com/air-verse/air@latest)
	air

## ── Docker ───────────────────────────────────────────────────────────────────
docker-up: ## Start PostgreSQL + Redis containers
	docker compose up -d --wait
	@echo "Services up. PostgreSQL on :5432, Redis on :6379"

docker-down: ## Stop and remove containers
	docker compose down

docker-clean: ## Stop containers and remove volumes
	docker compose down -v

docker-logs: ## Tail container logs
	docker compose logs -f

## ── Database ─────────────────────────────────────────────────────────────────
migrate: ## Run GORM auto-migrations (via server startup)
	@echo "Migrations run automatically on server startup."

seed: ## Seed Bangalore Metro stations, trains, fare rules, sample schedules
	@echo "Running database seed..."
	cp .env.example .env 2>/dev/null || true
	go run $(SEED)

setup: docker-up ## Full local setup: start containers + seed data
	@echo "Waiting for DB to be ready..."
	@sleep 3
	$(MAKE) seed

## ── Quality ──────────────────────────────────────────────────────────────────
lint: ## Run golangci-lint
	golangci-lint run ./...

test: ## Run unit tests
	go test ./... -v -race -coverprofile=coverage.out

test-cover: test ## Show test coverage in browser
	go tool cover -html=coverage.out

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy go modules
	go mod tidy

## ── Misc ─────────────────────────────────────────────────────────────────────
clean: ## Remove build artifacts
	rm -rf bin/ coverage.out

env: ## Copy .env.example to .env
	@cp -n .env.example .env && echo "Created .env from .env.example" || echo ".env already exists"
