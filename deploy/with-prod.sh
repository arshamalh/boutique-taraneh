#!/usr/bin/env bash
# Runs a command on this machine against production: Garage and the shared
# Postgres through kubectl port-forwards, credentials read from the app's
# Secrets (never printed). Used by `make seed-upload` and `make ig-import-prod`,
# so big uploads and ffmpeg conversions happen here, not on the server.
#   deploy/with-prod.sh go run ./cmd/boutique import-instagram -dir ~/export
set -euo pipefail

APP=boutique-taraneh
S3_PORT=${S3_PORT:-13900}
PG_PORT=${PG_PORT:-15432}

sec() { kubectl -n "$APP" get secret "$1" -o "jsonpath={.data.$2}" | base64 -d; }

kubectl -n "$APP" port-forward svc/garage "$S3_PORT:3900" >/dev/null &
s3=$!
kubectl -n btl-core port-forward svc/postgres "$PG_PORT:5432" >/dev/null &
pg=$!
trap 'kill $s3 $pg 2>/dev/null || true' EXIT

up() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
for _ in $(seq 1 40); do
	up "$S3_PORT" && up "$PG_PORT" && break
	sleep 0.25
done
up "$S3_PORT" && up "$PG_PORT" || { echo "port-forwards didn't come up" >&2; exit 1; }

export S3_ENDPOINT="http://127.0.0.1:$S3_PORT" S3_REGION=garage
S3_BUCKET=$(sec "$APP-s3" S3_BUCKET)
S3_ACCESS_KEY_ID=$(sec "$APP-s3" S3_ACCESS_KEY_ID)
S3_SECRET_ACCESS_KEY=$(sec "$APP-s3" S3_SECRET_ACCESS_KEY)
export S3_BUCKET S3_ACCESS_KEY_ID S3_SECRET_ACCESS_KEY

unset DATABASE_URL
export DB_HOST=127.0.0.1 DB_PORT="$PG_PORT"
DB_NAME=$(sec "$APP-db" DB_NAME)
DB_USER=$(sec "$APP-db" DB_USER)
DB_PASSWORD=$(sec "$APP-db" DB_PASSWORD)
export DB_NAME DB_USER DB_PASSWORD

"$@"
