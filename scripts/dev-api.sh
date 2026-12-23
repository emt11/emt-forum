#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
set -a
. ./.env
set +a
export DATABASE_URL="postgres://emt:$POSTGRES_PASSWORD@127.0.0.1:55437/emt?sslmode=disable"
export REDIS_ADDR=127.0.0.1:56379
cd backend
exec go run -tags=nomsgpack ./cmd/server "$@"
