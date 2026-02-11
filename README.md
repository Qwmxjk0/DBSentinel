# DBSentinel
A lightweight, read-only database investigation agent for PostgreSQL. Designed for secure environments, DBSentinel collects operational snapshots, detects anomalies, and helps teams investigate issues without modifying production systems.

## Version Status
- Current status: `v0.1.0-alpha` (pre-release, Draft V1)
- Git tag: not created yet

## Features (Current)
- Read-only PostgreSQL monitoring (`SELECT` only)
- JSON operational snapshot output
- Deterministic rule-based anomaly detection
- Severity model: `INFO`, `WARN`, `CRITICAL`
- Optional top query metrics via `pg_stat_statements` with graceful fallback
- Background loop mode and one-shot mode (`-once`)
- Docker-based load test harness (test-only)
- Integration test (Docker) with pass/fail assertions
- CI workflow for unit/build/integration tests

## Release Notes
- See `CHANGELOG.md` for version history and fixes

## Documentation
- Operations runbook: `docs/RUNBOOK.md`

## Load Test (Docker, test-only)
- Start full-load test target and collect snapshot:
  - `./scripts/loadtest.sh`
- Cleanup test environment:
  - `./scripts/loadtest.sh --cleanup-only`

## Integration Tests
- Local run (Docker required):
  - `DBSENTINEL_INTEGRATION=1 go test -tags=integration -v ./test/integration -timeout 20m`
