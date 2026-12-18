#!/bin/sh
set -e

DB_NAME="$(basename "$PWD")-db"

just dev-db &
DB_PID=$!
just dev-blob &
BLOB_PID=$!

WEB_PID=""
SERVER_PID=""

cleanup() {
    if [ -n "$SERVER_PID" ]; then
        kill "$SERVER_PID" 2>/dev/null || true
    fi
    if [ -n "$WEB_PID" ]; then
        kill "$WEB_PID" 2>/dev/null || true
    fi
    if [ -n "$BLOB_PID" ]; then
        kill "$BLOB_PID" 2>/dev/null || true
    fi
    if [ -n "$DB_PID" ]; then
        kill "$DB_PID" 2>/dev/null || true
    fi
}
trap cleanup EXIT

echo "Waiting for database to be ready..."
until docker logs "$DB_NAME" 2>&1 | grep -qE "ready for start up|Skipping initialization"; do
    sleep 1
done
until docker logs "$DB_NAME" 2>&1 | tail -5 | grep -q "database system is ready to accept connections"; do
    sleep 1
done
echo "Database ready."

KEPT=""
if docker logs "$DB_NAME" 2>&1 | grep -q "Skipping initialization"; then
    KEPT=1
    echo "Kept table: migrating it with the image's database/..."
    docker exec "$DB_NAME" sh -c 'export PGHOST=/var/run/postgresql && smig upgrade --yes --schema="$MIGRATE_SCHEMA" --db-dir="$DB_DIR" && smig up --yes --schema="$MIGRATE_SCHEMA" --db-dir="$DB_DIR"'
fi

just dev-web &
WEB_PID=$!

just dev-server &
SERVER_PID=$!

echo "Waiting for the service on $SERVER_PORT..."
until curl -sf "http://localhost:$SERVER_PORT/status/health" > /dev/null 2>&1; do
    sleep 1
done

VITE_PORT=$((5173 + SERVER_PORT - 4290))
curl -sf --retry 60 --retry-connrefused --retry-delay 1 -o /dev/null "http://localhost:$VITE_PORT/"
open "http://localhost:$VITE_PORT" || echo "open: exited $?, the stack stays up"
echo "Service ready."

if [ -n "$KEPT" ]; then
    echo "seed: skipped, the kept table is not seeded; just seed applies local.ndjson to it"
else
    just seed || echo "seed: exited $?, the records it names above are not in the table; the stack stays up"
fi

wait $SERVER_PID
