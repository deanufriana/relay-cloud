# senjapos backend, Go + PostgreSQL. See PRD-BACKEND.md for the contract.

SHELL := /bin/bash
BIN := $(CURDIR)/bin
SQLC ?= $(shell command -v sqlc 2>/dev/null || echo $(HOME)/go/bin/sqlc)
GOLANGCI_LINT ?= $(shell command -v golangci-lint 2>/dev/null)

# Precedence: shell export > .env > the ?= defaults below. README documents both
# `cp .env.example .env` and `export DATABASE_URL=...`, so neither may be ignored.
# The snapshot is the catch: `-include` turns .env into *makefile* assignments, which
# outrank the environment, so a shell value has to be read before the include and put
# back after it. Only the two keys defaulted below can be shadowed this way.
SHELL_DATABASE_URL := $(DATABASE_URL)
SHELL_JWT_SECRET := $(JWT_SECRET)

# The binary reads os.Environ() and nothing else, no dotenv loader exists, so this
# include is the only thing that makes .env mean anything. The leading `-` keeps a
# fresh clone with no .env working, and the bare `export` forwards every key to the
# child process, so editing PORT or CORS_ALLOWED_ORIGINS in .env works too.
-include .env
export

DATABASE_URL ?= postgres://pos:pos@localhost:5432/senjapos?sslmode=disable
JWT_SECRET ?= dev-only-secret-change-me-please-32-chars

ifneq ($(SHELL_DATABASE_URL),)
override DATABASE_URL := $(SHELL_DATABASE_URL)
endif
ifneq ($(SHELL_JWT_SECRET),)
override JWT_SECRET := $(SHELL_JWT_SECRET)
endif

.DEFAULT_GOAL := help

## help: list the available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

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
	go test ./... -short

## test-integration: repository and HTTP tests against a real Postgres (testcontainers)
test-integration:
	go test ./... -tags=integration -count=1 -timeout=20m

## test-all: unit plus integration
test-all: test test-integration

## cover: unit tests with a coverage summary
cover:
	go test ./... -short -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -1

## lint: golangci-lint plus go vet
lint:
	go vet ./...
	@if [ -n "$(GOLANGCI_LINT)" ]; then \
		$(GOLANGCI_LINT) run ./...; \
	else \
		echo "golangci-lint not installed; skipping (go vet ran)"; \
	fi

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

## clean: remove build output
clean:
	rm -rf $(BIN) coverage.out

.PHONY: help generate verify-sqlc migrate-up migrate-down migrate-status run seed build \
        test test-integration test-all cover lint fmt hooks tidy docker-up docker-down clean \
        license-key