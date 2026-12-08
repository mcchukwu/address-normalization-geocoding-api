# make help      list every target
# make demo      run the API with fixture data: no database, no downloads
# make check     fast local gate: formatting, vet and race tests
# make verify-all  full gate in Docker: migrations, schema checks and end to end
# make dev       database + migrations + API in Docker, ready to call

export GOFLAGS ?=

.ONESHELL:
SHELL := /bin/bash
.DEFAULT_GOAL := help

# Load .env when present (CI and fresh clones have none)
-include .env
export

DEMO_KEY := devkey
DEMO_TENANT := 11111111-1111-4111-8111-111111111111
DEMO_SCOPES := geocode,normalize,corrections:write

.PHONY: help setup doctor dev up migrate verify down-all psql run demo demo-smoke \
        test test-db check contract docs docs-check lint verify-all \
        prod-demo prod-down backup drill-restore loadtest

help: ## List every target
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

setup: ## Copy .env.example to .env when it is missing
	@if [ -f .env ]; then echo ".env already exists"; else cp .env.example .env; echo "created .env from .env.example"; fi

doctor: ## Check the tools and ports needed to run the project
	@scripts/doctor.sh

dev: up migrate ## Database + migrations + API in Docker
	docker compose exec -T db psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)" -q -v ON_ERROR_STOP=1 -f - < scripts/dev-roles.sql
	docker compose up -d --build api
	@echo "API on http://localhost:8080  (auth: $(AUTH_MODE))   metrics on http://localhost:9090/metrics"

up:
	docker compose up -d --wait db

migrate:
	@scripts/migrate.sh

verify:
	docker compose exec -T db psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)" -q -v ON_ERROR_STOP=1 -f - < tests/verify.sql

down-all:
	@for f in $$(ls migrations/*.down.sql | sort -r); do \
	  echo "reverting $$f"; docker compose exec -T db psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)" -q -v ON_ERROR_STOP=1 -f - < $$f || exit 1; \
	done

psql:
	docker compose exec -T db psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)"

run: ## Run locally against the dev database, with the fixture source
	GEOCODE_ENV=dev AUTH_MODE=static SOURCES=fixture \
	AUTH_STATIC_KEYS="$$AUTH_STATIC_KEYS" \
	DATABASE_URL="$$DATABASE_URL" \
	go run ./cmd/geocoded

demo: ## Run the API with fixture data: no database, no downloads
	@printf '\n  API   http://localhost:8080\n  key   %s\n  try   API_KEY=%s scripts/try.sh "opp. first bank, allen avenue, ikeja"\n\n' "$(DEMO_KEY)" "$(DEMO_KEY)"
	GEOCODE_ENV=dev AUTH_MODE=static SOURCES=fixture DATABASE_URL= \
	ADDR=:8080 ADMIN_ADDR=127.0.0.1:9090 \
	AUTH_STATIC_KEYS='$(DEMO_KEY)|$(DEMO_TENANT)|Demo Tenant|$(DEMO_SCOPES)' \
	go run ./cmd/geocoded

demo-smoke: ## Start the demo, call it once and stop it
	@scripts/demo-smoke.sh

test:
	go vet ./... && go test -race -count=1 ./...

test-db: ## Include the Postgres integration tests (connects as a superuser, then SET ROLE geocode_api)
	TEST_DATABASE_URL="$$DATABASE_URL" go test -count=1 ./internal/store

check: ## Fast local gate: formatting, vet and race tests
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt found the files above"; exit 1; }
	go vet ./...
	go test -race -count=1 ./...

contract: ## Run the OpenAPI contract tests against a running server
	./scripts/contract.sh

docs: ## Build the static HTML reference from the contract
	npx -y @redocly/cli@2.87.0 build-docs openapi/openapi.yaml -o docs/index.html

docs-check: ## Check the contract, then the generated docs and examples
	@scripts/docs-check.sh

lint:
	npx -y @redocly/cli@2.87.0 lint openapi/openapi.yaml

verify-all: ## Full gate in Docker: migrations, schema checks and end to end
	@docker compose -f compose.e2e.yaml run --rm e2e; status=$$?; \
	docker compose -f compose.e2e.yaml down -v >/dev/null 2>&1; exit $$status

prod-demo: ## Start the local production stack on localhost
	@scripts/prod-demo.sh

prod-down: ## Stop the local production stack (keeps its data)
	@docker compose -f deploy/compose.prod.yaml -f deploy/compose.prod.local.yaml --env-file deploy/.env.prod down

backup: ## Dump the local production database
	@scripts/backup.sh

drill-restore: ## Prove a backup restores into a scratch database
	@scripts/drill-restore.sh

loadtest: ## Run the load generator against a running API (LOAD_KEY required)
	@test -n "$$LOAD_KEY" || { echo "set LOAD_KEY to an API key"; exit 2; }
	go run ./cmd/loadtest -url "$${LOAD_URL:-http://127.0.0.1:8080}" -key "$$LOAD_KEY" \
	  -rps "$${LOAD_RPS:-20}" -duration "$${LOAD_DURATION:-30s}" -workers "$${LOAD_WORKERS:-16}"
