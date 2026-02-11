# Changelog

All notable changes to this project will be documented in this file.

The format is based on Keep a Changelog and this project follows Semantic Versioning (pre-1.0 phase).

## [Unreleased]

### Planned
- Baseline persistence with local SQLite store
- Warm-up policy (3-7 days) before full CRITICAL routing
- Alert routing policy (INFO report / WARN dashboard / CRITICAL push)

## [0.1.0-alpha] - 2026-02-11

### Added
- Initial PostgreSQL read-only agent structure (`cmd`, `internal/*`)
- JSON snapshot output with schema `v2`
- Rule engine with severity levels: `INFO`, `WARN`, `CRITICAL`
- Optional `pg_stat_statements` collection with graceful fallback notes
- Additional anomaly signals:
  - connection usage vs `max_connections`
  - idle in transaction count
  - sustained active/total ratio
  - top query mean-time spike against baseline
- Docker-based full-load test harness (`test/docker-compose.loadtest.yml`, `scripts/loadtest.sh`)
- Integration tests with Docker (`go test -tags=integration`)
- GitHub Actions CI workflow for unit/build/integration
- Runbook documentation (`docs/RUNBOOK.md`)

### Changed
- Strengthened config validation for positive durations:
  - `interval`
  - `long_running_threshold`
  - `database.query_timeout`
- Improved PostgreSQL connection DSN handling for special-character credentials
- Preserved collector notes during rule evaluation to avoid note loss
