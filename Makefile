SQLC_VERSION := v1.29.0
DB_URL ?= postgres://enduranceos:enduranceos@localhost:5432/enduranceos?sslmode=disable

.PHONY: help db api web dev sqlc test lint build docker clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

db: ## Start Postgres in Docker
	docker compose up -d db

api: ## Run the Go API (loads .env if present)
	cd backend && set -a && [ -f ../.env ] && . ../.env; set +a; DATABASE_URL="$${DATABASE_URL:-$(DB_URL)}" go run ./cmd/server

web: ## Run the Vite dev server (proxies /api to :8080)
	cd frontend && npm run dev

dev: db ## Start Postgres, then the API and web dev servers together
	@$(MAKE) -j2 api web

sqlc: ## Regenerate Go code from SQL (backend/internal/store/queries)
	cd backend && go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

test: ## Run backend tests and frontend type-check
	cd backend && go vet ./... && go test ./...
	cd frontend && npm run typecheck

build: ## Production build of both halves
	cd frontend && npm run build
	cd backend && go build -o ../bin/enduranceos ./cmd/server

docker: ## Build and run the full stack in Docker
	docker compose --profile app up --build

clean:
	rm -rf bin frontend/dist
