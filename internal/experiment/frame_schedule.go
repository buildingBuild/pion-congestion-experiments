package experiment

import "time"

type frameSchedule struct {
	interval, next, budget time.Duration
	enabled                bool
}

func (s *frameSchedule) take(elapsed time.Duration) (scheduled time.Duration, skipped int, ready bool) {
	if s.enabled && elapsed-s.next > s.budget {
		overdue := elapsed - s.next - s.budget
		skipped = int((overdue-1)/s.interval) + 1
		s.next += time.Duration(skipped) * s.interval
	}
	if elapsed < s.next {
		return s.next, skipped, false
	}
	scheduled = s.next
	s.next += s.interval
	return scheduled, skipped, true
}
