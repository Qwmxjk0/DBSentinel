package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nine_de/DBSentinel/internal/collector/postgres"
	"github.com/nine_de/DBSentinel/internal/config"
	"github.com/nine_de/DBSentinel/internal/rules"
	"github.com/nine_de/DBSentinel/internal/sender"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	once := flag.Bool("once", false, "collect once and exit")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	interval, err := time.ParseDuration(cfg.Interval)
	if err != nil {
		log.Fatalf("invalid interval: %v", err)
	}
	longRunningThreshold, err := time.ParseDuration(cfg.LongRunningThreshold)
	if err != nil {
		log.Fatalf("invalid long_running_threshold: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	collector, err := postgres.New(ctx, cfg)
	if err != nil {
		log.Fatalf("collector init error: %v", err)
	}
	defer collector.Close()
	ruleState := &rules.State{}

	collectAndWrite := func() {
		s := collector.Collect(ctx, cfg.AgentID, longRunningThreshold, cfg.TopN)
		rules.Apply(&s, rules.Config{
			HighActivityThreshold:      cfg.HighActivityThreshold,
			ConnectionUsageWarnPct:     cfg.ConnectionUsageWarnPct,
			ConnectionUsageCriticalPct: cfg.ConnectionUsageCriticalPct,
			IdleInTxnWarn:              cfg.IdleInTransactionWarn,
			IdleInTxnCritical:          cfg.IdleInTransactionCritical,
			ActiveRatioWarn:            cfg.ActiveRatioWarn,
			ActiveRatioConsecutive:     cfg.ActiveRatioConsecutive,
			TopQueryMeanBaselineMS:     cfg.TopQueryMeanBaselineMS,
			TopQueryMeanWarnMultiplier: cfg.TopQueryMeanWarnMultiplier,
			TopQueryMeanCritMultiplier: cfg.TopQueryMeanCritMultiplier,
		}, ruleState)
		if err := sender.WriteSnapshot(cfg.OutputPath, s); err != nil {
			log.Printf("write snapshot error: %v", err)
			return
		}
		log.Printf("snapshot written: path=%s db=%s connections=%d active=%d", cfg.OutputPath, s.DBName, s.Connections, s.Active)
	}

	collectAndWrite()
	if *once {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("agent stopping")
			return
		case <-ticker.C:
			collectAndWrite()
		}
	}
}
