package snapshot

import "time"

type QuerySummary struct {
	Query       string  `json:"query"`
	Calls       int64   `json:"calls"`
	TotalTimeMS float64 `json:"total_time_ms"`
	MeanTimeMS  float64 `json:"mean_time_ms"`
	Rows        int64   `json:"rows"`
}

type Alert struct {
	Code      string  `json:"code"`
	Severity  string  `json:"severity"`
	Message   string  `json:"message"`
	Value     float64 `json:"value,omitempty"`
	Threshold float64 `json:"threshold,omitempty"`
}

type Snapshot struct {
	SchemaVersion string    `json:"schema_version"`
	AgentID       string    `json:"agent_id"`
	DBType        string    `json:"db_type"`
	DBName        string    `json:"db_name"`
	CollectedAt   time.Time `json:"collected_at"`

	Connections    int     `json:"connections"`
	Active         int     `json:"active"`
	Blocking       int     `json:"blocking"`
	LongRunning    int     `json:"long_running"`
	MaxConnections int     `json:"max_connections"`
	IdleInTxn      int     `json:"idle_in_transaction"`
	ActiveRatio    float64 `json:"active_ratio"`

	TopQueries []QuerySummary `json:"top_queries"`
	Alerts     []Alert        `json:"alerts"`
	Notes      []string       `json:"notes"`
}
