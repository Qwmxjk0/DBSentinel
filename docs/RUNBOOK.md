# DBSentinel Runbook (Draft V1)

## 1) Scope
- This runbook covers PostgreSQL read-only monitoring flow in this repository.
- Agent behavior is observe-and-investigate only.
- Agent must not modify PostgreSQL state.

## 2) Preconditions
- PostgreSQL 13+ target is reachable from agent host.
- Read-only DB user exists.
- Required views/functions are available:
  - `pg_stat_activity`
  - `pg_locks`
  - `current_database()`
- Optional:
  - `pg_stat_statements` (agent will fallback gracefully if unavailable)
- Go toolchain is installed on build host.

## 3) Configuration
Edit `config.yaml`:
- `agent_id`: unique agent identifier
- `interval`: collection interval, must be `> 0`
- `long_running_threshold`: threshold for long-running query metric, must be `> 0`
- `high_activity_threshold`: threshold for anomaly rule
- `top_n`: number of top queries
- `output_path`: snapshot JSON output path
- `database.*`: connection settings
- `database.query_timeout`: per-query timeout, must be `> 0`

Security notes:
- Use read-only credential only.
- Do not hardcode secrets in source code.
- Keep `config.yaml` file permissions restricted.

## 4) Build
Linux:
```bash
GOOS=linux GOARCH=amd64 go build -o pg-agent ./cmd/agent
```

Windows:
```bash
GOOS=windows GOARCH=amd64 go build -o pg-agent.exe ./cmd/agent
```

## 5) Run
Run one collection cycle:
```bash
./pg-agent -config ./config.yaml -once
```

Run continuous loop:
```bash
./pg-agent -config ./config.yaml
```

Stop:
- Send `SIGTERM` or `Ctrl+C`

## 6) Verify output
Expected artifact:
- JSON snapshot file at `output_path`

Example checks:
```bash
cat ./snapshot.json
```

Confirm key fields exist:
- `agent_id`, `db_type`, `db_name`, `collected_at`
- `connections`, `active`, `blocking`, `long_running`
- `top_queries`, `notes`

## 7) Rule behavior (V1)
- `blocking > 0` -> `blocking detected`
- `long_running > 0` -> `long running queries detected`
- `active > high_activity_threshold` -> `high activity detected`

## 8) Troubleshooting
Config validation fails:
- Check positive durations: `interval`, `long_running_threshold`, `database.query_timeout`
- Check DB host/port/user/dbname/sslmode

No top queries returned:
- If `pg_stat_statements` is missing: expected fallback
- If permission denied: check read-only role grants for `pg_stat_statements`

All metrics are zero/unexpected:
- Verify DB connectivity
- Verify query timeout is realistic for environment
- Review local logs from agent process

Agent exits on startup:
- Re-check config format and required fields
- Rebuild binary and rerun with `-once` for quick diagnostics

## 9) Known limitations (current draft)
- No inbound API/UI in V1.
- No long-term state storage in agent.
- No auto-remediation and no SQL write execution.
- Baseline persistence and warm-up policy are planned but not fully implemented yet.

## 10) Operational checklist
- [ ] Config validated and secrets protected
- [ ] Read-only DB account confirmed
- [ ] One-shot run (`-once`) successful
- [ ] Snapshot JSON generated and schema verified
- [ ] Continuous run tested with graceful stop
- [ ] Known limitations accepted by stakeholders

## 11) Full-Load Test (Docker, test-only)
Purpose:
- Validate anomaly rules under heavy load in non-production test environment.

Commands:
```bash
./scripts/loadtest.sh
```

Cleanup:
```bash
./scripts/loadtest.sh --cleanup-only
```

Notes:
- This Docker setup is only for test harness.
- Production runtime still follows no-Docker/no-inbound constraints for agent deployment.
- Test snapshot path: `test/output/snapshot-loadtest.json`

CI-style integration test command:
```bash
DBSENTINEL_INTEGRATION=1 go test -tags=integration -v ./test/integration -timeout 20m
```
