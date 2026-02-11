#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="$ROOT_DIR/test/docker-compose.loadtest.yml"
CFG_FILE="$ROOT_DIR/test/config.loadtest.yaml"
OUT_FILE="$ROOT_DIR/test/output/snapshot-loadtest.json"

cleanup() {
  docker compose -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}

if [[ "${1:-}" == "--cleanup-only" ]]; then
  cleanup
  echo "Cleanup done"
  exit 0
fi

cleanup

echo "[1/5] Starting PostgreSQL test target via Docker..."
docker compose -f "$COMPOSE_FILE" up -d postgres

echo "[2/5] Waiting for PostgreSQL healthcheck..."
for i in {1..60}; do
  if docker compose -f "$COMPOSE_FILE" exec -T postgres pg_isready -U postgres -d postgres >/dev/null 2>&1; then
    break
  fi
  sleep 1
  if [[ "$i" == "60" ]]; then
    echo "PostgreSQL did not become ready in time"
    exit 1
  fi
done

echo "[3/5] Initializing pgbench dataset..."
docker compose -f "$COMPOSE_FILE" exec -T postgres pgbench -i -s 20 -U postgres postgres >/dev/null

echo "[4/5] Running full load and collecting snapshot..."
docker compose -f "$COMPOSE_FILE" exec -T postgres bash -lc "pgbench -c 40 -j 8 -T 30 -U postgres postgres" >/dev/null &
LOAD_PID=$!
sleep 3
(
  cd "$ROOT_DIR"
  go run ./cmd/agent -config "$CFG_FILE" -once
)
wait "$LOAD_PID"

echo "[5/5] Snapshot output"
if [[ -f "$OUT_FILE" ]]; then
  cat "$OUT_FILE"
else
  echo "Snapshot file not found: $OUT_FILE"
  exit 1
fi

echo "Done. Run cleanup with: ./scripts/loadtest.sh --cleanup-only"
