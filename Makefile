# senjapos backend, Go + PostgreSQL. See PRD-BACKEND.md for the contract.

SHELL := /bin/bash
BIN := $(CURDIR)/bin
SQLC ?= $(shell command -v sqlc 2>/dev/null || echo $(HOME)/go/bin/sqlc)
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null)
VP ?= $(shell command -v vp 2>/dev/null || (test -x "$(HOME)/.vite-plus/bin/vp" && echo "$(HOME)/.vite-plus/bin/vp") || echo "./node_modules/.bin/vp")
# Pinned developer tool versions (single source of truth for `make tools`, `make lint`,
# and `.githooks/pre-commit`). Keep GOLANGCI_LINT_VERSION on v2.x for Go 1.27 + v2 schema,
# and bump SQLC_VERSION deliberately together with regenerated dbgen.
GOLANGCI_LINT_VERSION ?= v2.14.0
SQLC_VERSION ?= v1.31.1

# Precedence: shell export > .env > the ?= defaults below. README documents both
# `cp .env.example .env` and `export POSTGRES_USER=...`, so neither may be ignored.
# The snapshot is the catch: `-include` turns .env into *makefile* assignments, which
# outrank the environment, so a shell value has to be read before the include and put
# back after it. Only the keys defaulted below can be shadowed this way.
SHELL_POSTGRES_USER := $(POSTGRES_USER)
SHELL_POSTGRES_PASSWORD := $(POSTGRES_PASSWORD)
SHELL_POSTGRES_DB := $(POSTGRES_DB)
SHELL_JWT_SECRET := $(JWT_SECRET)

# The binary reads os.Environ() and nothing else, no dotenv loader exists, so this
# include is the only thing that makes .env mean anything. The leading `-` keeps a
# fresh clone with no .env working, and the bare `export` forwards every key to the
# child process, so editing PORT or CORS_ALLOWED_ORIGINS in .env works too.
-include .env
export

POSTGRES_USER ?= pos
POSTGRES_PASSWORD ?= pos
POSTGRES_DB ?= senjapos
JWT_SECRET ?= dev-only-secret-change-me-please-32-chars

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

.DEFAULT_GOAL := help

## help: list the available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

## setup: one-time setup for Go backend and web frontend (deps, tools, hooks, .env)
setup: tools hooks web-install
	@if [ ! -f .env ] && [ -f .env.example ]; then \
		cp .env.example .env; \
		echo "created .env from .env.example"; \
	fi
	go mod download
	@echo "setup complete. Next: 'make run' (API) and 'make web-dev' (web)."

## generate: regenerate sqlc code from db/queries + db/migrations
generate:
	@test -x "$(SQLC)" || { echo "sqlc not found at $(SQLC); install: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest"; exit 1; }
	$(SQLC) generate
	@echo "dbgen regenerated. sqlc output is committed by design (DoD §14.12)."

## verify-sqlc: fail if the committed sqlc output is stale
verify-sqlc:
	@$(SQLC) generate && git diff --quiet -- internal/adapter/postgres/dbgen \
		&& echo "sqlc output is up to date" \
		|| { echo "sqlc output is STALE: run 'make generate' and commit"; exit 1; }

## migrate-up: apply embedded migrations
migrate-up:
	go run ./cmd/migrate -action up

## migrate-down: roll back one migration
migrate-down:
	go run ./cmd/migrate -action down

## migrate-status: print the current schema version
migrate-status:
	go run ./cmd/migrate -action version

## run: start the API with migrations on boot
run:
	go run ./cmd/api

## seed: load the demo store, users and terminals (no transactions)
seed:
	go run ./cmd/seed

## build: compile every binary into ./bin
build:
	mkdir -p $(BIN)
	go build -trimpath -o $(BIN)/api ./cmd/api
	go build -trimpath -o $(BIN)/migrate ./cmd/migrate
	go build -trimpath -o $(BIN)/seed ./cmd/seed

## test: unit tests only (no database needed)
test:
	go test ./cmd/... ./internal/... ./db/... -short

## check-test-db: refuse to run destructive integration tests against a non-test DB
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

## test-integration: repository and HTTP tests against a real Postgres (testcontainers)
test-integration: check-test-db
	go test ./cmd/... ./internal/... ./db/... -tags=integration -count=1 -timeout=20m

## test-all: unit plus integration
test-all: test test-integration

## cover: combined coverage summary (unit + integration, generated code excluded)
## Needs TEST_DATABASE_URL, or Docker for testcontainers; see make test-integration.
cover: check-test-db
	go test ./cmd/... ./internal/... ./db/... -tags=integration -count=1 -timeout=20m \
		-coverpkg=./internal/... -coverprofile=coverage.out
	@# sqlc output is not ours to cover, and it drags the number down by ~1.3 points.
	@awk 'NR==1 || $$0 !~ /\/dbgen\//' coverage.out > coverage.real.out
	@go tool cover -func=coverage.real.out | tail -1

## lint: go vet plus golangci-lint (fails if the linter is missing; `make tools` installs it)
lint:
	go vet ./cmd/... ./internal/... ./db/...
	@if [ -z "$(GOLANGCI_LINT)" ]; then \
		echo "golangci-lint is not installed; CI pins $(GOLANGCI_LINT_VERSION)."; \
		echo "install it with: make tools"; \
		exit 1; \
	fi
	$(GOLANGCI_LINT) run ./cmd/... ./internal/... ./db/...

## tools: install the pinned developer tools (golangci-lint, sqlc)
tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	@echo "golangci-lint $(GOLANGCI_LINT_VERSION) and sqlc $(SQLC_VERSION) installed to $$(go env GOPATH)/bin"

## verify: everything CI runs, in the order it runs it
verify: verify-sqlc lint test-all

## hooks: install the pre-commit gate (run once after cloning)
hooks:
	@git config core.hooksPath .githooks
	@chmod +x .githooks/pre-commit 2>/dev/null || true
	@echo "pre-commit gate installed. Bypass with: git commit --no-verify"

## fmt: gofmt every package
fmt:
	gofmt -w cmd internal db

## tidy: prune go.mod
tidy:
	go mod tidy

## license-key: print a fresh Ed25519 signing key for LICENSE_SIGNING_KEY
##   The private half goes in the server env, the public half in the app. Losing the
##   private half means every terminal can no longer verify a claim.
license-key:
	go run ./cmd/licensekey

## docker-up: start postgres + api
docker-up:
	docker compose up --build -d

## docker-down: stop the stack
docker-down:
	docker compose down

## web-install: install web frontend dependencies via Vite+ (vp)
web-install:
	cd web && $(VP) install

## web-dev: start Tunaique web dev server (proxies /api to localhost:8080)
web-dev:
	cd web && $(VP) dev

## web-mock: start Tunaique web dev server in mock mode (no Go/Postgres needed)
web-mock:
	cd web && VITE_USE_MOCK=true $(VP) dev

## web-check: run Vite+ lint/format check, Vue TypeScript check, and unit tests
web-check:
	cd web && $(VP) check && $(VP) run type-check && $(VP) test --run

## web-build: build Tunaique web for production (SSG prerendered)
web-build:
	cd web && $(VP) run build

## clean: remove build output
clean:
	rm -rf $(BIN) coverage.out

.PHONY: help setup generate verify verify-sqlc migrate-up migrate-down migrate-status run seed build \
        test test-integration test-all cover lint tools fmt hooks tidy docker-up docker-down clean \
        license-key web-install web-dev web-mock web-check web-build