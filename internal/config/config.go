package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Database struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	DBName       string `yaml:"dbname"`
	SSLMode      string `yaml:"sslmode"`
	MaxConns     int32  `yaml:"max_conns"`
	MinConns     int32  `yaml:"min_conns"`
	QueryTimeout string `yaml:"query_timeout"`
}

type Config struct {
	AgentID                    string   `yaml:"agent_id"`
	Interval                   string   `yaml:"interval"`
	LongRunningThreshold       string   `yaml:"long_running_threshold"`
	HighActivityThreshold      int      `yaml:"high_activity_threshold"`
	TopN                       int      `yaml:"top_n"`
	OutputPath                 string   `yaml:"output_path"`
	ConnectionUsageWarnPct     float64  `yaml:"connection_usage_warn_pct"`
	ConnectionUsageCriticalPct float64  `yaml:"connection_usage_critical_pct"`
	IdleInTransactionWarn      int      `yaml:"idle_in_transaction_warn"`
	IdleInTransactionCritical  int      `yaml:"idle_in_transaction_critical"`
	ActiveRatioWarn            float64  `yaml:"active_ratio_warn"`
	ActiveRatioConsecutive     int      `yaml:"active_ratio_consecutive"`
	TopQueryMeanBaselineMS     float64  `yaml:"top_query_mean_baseline_ms"`
	TopQueryMeanWarnMultiplier float64  `yaml:"top_query_mean_warn_multiplier"`
	TopQueryMeanCritMultiplier float64  `yaml:"top_query_mean_critical_multiplier"`
	Database                   Database `yaml:"database"`
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if c.Database.Host == "" || c.Database.User == "" || c.Database.DBName == "" {
		return fmt.Errorf("database host, user, dbname are required")
	}
	if c.Database.Port <= 0 {
		return fmt.Errorf("database port must be > 0")
	}
	interval, err := time.ParseDuration(c.Interval)
	if err != nil {
		return fmt.Errorf("invalid interval: %w", err)
	}
	if interval <= 0 {
		return fmt.Errorf("interval must be > 0")
	}
	longRunningThreshold, err := time.ParseDuration(c.LongRunningThreshold)
	if err != nil {
		return fmt.Errorf("invalid long_running_threshold: %w", err)
	}
	if longRunningThreshold <= 0 {
		return fmt.Errorf("long_running_threshold must be > 0")
	}
	queryTimeout, err := time.ParseDuration(c.Database.QueryTimeout)
	if err != nil {
		return fmt.Errorf("invalid database.query_timeout: %w", err)
	}
	if queryTimeout <= 0 {
		return fmt.Errorf("database.query_timeout must be > 0")
	}
	if c.TopN <= 0 {
		return fmt.Errorf("top_n must be > 0")
	}
	if c.OutputPath == "" {
		return fmt.Errorf("output_path is required")
	}
	if c.HighActivityThreshold < 0 {
		return fmt.Errorf("high_activity_threshold must be >= 0")
	}
	if c.Database.MaxConns <= 0 {
		return fmt.Errorf("database.max_conns must be > 0")
	}
	if c.Database.MinConns < 0 || c.Database.MinConns > c.Database.MaxConns {
		return fmt.Errorf("database.min_conns must be between 0 and max_conns")
	}
	if c.Database.SSLMode == "" {
		return fmt.Errorf("database.sslmode is required")
	}
	if c.ConnectionUsageWarnPct <= 0 || c.ConnectionUsageWarnPct >= 100 {
		return fmt.Errorf("connection_usage_warn_pct must be between 0 and 100")
	}
	if c.ConnectionUsageCriticalPct <= c.ConnectionUsageWarnPct || c.ConnectionUsageCriticalPct > 100 {
		return fmt.Errorf("connection_usage_critical_pct must be > warn and <= 100")
	}
	if c.IdleInTransactionWarn < 0 {
		return fmt.Errorf("idle_in_transaction_warn must be >= 0")
	}
	if c.IdleInTransactionCritical < c.IdleInTransactionWarn {
		return fmt.Errorf("idle_in_transaction_critical must be >= idle_in_transaction_warn")
	}
	if c.ActiveRatioWarn <= 0 || c.ActiveRatioWarn > 1 {
		return fmt.Errorf("active_ratio_warn must be between 0 and 1")
	}
	if c.ActiveRatioConsecutive <= 0 {
		return fmt.Errorf("active_ratio_consecutive must be > 0")
	}
	if c.TopQueryMeanBaselineMS < 0 {
		return fmt.Errorf("top_query_mean_baseline_ms must be >= 0")
	}
	if c.TopQueryMeanWarnMultiplier <= 0 {
		return fmt.Errorf("top_query_mean_warn_multiplier must be > 0")
	}
	if c.TopQueryMeanCritMultiplier < c.TopQueryMeanWarnMultiplier {
		return fmt.Errorf("top_query_mean_critical_multiplier must be >= top_query_mean_warn_multiplier")
	}
	return nil
}
