package rules

import (
	"testing"

	"github.com/nine_de/DBSentinel/internal/snapshot"
)

func TestApplyPreservesExistingNotesAndAddsAnomalyNotes(t *testing.T) {
	s := snapshot.Snapshot{
		Connections:    90,
		Active:         75,
		Blocking:       1,
		LongRunning:    2,
		MaxConnections: 100,
		IdleInTxn:      4,
		ActiveRatio:    0.83,
		TopQueries: []snapshot.QuerySummary{
			{Query: "select 1", MeanTimeMS: 500},
		},
		Notes: []string{"pg_stat_statements not available"},
	}

	state := &State{HighActiveRatioStreak: 2}
	Apply(&s, Config{
		HighActivityThreshold:      10,
		ConnectionUsageWarnPct:     80,
		ConnectionUsageCriticalPct: 95,
		IdleInTxnWarn:              3,
		IdleInTxnCritical:          10,
		ActiveRatioWarn:            0.7,
		ActiveRatioConsecutive:     3,
		TopQueryMeanBaselineMS:     200,
		TopQueryMeanWarnMultiplier: 2,
		TopQueryMeanCritMultiplier: 4,
	}, state)

	expected := map[string]bool{
		"pg_stat_statements not available": true,
		"blocking detected":                true,
		"long running queries detected":    true,
		"high activity detected":           true,
		"connection usage high":            true,
		"idle in transaction high":         true,
		"active ratio sustained high":      true,
		"top query mean time high":         true,
	}
	if len(s.Notes) != len(expected) {
		t.Fatalf("unexpected notes size: got %d want %d (%v)", len(s.Notes), len(expected), s.Notes)
	}
	for _, n := range s.Notes {
		if !expected[n] {
			t.Fatalf("unexpected note: %s", n)
		}
	}
	if len(s.Alerts) == 0 {
		t.Fatalf("expected alerts to be populated")
	}
}
