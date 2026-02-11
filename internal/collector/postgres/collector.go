package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nine_de/DBSentinel/internal/config"
	"github.com/nine_de/DBSentinel/internal/snapshot"
)

type Collector struct {
	pool         *pgxpool.Pool
	queryTimeout time.Duration
}

func New(ctx context.Context, cfg config.Config) (*Collector, error) {
	queryTimeout, err := time.ParseDuration(cfg.Database.QueryTimeout)
	if err != nil {
		return nil, fmt.Errorf("parse query timeout: %w", err)
	}
	dsn := buildConnURL(cfg.Database)

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}
	poolCfg.MaxConns = cfg.Database.MaxConns
	poolCfg.MinConns = cfg.Database.MinConns

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	return &Collector{pool: pool, queryTimeout: queryTimeout}, nil
}

func (c *Collector) Close() {
	if c.pool != nil {
		c.pool.Close()
	}
}

func (c *Collector) Collect(ctx context.Context, agentID string, longRunningThreshold time.Duration, topN int) snapshot.Snapshot {
	s := snapshot.Snapshot{
		SchemaVersion: "v2",
		AgentID:       agentID,
		DBType:        "postgresql",
		CollectedAt:   time.Now().UTC(),
		TopQueries:    make([]snapshot.QuerySummary, 0, topN),
		Alerts:        make([]snapshot.Alert, 0, 8),
		Notes:         make([]string, 0, 8),
	}

	s.DBName = c.currentDB(ctx)
	s.Connections = c.totalConnections(ctx)
	s.Active = c.activeConnections(ctx)
	s.MaxConnections = c.maxConnections(ctx)
	s.Blocking = c.blockingCount(ctx)
	s.IdleInTxn = c.idleInTransactionCount(ctx)
	s.LongRunning = c.longRunningCount(ctx, longRunningThreshold)
	if s.Connections > 0 {
		s.ActiveRatio = float64(s.Active) / float64(s.Connections)
	}
	topQueries, topQueryNotes := c.topQueries(ctx, topN)
	s.TopQueries = topQueries
	s.Notes = append(s.Notes, topQueryNotes...)

	return s
}

func (c *Collector) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.queryTimeout)
}

func buildConnURL(dbCfg config.Database) string {
	u := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(dbCfg.Host, strconv.Itoa(dbCfg.Port)),
		Path:   dbCfg.DBName,
	}
	if dbCfg.Password == "" {
		u.User = url.User(dbCfg.User)
	} else {
		u.User = url.UserPassword(dbCfg.User, dbCfg.Password)
	}
	q := u.Query()
	q.Set("sslmode", dbCfg.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

func (c *Collector) currentDB(ctx context.Context) string {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	var db string
	if err := c.pool.QueryRow(qctx, `SELECT current_database()`).Scan(&db); err != nil {
		log.Printf("collector error: current_database: %v", err)
		return "unknown"
	}
	return db
}

func (c *Collector) totalConnections(ctx context.Context) int {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	var n int
	if err := c.pool.QueryRow(qctx, `SELECT COUNT(*) FROM pg_stat_activity`).Scan(&n); err != nil {
		log.Printf("collector error: total connections: %v", err)
		return 0
	}
	return n
}

func (c *Collector) activeConnections(ctx context.Context) int {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	var n int
	if err := c.pool.QueryRow(qctx, `SELECT COUNT(*) FROM pg_stat_activity WHERE state = 'active'`).Scan(&n); err != nil {
		log.Printf("collector error: active connections: %v", err)
		return 0
	}
	return n
}

func (c *Collector) blockingCount(ctx context.Context) int {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	const query = `
SELECT COUNT(*)
FROM pg_stat_activity
WHERE wait_event_type = 'Lock'
`
	var n int
	if err := c.pool.QueryRow(qctx, query).Scan(&n); err != nil {
		log.Printf("collector error: blocking count: %v", err)
		return 0
	}
	return n
}

func (c *Collector) maxConnections(ctx context.Context) int {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	const query = `SELECT current_setting('max_connections')::int`
	var n int
	if err := c.pool.QueryRow(qctx, query).Scan(&n); err != nil {
		log.Printf("collector error: max connections: %v", err)
		return 0
	}
	return n
}

func (c *Collector) idleInTransactionCount(ctx context.Context) int {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	const query = `
SELECT COUNT(*)
FROM pg_stat_activity
WHERE state = 'idle in transaction'
`
	var n int
	if err := c.pool.QueryRow(qctx, query).Scan(&n); err != nil {
		log.Printf("collector error: idle in transaction count: %v", err)
		return 0
	}
	return n
}

func (c *Collector) longRunningCount(ctx context.Context, threshold time.Duration) int {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	const query = `
SELECT COUNT(*)
FROM pg_stat_activity
WHERE state = 'active'
  AND now() - query_start > $1::interval
`
	interval := fmt.Sprintf("%f seconds", threshold.Seconds())

	var n int
	if err := c.pool.QueryRow(qctx, query, interval).Scan(&n); err != nil {
		log.Printf("collector error: long running count: %v", err)
		return 0
	}
	return n
}

func (c *Collector) topQueries(ctx context.Context, topN int) ([]snapshot.QuerySummary, []string) {
	qctx, cancel := c.withTimeout(ctx)
	defer cancel()

	const query = `
SELECT
  LEFT(regexp_replace(query, '\\s+', ' ', 'g'), 180) AS query,
  calls,
  total_exec_time,
  mean_exec_time,
  rows
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT $1
`

	rows, err := c.pool.Query(qctx, query, topN)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "42P01":
				log.Printf("collector info: pg_stat_statements extension not available, fallback without top queries: %v", err)
				return []snapshot.QuerySummary{}, []string{"pg_stat_statements not available"}
			case "42501":
				log.Printf("collector warning: pg_stat_statements permission denied, fallback without top queries: %v", err)
				return []snapshot.QuerySummary{}, []string{"pg_stat_statements permission denied"}
			}
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(qctx.Err(), context.DeadlineExceeded) {
			log.Printf("collector warning: top queries timeout, fallback without top queries: %v", err)
			return []snapshot.QuerySummary{}, []string{"pg_stat_statements query timeout"}
		}
		log.Printf("collector error: top queries: %v", err)
		return []snapshot.QuerySummary{}, []string{"top queries collection failed"}
	}
	defer rows.Close()

	out := make([]snapshot.QuerySummary, 0, topN)
	for rows.Next() {
		var q snapshot.QuerySummary
		if err := rows.Scan(&q.Query, &q.Calls, &q.TotalTimeMS, &q.MeanTimeMS, &q.Rows); err != nil {
			log.Printf("collector error: scan top query: %v", err)
			continue
		}
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		log.Printf("collector error: top query rows: %v", err)
	}
	return out, nil
}
