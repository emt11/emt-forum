#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p backend/data
exec docker compose -f compose.yaml -f compose.dev.yaml run --build --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$PWD/backend/data:/data" worker
