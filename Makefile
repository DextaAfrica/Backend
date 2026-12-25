# ==============================================================================
# Dexta Africa Backend — DevOps & Development Makefile
# ==============================================================================
SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

# Project & Build Metadata
APP_NAME        ?= dexta-backend
BIN_DIR         ?= bin
API_BIN         ?= $(BIN_DIR)/api
SEEDER_BIN      ?= $(BIN_DIR)/seeder
VERSION         ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT          ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE      ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS         := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(BUILD_DATE)

# Docker & Compose Configuration
DOCKER_COMPOSE      ?= docker compose
COMPOSE_DEV_FILE    ?= docker-compose.dev.yml
COMPOSE_PROD_FILE   ?= docker-compose.yml
ENV_FILE            ?= .env
PROJECT             ?=

COMPOSE_PROD_FLAGS  := -f $(COMPOSE_PROD_FILE) --env-file $(ENV_FILE) $(if $(PROJECT),-p $(PROJECT),)
COMPOSE_DEV_FLAGS   := -f $(COMPOSE_DEV_FILE)

# Database Migrations
MIGRATIONS_DIR  ?= internal/db/migrations

# Colors for help output
CYAN  := \033[36m
BOLD  := \033[1m
RESET := \033[0m

.PHONY: help env \
        run build build-seeder seed test test-race test-cover vet lint fmt tidy clean \
        migrate-up migrate-down migrate-version migrate-create db-shell \
        dev dev-up dev-bg dev-down dev-restart dev-logs dev-shell dev-clean \
        prod prod-up prod-bg prod-down prod-logs prod-ps \
        docker-build-dev docker-build-prod

# ------------------------------------------------------------------------------
# General
# ------------------------------------------------------------------------------
help: ## Show this help message
	@printf "\n$(BOLD)Dexta Africa Backend — Available Targets$(RESET)\n"
	@awk 'BEGIN {FS = ":.*##"; section=""} \
		/^# ---/ { getline; sub(/^# /, ""); section=$$0; getline; next } \
		/^[a-zA-Z0-9_-]+:.*##/ { \
			if (section != prev_section) { \
				printf "\n$(BOLD)%s$(RESET)\n", section; \
				prev_section = section; \
			} \
			printf "  $(CYAN)%-22s$(RESET) %s\n", $$1, $$2 \
		}' $(MAKEFILE_LIST)
	@printf "\n$(BOLD)Examples:$(RESET)\n"
	@printf "  make dev                                         # Start hot-reload dev stack\n"
	@printf "  make prod ENV_FILE=.env.ops PROJECT=dexta-ops    # Start isolated portal stack\n"
	@printf "  make migrate-create NAME=add_audit_index         # Create new SQL migration\n\n"

env: ## Create .env from .env.example if it does not exist
	@if [ ! -f .env ]; then \
		cp .env.example .env && echo "Created .env from .env.example — fill in secrets before running."; \
	else \
		echo ".env already exists."; \
	fi

# ------------------------------------------------------------------------------
# Local Development (Go)
# ------------------------------------------------------------------------------
run: ## Run the API server locally with go run
	go run ./cmd/api

build: ## Build production API binary to bin/api
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(API_BIN) ./cmd/api

build-seeder: ## Build seeder binary to bin/seeder
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(SEEDER_BIN) ./cmd/seeder

seed: ## Run the database seeder locally
	go run ./cmd/seeder

test: ## Run unit tests
	go test ./...

test-race: ## Run unit tests with the race detector (matches CI)
	go test -race ./...

test-cover: ## Run tests and generate HTML coverage report
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

vet: ## Run go vet across all packages
	go vet ./...

lint: ## Run golangci-lint (falls back to go vet if not installed)
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found; falling back to go vet"; \
		go vet ./...; \
	fi

fmt: ## Format Go source files
	gofmt -s -w .

tidy: ## Tidy and verify Go module dependencies
	go mod tidy
	go mod verify

clean: ## Remove build artifacts and temporary files
	rm -rf $(BIN_DIR) tmp/ coverage.out coverage.html

# ------------------------------------------------------------------------------
# Database & Migrations
# ------------------------------------------------------------------------------
migrate-up: ## Apply all pending database migrations (requires DATABASE_URL)
	@test -n "$${DATABASE_URL:-}" || (echo "Error: DATABASE_URL is not set" && exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" up

migrate-down: ## Roll back the last database migration (requires DATABASE_URL)
	@test -n "$${DATABASE_URL:-}" || (echo "Error: DATABASE_URL is not set" && exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" down 1

migrate-version: ## Show current database migration version (requires DATABASE_URL)
	@test -n "$${DATABASE_URL:-}" || (echo "Error: DATABASE_URL is not set" && exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" version

migrate-create: ## Create a new migration pair (usage: make migrate-create NAME=foo)
	@test -n "$(NAME)" || (echo "Error: NAME is required (e.g. make migrate-create NAME=add_users)" && exit 1)
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

db-shell: ## Open a psql shell inside the dev Postgres container
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) exec postgres psql -U dexta -d dexta

# ------------------------------------------------------------------------------
# Docker — Development
# ------------------------------------------------------------------------------
dev-up: ## Build and start hot-reloading dev stack (air + Postgres + Redis)
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) up --build

dev: dev-up ## Alias for dev-up

dev-bg: ## Build and start hot-reloading dev stack in background
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) up --build -d

dev-down: ## Stop and remove dev stack containers
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) down

dev-restart: ## Restart the dev API container
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) restart api

dev-logs: ## Tail logs from the dev stack
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) logs -f

dev-shell: ## Open an interactive shell inside the dev API container
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) exec api sh

dev-clean: ## Stop dev stack and remove its volumes (wipes dev DB!)
	$(DOCKER_COMPOSE) $(COMPOSE_DEV_FLAGS) down -v --remove-orphans

# ------------------------------------------------------------------------------
# Docker — Production & Multi-Portal
# ------------------------------------------------------------------------------
prod-up: ## Build and start production-shaped stack (supports ENV_FILE & PROJECT)
	$(DOCKER_COMPOSE) $(COMPOSE_PROD_FLAGS) up --build

prod: prod-up ## Alias for prod-up

prod-bg: ## Build and start production-shaped stack in background (detached)
	$(DOCKER_COMPOSE) $(COMPOSE_PROD_FLAGS) up --build -d

prod-down: ## Stop and remove production stack containers
	$(DOCKER_COMPOSE) $(COMPOSE_PROD_FLAGS) down

prod-logs: ## Tail logs from the production stack
	$(DOCKER_COMPOSE) $(COMPOSE_PROD_FLAGS) logs -f

prod-ps: ## Show status of production stack containers
	$(DOCKER_COMPOSE) $(COMPOSE_PROD_FLAGS) ps

docker-build-dev: ## Build the development Docker image standalone
	docker build -f Dockerfile.dev -t $(APP_NAME):dev .

docker-build-prod: ## Build the production Docker image standalone
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-f Dockerfile \
		-t $(APP_NAME):$(VERSION) \
		-t $(APP_NAME):latest .
