# Local development shortcuts.

.PHONY: setup infra generate generate-api generate-db migrate dev backend frontend fake-oauth test test-int test-e2e down

# The Go programs read only the environment; .env is loaded here.
BACKEND := cd apps/backend && set -a && . ./$$(test -f .env && echo .env || echo .env.example) && set +a &&
# The Node version from .nvmrc, whatever the terminal has; without nvm the installed one is used.
NODE := if [ -s "$${NVM_DIR:-$$HOME/.nvm}/nvm.sh" ]; then . "$${NVM_DIR:-$$HOME/.nvm}/nvm.sh" && nvm use >/dev/null; fi &&
SQLC := docker run --rm -v "$(CURDIR)/apps/backend:/src" -w /src sqlc/sqlc:1.32.0

# One-time setup: dependencies, .env, containers, generated code, database schema.
setup:
	$(NODE) pnpm install
	cp -n apps/backend/.env.example apps/backend/.env || true
	$(MAKE) infra generate migrate

infra:
	docker compose -f docker/docker-compose.yml up -d --wait

generate: generate-api generate-db

# Go and TypeScript types from packages/api-contract/openapi.yaml.
generate-api:
	$(NODE) pnpm -F @authbridge/api-contract generate
	$(BACKEND) go tool oapi-codegen -config oapi-codegen.yaml ../../packages/api-contract/openapi.yaml

# Go code from queries/*.sql.
generate-db:
	$(SQLC) generate

migrate: infra
	$(BACKEND) go run ./cmd/migrate

# Backend and frontend together: at http://localhost:5173, or at the https PUBLIC_URL from .env through ngrok.
dev: migrate
	@$(BACKEND) cd "$(CURDIR)" && case "$$PUBLIC_URL" in \
	  https://*) ./scripts/dev-public.sh ;; \
	  *) $(MAKE) -j2 backend frontend ;; \
	esac

backend:
	$(BACKEND) go run ./cmd/api

frontend:
	$(NODE) pnpm -F @authbridge/frontend dev

# Stand-in for Google, Facebook and Telegram, for work without real keys.
fake-oauth:
	$(BACKEND) go run ./cmd/fakeoauth

test:
	$(BACKEND) go test ./...
	$(NODE) pnpm test

test-int: infra
	$(BACKEND) go test -count=1 -tags integration ./...

# Whole flows in the installed Chrome. Starts its own copy of the app.
test-e2e:
	$(NODE) pnpm -F @authbridge/frontend test:e2e

down:
	docker compose -f docker/docker-compose.yml down
