package config

import "testing"

func validConfig() Config {
	return Config{
		AgentID:                    "agent-1",
		Interval:                   "15s",
		LongRunningThreshold:       "30s",
		HighActivityThreshold:      10,
		TopN:                       5,
		OutputPath:                 "./snapshot.json",
		ConnectionUsageWarnPct:     80,
		ConnectionUsageCriticalPct: 95,
		IdleInTransactionWarn:      3,
		IdleInTransactionCritical:  10,
		ActiveRatioWarn:            0.7,
		ActiveRatioConsecutive:     3,
		TopQueryMeanBaselineMS:     200,
		TopQueryMeanWarnMultiplier: 2,
		TopQueryMeanCritMultiplier: 4,
		Database: Database{
			Host:         "127.0.0.1",
			Port:         5432,
			User:         "readonly",
			Password:     "secret",
			DBName:       "postgres",
			SSLMode:      "require",
			MaxConns:     4,
			MinConns:     1,
			QueryTimeout: "1s",
		},
	}
}

func TestValidateDurationMustBePositive(t *testing.T) {
	cfg := validConfig()
	cfg.Interval = "0s"
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected interval validation error")
	}

	cfg = validConfig()
	cfg.LongRunningThreshold = "0s"
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected long_running_threshold validation error")
	}

	cfg = validConfig()
	cfg.Database.QueryTimeout = "0s"
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected query_timeout validation error")
	}
}

func TestValidateSuccess(t *testing.T) {
	cfg := validConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
}
