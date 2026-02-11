package rules

import "github.com/nine_de/DBSentinel/internal/snapshot"

const (
	SeverityInfo     = "INFO"
	SeverityWarn     = "WARN"
	SeverityCritical = "CRITICAL"
)

type Config struct {
	HighActivityThreshold      int
	ConnectionUsageWarnPct     float64
	ConnectionUsageCriticalPct float64
	IdleInTxnWarn              int
	IdleInTxnCritical          int
	ActiveRatioWarn            float64
	ActiveRatioConsecutive     int
	TopQueryMeanBaselineMS     float64
	TopQueryMeanWarnMultiplier float64
	TopQueryMeanCritMultiplier float64
}

type State struct {
	HighActiveRatioStreak int
}

func Apply(s *snapshot.Snapshot, cfg Config, st *State) {
	if s == nil {
		return
	}
	if st == nil {
		st = &State{}
	}

	if s.Blocking > 0 {
		addNote(s, "blocking detected")
		addAlert(s, snapshot.Alert{
			Code:      "BLOCKING_DETECTED",
			Severity:  SeverityWarn,
			Message:   "Blocking sessions detected",
			Value:     float64(s.Blocking),
			Threshold: 0,
		})
	}
	if s.LongRunning > 0 {
		addNote(s, "long running queries detected")
		addAlert(s, snapshot.Alert{
			Code:      "LONG_RUNNING_DETECTED",
			Severity:  SeverityWarn,
			Message:   "Long running queries detected",
			Value:     float64(s.LongRunning),
			Threshold: 0,
		})
	}
	if s.Active > cfg.HighActivityThreshold {
		addNote(s, "high activity detected")
		addAlert(s, snapshot.Alert{
			Code:      "HIGH_ACTIVITY_DETECTED",
			Severity:  SeverityWarn,
			Message:   "Active connections are above high activity threshold",
			Value:     float64(s.Active),
			Threshold: float64(cfg.HighActivityThreshold),
		})
	}

	if s.MaxConnections > 0 {
		usagePct := (float64(s.Connections) / float64(s.MaxConnections)) * 100
		switch {
		case usagePct >= cfg.ConnectionUsageCriticalPct:
			addAlert(s, snapshot.Alert{
				Code:      "CONNECTION_USAGE_HIGH",
				Severity:  SeverityCritical,
				Message:   "Connection usage is critically high",
				Value:     usagePct,
				Threshold: cfg.ConnectionUsageCriticalPct,
			})
			addNote(s, "connection usage critically high")
		case usagePct >= cfg.ConnectionUsageWarnPct:
			addAlert(s, snapshot.Alert{
				Code:      "CONNECTION_USAGE_HIGH",
				Severity:  SeverityWarn,
				Message:   "Connection usage is high",
				Value:     usagePct,
				Threshold: cfg.ConnectionUsageWarnPct,
			})
			addNote(s, "connection usage high")
		}
	}

	switch {
	case s.IdleInTxn >= cfg.IdleInTxnCritical:
		addAlert(s, snapshot.Alert{
			Code:      "IDLE_IN_TRANSACTION_HIGH",
			Severity:  SeverityCritical,
			Message:   "Idle in transaction sessions are critically high",
			Value:     float64(s.IdleInTxn),
			Threshold: float64(cfg.IdleInTxnCritical),
		})
		addNote(s, "idle in transaction critically high")
	case s.IdleInTxn >= cfg.IdleInTxnWarn:
		addAlert(s, snapshot.Alert{
			Code:      "IDLE_IN_TRANSACTION_HIGH",
			Severity:  SeverityWarn,
			Message:   "Idle in transaction sessions are high",
			Value:     float64(s.IdleInTxn),
			Threshold: float64(cfg.IdleInTxnWarn),
		})
		addNote(s, "idle in transaction high")
	}

	if s.ActiveRatio >= cfg.ActiveRatioWarn {
		st.HighActiveRatioStreak++
	} else {
		st.HighActiveRatioStreak = 0
	}
	if st.HighActiveRatioStreak >= cfg.ActiveRatioConsecutive {
		addAlert(s, snapshot.Alert{
			Code:      "ACTIVE_RATIO_SUSTAINED_HIGH",
			Severity:  SeverityWarn,
			Message:   "Active to total ratio is high for consecutive cycles",
			Value:     s.ActiveRatio,
			Threshold: cfg.ActiveRatioWarn,
		})
		addNote(s, "active ratio sustained high")
	}

	topMean := maxTopQueryMean(s.TopQueries)
	if cfg.TopQueryMeanBaselineMS > 0 && topMean > 0 {
		criticalThreshold := cfg.TopQueryMeanBaselineMS * cfg.TopQueryMeanCritMultiplier
		warnThreshold := cfg.TopQueryMeanBaselineMS * cfg.TopQueryMeanWarnMultiplier
		switch {
		case topMean >= criticalThreshold:
			addAlert(s, snapshot.Alert{
				Code:      "TOP_QUERY_MEAN_SPIKE",
				Severity:  SeverityCritical,
				Message:   "Top query mean execution time spike detected",
				Value:     topMean,
				Threshold: criticalThreshold,
			})
			addNote(s, "top query mean time critically high")
		case topMean >= warnThreshold:
			addAlert(s, snapshot.Alert{
				Code:      "TOP_QUERY_MEAN_SPIKE",
				Severity:  SeverityWarn,
				Message:   "Top query mean execution time is above baseline",
				Value:     topMean,
				Threshold: warnThreshold,
			})
			addNote(s, "top query mean time high")
		}
	}

	for _, n := range s.Notes {
		if n == "pg_stat_statements not available" || n == "pg_stat_statements permission denied" {
			addAlert(s, snapshot.Alert{
				Code:     "TOP_QUERY_COLLECTION_LIMITED",
				Severity: SeverityInfo,
				Message:  n,
			})
		}
	}
}

func addNote(s *snapshot.Snapshot, note string) {
	for _, existing := range s.Notes {
		if existing == note {
			return
		}
	}
	s.Notes = append(s.Notes, note)
}

func addAlert(s *snapshot.Snapshot, alert snapshot.Alert) {
	for _, existing := range s.Alerts {
		if existing.Code == alert.Code && existing.Severity == alert.Severity && existing.Message == alert.Message {
			return
		}
	}
	s.Alerts = append(s.Alerts, alert)
}

func maxTopQueryMean(queries []snapshot.QuerySummary) float64 {
	var maxMean float64
	for _, q := range queries {
		if q.MeanTimeMS > maxMean {
			maxMean = q.MeanTimeMS
		}
	}
	return maxMean
}
