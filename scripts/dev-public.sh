#!/usr/bin/env bash
# `make dev` runs this when PUBLIC_URL in apps/backend/.env is the https address ngrok gave us: Google, Facebook
# and Telegram then all work at one address. It opens for anybody who knows it, but only while this runs.
# Only the built site is served there, not the source files.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -s "${NVM_DIR:-$HOME/.nvm}/nvm.sh" ]; then
  . "${NVM_DIR:-$HOME/.nvm}/nvm.sh"
  nvm use >/dev/null
fi

set -a
. apps/backend/.env
PUBLIC_URL="${PUBLIC_URL%/}"
set +a

command -v ngrok >/dev/null || { echo "ngrok is missing: brew install ngrok"; exit 1; }
# lsof also fails when only one of the ports is free, so its output is checked.
if [ -n "$(lsof -tnP -iTCP:5173 -iTCP:8080 -sTCP:LISTEN || true)" ]; then
  echo "Port 5173 or 8080 is busy: another copy of the app is running, stop it first."; exit 1
fi

pnpm -F @authbridge/frontend build
mkdir -p apps/backend/bin
(cd apps/backend && go build -o bin/ ./cmd/api)

trap 'kill 0' EXIT
apps/backend/bin/api &
api=$!
# Without inspection ngrok keeps no copy of the requests: they contain passwords.
ngrok http 5173 --url "$PUBLIC_URL" --inspect=false --log stdout --log-level error &
tunnel=$!
sleep 4
kill -0 "$api" 2>/dev/null || { echo "The API did not start, see the error above."; exit 1; }
kill -0 "$tunnel" 2>/dev/null || { echo "ngrok did not start, see the error above."; exit 1; }

printf '\n  Open only this address, not localhost: %s\n\n' "$PUBLIC_URL"
__VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS="${PUBLIC_URL#https://}" \
  pnpm -F @authbridge/frontend exec vite preview --port 5173 --strictPort
