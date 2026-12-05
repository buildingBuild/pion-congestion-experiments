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
	if err != nil || len(rows) != 1 || len(rows[0]) != 17 {
		t.Fatalf("CSV header: %v, %v", rows, err)
	}
	if optionalNumber(nil) != "" {
		t.Fatal("missing measurement was not left blank")
	}
}
