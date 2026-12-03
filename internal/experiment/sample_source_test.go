package experiment

import (
	"testing"
	"time"
)

func TestSyntheticSourceTracksTarget(t *testing.T) {
	frame := time.Second / 30
	low, high := videoPayloadBytes(500_000, frame), videoPayloadBytes(1_000_000, frame)
	if high < 2*low-1 || high > 2*low+1 {
		t.Fatalf("doubling target did not double synthetic load: %d -> %d", low, high)
	}
	if offered := float64(high*8) / frame.Seconds(); offered > 900_001 {
		t.Fatalf("source did not reserve packetization headroom: %f", offered)
	}
}

func TestLegacyPayloadSteps(t *testing.T) {
	source := newSyntheticSource(mediaConfig{
		kind: "video", payloadBytes: 1000, payloadStepBytes: 200, payloadStepInterval: time.Second,
	}, nil)
	for _, step := range []struct {
		elapsed time.Duration
		bytes   int
	}{
		{500 * time.Millisecond, 1000},
		{time.Second, 1200},
		{3200 * time.Millisecond, 1600},
	} {
		if got := len(source.next(0, step.elapsed)); got != step.bytes {
			t.Fatalf("payload at %s: got %d bytes, want %d", step.elapsed, got, step.bytes)
		}
	}
}
