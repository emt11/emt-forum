#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
case "${1:-}" in
  ""|--dev|--init) ;;
  *) echo 'Usage: ./scripts/up.sh [--dev|--init]' >&2; exit 2 ;;
esac
if [ ! -e .env ]; then
  umask 077
  pg_password="$(openssl rand -hex 24)"
  redis_password="$(openssl rand -hex 24)"
  sed -e "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$pg_password/" \
      -e "s/^REDIS_PASSWORD=.*/REDIS_PASSWORD=$redis_password/" .env.example > .env
fi
if [ "${1:-}" = "--init" ]; then
  echo 'Configuration is ready in .env'
  exit 0
fi
if [ "${1:-}" = "--dev" ]; then
  exec docker compose -f compose.yaml -f compose.dev.yaml up -d --wait db cache
fi
# Build before Compose compares image ids with any already-running services.
docker compose build
exec docker compose up -d --no-build --wait
