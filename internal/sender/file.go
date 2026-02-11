package sender

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/nine_de/DBSentinel/internal/snapshot"
)

func WriteSnapshot(path string, s snapshot.Snapshot) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		return fmt.Errorf("write snapshot: %w", err)
	}
	return nil
}
