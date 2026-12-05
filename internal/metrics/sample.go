package metrics

import "time"

type FrameStats struct {
	Generated, Sent, Skipped uint64
	SkipReason               string
}

type Sample struct {
	Frames                                             FrameStats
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
