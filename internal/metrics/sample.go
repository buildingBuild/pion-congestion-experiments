package metrics

import "time"

type Sample struct {
	Timestamp                                          time.Time
	Elapsed, Interval                                  time.Duration
	Phase, Controller                                  string
	TargetMbps                                         *float64
	SentMbps                                           float64
	ReceivedMbps, RTTMillis, JitterMillis, LossPercent *float64
	RTTSource                                          string
	LostPackets                                        int64
	SentPackets, ReceivedPackets, FeedbackReports      uint64
	Decision                                           string
}
