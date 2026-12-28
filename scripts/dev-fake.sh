#!/usr/bin/env bash
# Runs the whole app with a stand-in for Google, Facebook and Telegram: no real keys, apps/backend/.env is not read.
# App: http://localhost:5173, emails: http://localhost:8025
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -s "${NVM_DIR:-$HOME/.nvm}/nvm.sh" ]; then
  . "${NVM_DIR:-$HOME/.nvm}/nvm.sh"
  nvm use >/dev/null
fi

docker compose -f docker/docker-compose.yml up -d --wait

set -a
. apps/backend/.env.example
CODE_HMAC_KEY="$(openssl rand -base64 32)"
GOOGLE_CLIENT_ID=fake-google GOOGLE_CLIENT_SECRET=fake
FACEBOOK_APP_ID=fake-facebook FACEBOOK_APP_SECRET=fake
GOOGLE_ISSUER_URL=http://localhost:9090/google
FACEBOOK_DIALOG_URL=http://localhost:9090/facebook/dialog/oauth
FACEBOOK_GRAPH_URL=http://localhost:9090/facebook
TELEGRAM_CLIENT_ID=fake-telegram TELEGRAM_CLIENT_SECRET=fake
TELEGRAM_ISSUER_URL=http://localhost:9090/telegram
set +a

mkdir -p apps/backend/bin
(cd apps/backend && go build -o bin/ ./cmd/... && ./bin/migrate)

trap 'kill 0' EXIT
apps/backend/bin/fakeoauth &
apps/backend/bin/api &
pnpm -F @authbridge/frontend dev
