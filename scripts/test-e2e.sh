#!/bin/sh
# Always create a disposable, loopback-only stack with its own DB and media volumes.
set -eu
cd "$(dirname "$0")/.."
export POSTGRES_PASSWORD="$(openssl rand -hex 24)" REDIS_PASSWORD="$(openssl rand -hex 24)"
export HTTP_PORT=0 HTTPS_PORT=0 BIND_ADDR=127.0.0.1 SITE_ADDRESS=:80 COOKIE_SECURE=false SEED_DEMO=true
export S3_ENDPOINT='' S3_BUCKET='' S3_ACCESS_KEY='' S3_SECRET_KEY=''
project="emt-e2e-$(openssl rand -hex 6)"
work="$(mktemp -d)"
extra=""
if [ "${1:-}" = "--s3" ]; then
  shift
  extra="scripts/compose.test-s3.yaml"
  export S3_ENDPOINT=storage:9000 S3_BUCKET=emt-tests S3_SECURE=false
  export S3_ACCESS_KEY="$(openssl rand -hex 10)" S3_SECRET_KEY="$(openssl rand -hex 24)"
fi
stack() {
  docker compose --env-file /dev/null -p "$project" -f compose.yaml ${extra:+-f "$extra"} "$@"
}
finish() {
  stack down --volumes --remove-orphans --rmi local
  if [ -e "$work/sky.mp4" ]; then unlink "$work/sky.mp4"; fi
  rmdir "$work"
}
trap finish EXIT
if [ -n "$extra" ]; then
  stack up -d --wait storage
  stack exec -T storage sh -ec '
    mc alias set qa http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null
    mc mb qa/emt-tests
  '
fi
stack up -d --build --wait
export EMT_E2E_BASE_URL="http://$(stack port gateway 80)"
export EMT_E2E_VIDEO="$work/sky.mp4"
stack exec -T worker ffmpeg -nostdin -v error -f lavfi -i "testsrc2=size=320x180:rate=12" -t 1 \
  -c:v libx264 -threads 2 -pix_fmt yuv420p -movflags frag_keyframe+empty_moov -f mp4 pipe:1 > "$EMT_E2E_VIDEO"
npm --prefix frontend run test:e2e -- "$@"
