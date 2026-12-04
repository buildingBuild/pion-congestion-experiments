package experiment

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func validationDirectory(t *testing.T) string {
	t.Helper()
	output := t.TempDir()
	if base := os.Getenv("PION_TEST_RESULTS_DIR"); base != "" {
		if err := os.MkdirAll(base, 0755); err != nil {
			t.Fatal(err)
		}
		var err error
		output, err = os.MkdirTemp(base, "loss-recovery-")
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("preserving measured vnet CSVs in %s", output)
	}
	return output
}

func writeValidationResults(t *testing.T, output string, rows [][]string) {
	t.Helper()
	file, err := os.OpenFile(filepath.Join(output, "summary.csv"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		t.Fatal(err)
	}
	writer := csv.NewWriter(file)
	err = writer.WriteAll(rows)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("write measured summary: %v, %v", err, closeErr)
	}
	metadata, err := json.MarshalIndent(map[string]any{
		"test_passed": !t.Failed(), "timestamp_utc": time.Now().UTC().Format(time.RFC3339),
		"network": "pion-vnet in-memory", "go_version": runtime.Version(), "os": runtime.GOOS, "arch": runtime.GOARCH,
		"initial_bitrate_bps": 800_000, "min_bitrate_bps": 100_000, "max_bitrate_bps": 2_000_000,
		"nack_requests_per_packet_limit": 2, "frames_per_phase": 60, "source_fps": 30,
		"loss_filter":     "during loss, drop RTP header sequence % 5 == 0, separately for primary and RTX; preserve ICE/DTLS/RTCP",
		"phase_durations": "actual elapsed times in summary.csv; backpressure can extend nominal 2-second phases",
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "run.json"), append(metadata, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}
