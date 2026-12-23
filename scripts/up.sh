#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ ! -e .env ]; then
  umask 077
  sed -e "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$(openssl rand -hex 24)/" \
      -e "s/^REDIS_PASSWORD=.*/REDIS_PASSWORD=$(openssl rand -hex 24)/" .env.example > .env
fi
if [ "${1:-}" = "--dev" ]; then
  exec docker compose -f compose.yaml -f compose.dev.yaml up -d --wait db cache
fi
exec docker compose up -d --build --wait
