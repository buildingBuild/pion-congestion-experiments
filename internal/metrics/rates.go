package metrics

import "time"

func LossPercent(received uint64, lost int64) float64 {
	// RFC3550 loss counters can go negative after duplicates or late arrivals.
	missing := float64(max(int64(0), lost))
	if total := float64(received) + missing; total > 0 {
		return 100 * missing / total
	}
	return 0
}

func RateMbps(current, previous uint64, elapsed time.Duration) float64 {
	if elapsed <= 0 || current < previous {
		return 0
	}
	return float64(current-previous) * 8 / elapsed.Seconds() / 1_000_000
}
