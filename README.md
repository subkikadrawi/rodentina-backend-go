# Rodentina Backend (Go)

Quick start guide to run and develop the project locally.

## Overview

This repository is a Go backend with multiple DB connections (core, reporting), SQL migrations, and sqlc code generation.

## Prerequisites

- Go 1.20+ (or project go version in `go.mod`)
- Git
- Docker (optional, for local DB)
- sqlc (used for generating DB code)
- migrate (golang-migrate CLI) for DB migrations

Install common tools (Homebrew/Mac example):

````bash
brew update
brew install sqlc
# install migrate (recommended via go install or brew if available)
# go install -v github.com/golang-migrate/migrate/v4/cmd/migrate@latest
````

## Configuration

This project supports config from `configs/app.yaml` and environment variables. Environment variables take precedence over YAML.

Recommended: create a local `.env` file or set env vars in your shell.

Example `.env` (place in repo root):

````bash
# Core DB (Postgres)
DB_CORE_DSN=postgres://subki@100.102.57.38:5532/bimble_db?sslmode=disable
# Reporting DB (optional)
DB_REPORTING_DSN=postgres://report_user:password@127.0.0.1:5432/reporting_db?sslmode=disable
````

You can also put DSNs in `configs/app.yaml` under `databases:`; env vars will override.

## Generate SQL and Build

1. Generate DB code with `sqlc` (reads `configs/sqlc.yaml`):

````bash
sqlc generate
````

2. Run migrations (example for core):

````bash
migrate -path db/migration/core -database "$DB_CORE_DSN" up
````

If your `migrate` binary is installed to your Go bin (e.g. `$(go env GOPATH)/bin`), ensure that path is in `PATH`.

## Run the API

Format and build then run:

````bash
gofmt -w .
go build ./...
go run ./cmd/api
````

Or run directly for development:

````bash
go run ./cmd/api
````

The app loads `configs/app.yaml` and then overrides with environment variables. It also loads a local `.env` if present.

## Development notes

- Multiple DB connections: use the registry in `internal/platform/database/registry.go` to get pools by name (e.g., `core`, `reporting`).
- Config priority: env vars > `configs/app.yaml`.
- Graceful shutdown should call `dbRegistry.CloseAll()` (already wired in bootstrap if enabled).

### Formatting & Build Check

Before committing or pushing, run:

````bash
gofmt -w . && go build ./...
````

This formats files and verifies the project builds.

## Tests

Tests live in `tests/`. Run them with:

````bash
go test ./...
````

## Useful commands summary

````bash
# Generate db code
sqlc generate

# Run migrations (core)
migrate -path db/migration/core -database "$DB_CORE_DSN" up

# Format, build, run
gofmt -w . && go build ./... && go run ./cmd/api

# Run all tests
go test ./...
````

## Troubleshooting

- If `migrate` not found, add your Go bin to PATH:

````bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
````

- If `sqlc` reports YAML errors, ensure `configs/sqlc.yaml` uses `sql:` as an array (see example in repository).

## Contributing

Open a PR, follow standard Go formatting and run `gofmt` and `go test` before submitting.

---

Generated on 2026-06-06.
