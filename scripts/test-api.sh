#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ -f .env ]; then
 set -a
 . ./.env
 set +a
 export EMT_TEST_DATABASE_URL="postgres://emt:$POSTGRES_PASSWORD@127.0.0.1:55437/emt?sslmode=disable"
 export REDIS_ADDR=127.0.0.1:56379
fi
cd backend
exec go test -count=1 -tags=nomsgpack ./... "$@"
