//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type snapshotFile struct {
	SchemaVersion  string `json:"schema_version"`
	AgentID        string `json:"agent_id"`
	DBType         string `json:"db_type"`
	DBName         string `json:"db_name"`
	Connections    int    `json:"connections"`
	Active         int    `json:"active"`
	MaxConnections int    `json:"max_connections"`
	TopQueries     []any  `json:"top_queries"`
}

func TestCollectSnapshotUnderLoad(t *testing.T) {
	if os.Getenv("DBSENTINEL_INTEGRATION") != "1" {
		t.Skip("set DBSENTINEL_INTEGRATION=1 to enable integration tests")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker is required for integration test")
	}

	root := repoRoot(t)
	composeFile := filepath.Join(root, "test", "docker-compose.loadtest.yml")
	configFile := filepath.Join(root, "test", "config.loadtest.yaml")
	outputFile := filepath.Join(root, "test", "output", "snapshot-loadtest.json")

	_ = os.Remove(outputFile)
	downCompose(t, root, composeFile)
	t.Cleanup(func() {
		downCompose(t, root, composeFile)
	})

	runCommand(t, root, 2*time.Minute, "docker", "compose", "-f", composeFile, "up", "-d", "postgres")
	waitForPostgres(t, root, composeFile)

	// Prepare pgbench dataset (small enough for CI while still producing measurable load).
	runCommand(t, root, 2*time.Minute, "docker", "compose", "-f", composeFile, "exec", "-T", "postgres", "pgbench", "-i", "-s", "5", "-U", "postgres", "postgres")

	loadCmd := exec.Command("docker", "compose", "-f", composeFile, "exec", "-T", "postgres", "bash", "-lc", "pgbench -c 20 -j 4 -T 12 -U postgres postgres")
	loadCmd.Dir = root
	loadOutput, err := loadCmd.StdoutPipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	loadCmd.Stderr = loadCmd.Stdout
	if err := loadCmd.Start(); err != nil {
		t.Fatalf("start pgbench load: %v", err)
	}
	t.Log("pgbench load started")
	time.Sleep(2 * time.Second)
	runCommand(t, root, 60*time.Second, "go", "run", "./cmd/agent", "-config", configFile, "-once")
	loadBytes, _ := io.ReadAll(loadOutput)
	if err := loadCmd.Wait(); err != nil {
		t.Fatalf("pgbench load failed: %v\n%s", err, string(loadBytes))
	}

	raw, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("read snapshot output: %v", err)
	}
	var s snapshotFile
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("parse snapshot json: %v", err)
	}

	if s.SchemaVersion != "v2" {
		t.Fatalf("unexpected schema_version: got %q want %q", s.SchemaVersion, "v2")
	}
	if s.DBType != "postgresql" {
		t.Fatalf("unexpected db_type: got %q want %q", s.DBType, "postgresql")
	}
	if s.DBName == "" {
		t.Fatalf("db_name is empty")
	}
	if s.Connections <= 0 {
		t.Fatalf("connections should be > 0, got %d", s.Connections)
	}
	if s.MaxConnections != 200 {
		t.Fatalf("max_connections mismatch: got %d want %d", s.MaxConnections, 200)
	}
	if len(s.TopQueries) == 0 {
		t.Fatalf("expected top_queries to have data under load")
	}
}

func waitForPostgres(t *testing.T, root, composeFile string) {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	readyStreak := 0
	for {
		if time.Now().After(deadline) {
			t.Fatalf("postgres did not become ready in time")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, "docker", "compose", "-f", composeFile, "exec", "-T", "postgres", "pg_isready", "-U", "postgres", "-d", "postgres")
		cmd.Dir = root
		if err := cmd.Run(); err == nil {
			readyStreak++
			cancel()
			if readyStreak >= 3 {
				time.Sleep(2 * time.Second)
				return
			}
		} else {
			readyStreak = 0
			cancel()
		}
		time.Sleep(1 * time.Second)
	}
}

func downCompose(t *testing.T, root, composeFile string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "compose", "-f", composeFile, "down", "-v")
	cmd.Dir = root
	_ = cmd.Run()
}

func runCommand(t *testing.T, dir string, timeout time.Duration, name string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: %s %v\nerror: %v\noutput:\n%s", name, args, err, string(out))
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("failed to resolve current file path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	return root
}
