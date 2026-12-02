#!/bin/sh
# This script owns only its fresh Compose project and dedicated attendance_test database.
set -eu
cd "$(dirname "$0")/.."
project="attendance-test-$$"
export POSTGRES_DB=attendance_test
export POSTGRES_PORT=0
export POSTGRES_USER=attendance
export POSTGRES_PASSWORD=attendance_local_only
cleanup() {
    docker compose -f compose.yaml -p "$project" down --volumes --remove-orphans >/dev/null
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
docker compose -f compose.yaml -p "$project" up -d --wait --wait-timeout 60 postgres
docker compose -f compose.yaml -p "$project" run --rm flyway migrate
docker compose -f compose.yaml -p "$project" run --rm flyway validate
binding=$(docker compose -f compose.yaml -p "$project" port postgres 5432)
port=${binding##*:}
# Development secrets are intentionally not inherited: this project uses local fixture credentials.
export TEST_DATABASE_URL="postgres://attendance:attendance_local_only@127.0.0.1:${port}/attendance_test?sslmode=disable"
go test -tags=integration ./internal/postgres -count=1 -timeout=60s
