#!/usr/bin/env bash
# The whole app for the end-to-end tests, on its own ports and its own empty database, with a stand-in
# for Google, Facebook and Telegram. apps/backend/.env is not read. Playwright starts and stops it.
set -euo pipefail
cd "$(dirname "$0")/../../.."

DATABASE=authbridge_e2e
FRONTEND_PORT=5273
API_PORT=18080
OAUTH_PORT=19090

docker compose -f docker/docker-compose.yml up -d --wait
docker compose -f docker/docker-compose.yml exec -T postgres psql -q -U authbridge -d authbridge \
  -c "DROP DATABASE IF EXISTS $DATABASE WITH (FORCE)" -c "CREATE DATABASE $DATABASE"

set -a
. apps/backend/.env.example
HTTP_ADDR=:$API_PORT
PUBLIC_URL=http://localhost:$FRONTEND_PORT
DATABASE_URL="postgres://authbridge:authbridge@localhost:5434/$DATABASE?sslmode=disable"
CODE_HMAC_KEY="$(openssl rand -base64 32)"
GOOGLE_CLIENT_ID=fake-google GOOGLE_CLIENT_SECRET=fake
FACEBOOK_APP_ID=fake-facebook FACEBOOK_APP_SECRET=fake
GOOGLE_ISSUER_URL=http://localhost:$OAUTH_PORT/google
FACEBOOK_DIALOG_URL=http://localhost:$OAUTH_PORT/facebook/dialog/oauth
FACEBOOK_GRAPH_URL=http://localhost:$OAUTH_PORT/facebook
TELEGRAM_CLIENT_ID=fake-telegram TELEGRAM_CLIENT_SECRET=fake
TELEGRAM_ISSUER_URL=http://localhost:$OAUTH_PORT/telegram
# Every test has its own X-Forwarded-For, otherwise all of them would share one limit.
TRUST_PROXY=true
set +a

# Not apps/backend/bin: a copy started with scripts/dev-fake.sh runs from there.
BINARIES="$(mktemp -d)"
trap 'rm -rf "$BINARIES"; kill 0' EXIT
(cd apps/backend && go build -o "$BINARIES/" ./cmd/... && "$BINARIES/migrate")

"$BINARIES/fakeoauth" -port "$OAUTH_PORT" &
"$BINARIES/api" &
cd apps/frontend
node_modules/.bin/vite --config e2e/vite.config.ts --port "$FRONTEND_PORT"
