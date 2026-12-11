#!/bin/sh
set -eu

# Playwright runs this from the repository root and owns the API process.
# Avoid reading personal mema.yaml when running reproducible tests.
export MEMA_CONFIG_FILE=mema.example.yaml
export ADDR=127.0.0.1:18080

if [ -z "${DATABASE_URL:-}" ]; then
    export DB_HOST=127.0.0.1 DB_PORT="${POSTGRES_PORT:-15432}"
    export DB_NAME=media_manager DB_USER=media_manager DB_PASSWORD=media_manager DB_SSLMODE=disable
    export POSTGRES_PORT="$DB_PORT"
    printf 'Waiting for Compose PostgreSQL on localhost:%s\n' "$DB_PORT" >&2
    if ! docker compose up -d --wait --wait-timeout 60 postgres; then
        printf 'PostgreSQL did not become ready. Check Docker and the database port.\n' >&2
        docker compose ps --all postgres >&2 || true
        docker compose logs --no-color --tail=80 postgres >&2 || true
        exit 1
    fi
else
    printf 'Using the supplied DATABASE_URL; the API will verify database connectivity on startup.\n' >&2
fi

printf 'Starting the API; waiting for http://127.0.0.1:18080/api/health (HTTP 200).\n' >&2
exec make dev-api
