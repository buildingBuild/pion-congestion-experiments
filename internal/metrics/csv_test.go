package metrics

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
)

func TestCSVDoesNotOverwrite(t *testing.T) {
	config := Config{}
	config.CSVPath = filepath.Join(t.TempDir(), "metrics.csv")
	monitor, err := NewSampler(config, "legacy", nil, &Observer{})
	if err != nil {
		t.Fatal(err)
	}
	if err := monitor.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSampler(config, "legacy", nil, &Observer{}); err == nil {
		t.Fatal("existing CSV was overwritten")
	}
	file, err := os.Open(config.CSVPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil || len(rows) != 1 || len(rows[0]) != 21 {
		t.Fatalf("CSV header: %v, %v", rows, err)
	}
	if optionalNumber(nil) != "" {
		t.Fatal("missing measurement was not left blank")
	}
}

func TestCSVFrameAccounting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "frames.csv")
	log, err := openCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Write(Sample{Frames: FrameStats{Generated: 10, Sent: 9, Skipped: 3, SkipReason: "latency_budget_exceeded"}}); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || len(rows[1]) != 21 {
		t.Fatalf("unexpected rows: %v", rows)
	}
	for i, want := range []string{"10", "9", "3", "latency_budget_exceeded"} {
		if rows[1][17+i] != want {
			t.Fatalf("frame column %s: got %q want %q", rows[0][17+i], rows[1][17+i], want)
		}
	}
}
