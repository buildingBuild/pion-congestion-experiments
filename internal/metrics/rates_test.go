package metrics

import (
	"math"
	"testing"
	"time"
)

func TestIntervalMetrics(t *testing.T) {
	if got := RateMbps(125_000, 0, time.Second); got != 1 {
		t.Fatalf("bitrate conversion: %v", got)
	}
	if got := RateMbps(10, 20, time.Second); got != 0 {
		t.Fatalf("counter reset underflow: %v", got)
	}
	if got := LossPercent(90, 10); got != 10 {
		t.Fatalf("loss denominator: %v", got)
	}
	if got := LossPercent(100, -1); got != 0 || math.IsNaN(got) {
		t.Fatalf("negative loss: %v", got)
	}
	if got := LossPercent(0, 0); got != 0 {
		t.Fatalf("empty receiver: %v", got)
	}
}
