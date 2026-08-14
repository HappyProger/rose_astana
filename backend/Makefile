.DEFAULT_GOAL := help
SHELL := /bin/sh

# Tool versions are pinned here and in go.mod so a developer's machine and CI
# run byte-identical generators.
SQLC_IMAGE := sqlc/sqlc:1.31.1

# sqlc runs from its official image rather than as a Go tool dependency:
# `go get -tool sqlc` pulls in a ClickHouse parser this project has no use
# for, and that dependency does not resolve reliably. The image needs no Go
# toolchain at all, which also makes it the simpler thing to run in CI.
SQLC := docker run --rm -v "$(CURDIR):/src" -w /src $(SQLC_IMAGE)

# Migrations run through this project's own command rather than the
# golang-migrate CLI: that CLI registers its database drivers behind build
# tags, and installed as a Go tool dependency it builds without any of them and
# fails at runtime with "unknown driver postgres". Build tags cannot be passed
# through `go tool`. Ours also embeds the migration files, so there is no path
# to get wrong on Windows.
MIGRATE := go run ./cmd/migrate

# DATABASE_URL comes from the environment; .env is sourced when present so
# `make migrate-up` works with no extra ceremony.
ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# --- development -------------------------------------------------------------

.PHONY: dev
dev: ## Run the API with live configuration from .env
	go run ./cmd/api

.PHONY: build
build: ## Compile the API and seed binaries into ./bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/seed ./cmd/seed

.PHONY: seed
seed: ## Create the first administrator (set ADMIN_EMAIL and ADMIN_PASSWORD)
	go run ./cmd/seed

.PHONY: seed-demo
seed-demo: ## Seed the administrator plus a demo catalog
	go run ./cmd/seed -demo

# --- quality -----------------------------------------------------------------

.PHONY: fmt
fmt: ## Format all Go source
	go fmt ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run ./...

.PHONY: test
test: ## Run the test suite
	go test -race -count=1 ./...

.PHONY: cover
cover: ## Run tests and report coverage
	go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

.PHONY: tidy
tidy: ## Tidy go.mod and go.sum
	go mod tidy

.PHONY: check
check: fmt vet test ## Format, vet and test — run before pushing

# --- code generation ---------------------------------------------------------

.PHONY: sqlc
sqlc: ## Regenerate typed database code from migrations and queries
	$(SQLC) generate

.PHONY: sqlc-vet
sqlc-vet: ## Check queries without writing generated code
	$(SQLC) vet

.PHONY: docs
docs: ## Generate the OpenAPI spec into ./docs
	go run github.com/swaggo/swag/cmd/swag@latest init \
		--generalInfo cmd/api/main.go \
		--output docs \
		--outputTypes json \
		--parseDependency \
		--parseInternal

# --- migrations --------------------------------------------------------------

.PHONY: migrate-up
migrate-up: ## Apply all pending migrations
	$(MIGRATE) up

.PHONY: migrate-down
migrate-down: ## Roll back the most recent migration
	$(MIGRATE) down 1

.PHONY: migrate-reset
migrate-reset: ## Roll back everything, then re-apply (destroys all data)
	$(MIGRATE) down all
	$(MIGRATE) up

.PHONY: migrate-status
migrate-status: ## Show the current schema version
	$(MIGRATE) version

# A failed migration leaves the schema_migrations row marked dirty and blocks
# every later run until the version is forced back by hand.
.PHONY: migrate-force
migrate-force: ## Clear a dirty migration state: make migrate-force V=3
	$(MIGRATE) force $(V)

.PHONY: migrate-create
migrate-create: ## Create a migration pair: make migrate-create NAME=add_widgets
	@test -n "$(NAME)" || (echo "NAME is required, e.g. make migrate-create NAME=add_widgets"; exit 1)
	$(MIGRATE) create $(NAME)
