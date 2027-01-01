# Tunaique Cloud — Go + PostgreSQL backend and Vue 3 web portal.

SHELL := /bin/bash
.DEFAULT_GOAL := help

BIN     := $(CURDIR)/bin
GO_PKGS := ./cmd/... ./internal/... ./db/...

SQLC          ?= $(shell command -v sqlc 2>/dev/null || echo $(HOME)/go/bin/sqlc)
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null)
VP            ?= $(shell command -v vp 2>/dev/null || (test -x "$(HOME)/.vite-plus/bin/vp" && echo "$(HOME)/.vite-plus/bin/vp") || echo "./node_modules/.bin/vp")

# Pinned tool versions (shared with CI and .githooks/pre-commit).
GOLANGCI_LINT_VERSION ?= v2.14.0
SQLC_VERSION          ?= v1.31.1

# Env precedence: shell export > .env > defaults below.
SHELL_POSTGRES_USER     := $(POSTGRES_USER)
SHELL_POSTGRES_PASSWORD := $(POSTGRES_PASSWORD)
SHELL_POSTGRES_DB       := $(POSTGRES_DB)
SHELL_JWT_SECRET        := $(JWT_SECRET)

-include .env
export

POSTGRES_USER     ?= pos
POSTGRES_PASSWORD ?= pos
POSTGRES_DB       ?= senjapos
JWT_SECRET        ?= dev-only-secret-change-me-please-32-chars

ifneq ($(SHELL_POSTGRES_USER),)
override POSTGRES_USER := $(SHELL_POSTGRES_USER)
endif
ifneq ($(SHELL_POSTGRES_PASSWORD),)
override POSTGRES_PASSWORD := $(SHELL_POSTGRES_PASSWORD)
endif
ifneq ($(SHELL_POSTGRES_DB),)
override POSTGRES_DB := $(SHELL_POSTGRES_DB)
endif
ifneq ($(SHELL_JWT_SECRET),)
override JWT_SECRET := $(SHELL_JWT_SECRET)
endif

#@ Setup & Tools
.PHONY: setup tools hooks

setup: tools hooks web-install ## One-time setup for Go backend and web frontend (deps, tools, hooks, .env)
	@if [ ! -f .env ] && [ -f .env.example ]; then \
		cp .env.example .env; \
		echo "created .env from .env.example"; \
	fi
	go mod download
	@echo "setup complete. Next: 'make run' (API) and 'make web-dev' (web)."

tools: ## Install pinned developer tools (golangci-lint, sqlc)
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	@echo "golangci-lint $(GOLANGCI_LINT_VERSION) and sqlc $(SQLC_VERSION) installed to $$(go env GOPATH)/bin"

hooks: ## Install the git hooks (run once after cloning)
	@git config core.hooksPath .githooks
	@chmod +x .githooks/pre-commit .githooks/pre-push 2>/dev/null || true
	@echo "git hooks installed. Bypass with: git commit --no-verify"

#@ Backend — Run & Build
.PHONY: run build seed license-key

run: ## Start the API with migrations on boot
	go run ./cmd/api

build: ## Compile API, migrate, and seed binaries into ./bin
	mkdir -p $(BIN)
	go build -trimpath -o $(BIN)/api ./cmd/api
	go build -trimpath -o $(BIN)/migrate ./cmd/migrate
	go build -trimpath -o $(BIN)/seed ./cmd/seed

seed: ## Load the demo store, users, and terminals (no transactions)
	go run ./cmd/seed

license-key: ## Print a fresh Ed25519 signing key for LICENSE_SIGNING_KEY
	go run ./cmd/licensekey

#@ Database & Codegen
.PHONY: migrate-up migrate-down migrate-status generate verify-sqlc

migrate-up: ## Apply embedded migrations
	go run ./cmd/migrate -action up

migrate-down: ## Roll back one migration
	go run ./cmd/migrate -action down

migrate-status: ## Print the current schema version
	go run ./cmd/migrate -action version

generate: ## Regenerate sqlc code from db/queries + db/migrations
	@test -x "$(SQLC)" || { echo "sqlc not found at $(SQLC); install with: make tools"; exit 1; }
	$(SQLC) generate
	@echo "dbgen regenerated. sqlc output is committed by design (DoD §14.12)."

verify-sqlc: ## Fail if the committed sqlc output is stale
	@$(SQLC) generate && git diff --quiet -- internal/adapter/postgres/dbgen \
		&& echo "sqlc output is up to date" \
		|| { echo "sqlc output is STALE: run 'make generate' and commit"; exit 1; }

#@ Testing & Quality
.PHONY: test test-integration test-all cover lint fmt tidy verify check-test-db

test: ## Run unit tests only (no database needed)
	go test $(GO_PKGS) -short

check-test-db:
	@if [ -n "$(TEST_DATABASE_URL)" ]; then \
		db_name=$$(printf '%s' "$(TEST_DATABASE_URL)" | sed -E 's/\?.*$$//; s#.*/##'); \
		case "$$db_name" in \
			*test*|*TEST*) \
				echo "Using TEST_DATABASE_URL database: $$db_name" ;; \
			*) \
				if [ "$(ALLOW_NON_TEST_DB)" != "1" ]; then \
					echo "ERROR: TEST_DATABASE_URL targets '$$db_name', which does not look like a test database."; \
					echo "Set ALLOW_NON_TEST_DB=1 to override if you are sure."; \
					exit 1; \
				fi; \
				echo "WARNING: ALLOW_NON_TEST_DB=1 set; running against database '$$db_name'" ;; \
		esac; \
	fi

test-integration: check-test-db ## Run repository and HTTP tests against Postgres (testcontainers)
	go test $(GO_PKGS) -tags=integration -count=1 -timeout=20m

test-all: test test-integration ## Run unit and integration tests

cover: check-test-db ## Combined coverage summary (unit + integration, generated code excluded)
	go test $(GO_PKGS) -tags=integration -count=1 -timeout=20m \
		-coverpkg=./internal/... -coverprofile=coverage.out
	@awk 'NR==1 || $$0 !~ /\/dbgen\//' coverage.out > coverage.real.out
	@go tool cover -func=coverage.real.out | tail -1

lint: ## Run go vet and golangci-lint (fails if linter is missing)
	go vet $(GO_PKGS)
	@if [ -z "$(GOLANGCI_LINT)" ]; then \
		echo "golangci-lint is not installed; CI pins $(GOLANGCI_LINT_VERSION)."; \
		echo "install it with: make tools"; \
		exit 1; \
	fi
	$(GOLANGCI_LINT) run $(GO_PKGS)

fmt: ## Format all Go packages with gofmt
	gofmt -w cmd internal db

tidy: ## Prune go.mod and go.sum
	go mod tidy

verify: verify-sqlc lint test-all ## Run all backend CI checks in order (verify-sqlc, lint, test-all)

#@ Web Frontend
.PHONY: web-install web-dev web-mock web-check web-build

web-install: ## Install web frontend dependencies via Vite+ (vp)
	cd web && $(VP) install

web-dev: ## Start Tunaique web dev server (proxies /api to localhost:8080)
	cd web && $(VP) dev

web-mock: ## Start Tunaique web dev server in mock mode (no Go/Postgres needed)
	cd web && VITE_USE_MOCK=true $(VP) dev

web-check: ## Run Vite+ lint/format check, Vue TypeScript check, and unit tests
	cd web && $(VP) check && $(VP) run type-check && $(VP) test --run

web-build: ## Build Tunaique web for production (SSG prerendered)
	cd web && $(VP) run build

#@ Docker & Cleanup
.PHONY: docker-up docker-down clean help

docker-up: ## Start postgres + api via docker compose
	docker compose up --build -d

docker-down: ## Stop the docker compose stack
	docker compose down

clean: ## Remove build output and coverage artifacts
	rm -rf $(BIN) coverage.out coverage.real.out

help: ## List the available targets
	@awk 'BEGIN {FS = ":.*## "} \
		/^#@ / {printf "\n\033[1m%s\033[0m\n", substr($$0, 4)} \
		/^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' \
		$(firstword $(MAKEFILE_LIST))
