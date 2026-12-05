package metrics

import (
	"fmt"
	"io"
	"time"

	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/webrtc/v4"
)

type Config struct {
	Interval time.Duration
	CSVPath  string
	Output   io.Writer
}

type Sampler struct {
	frames           FrameStats
	controller       string
	estimator        cc.BandwidthEstimator
	observer         *Observer
	output           io.Writer
	csv              *csvLog
	startedAt        time.Time
	previousAt       time.Time
	previousSent     uint64
	previousReceived uint64
	previousTarget   int
}

func NewSampler(config Config, controller string, estimator cc.BandwidthEstimator, observer *Observer) (*Sampler, error) {
	output := config.Output
	if output == nil {
		output = io.Discard
	}
	sampler := &Sampler{controller: controller, estimator: estimator, observer: observer, output: output}
	if config.CSVPath != "" {
		log, err := openCSV(config.CSVPath)
		if err != nil {
			return nil, err
		}
		sampler.csv = log
	}
	return sampler, nil
}

func (s *Sampler) SetFrameStats(frames FrameStats) { s.frames = frames }

func (s *Sampler) Start(now time.Time) {
	s.startedAt, s.previousAt = now, now
	if s.estimator != nil {
		s.previousTarget = s.estimator.GetTargetBitrate()
	}
}

func (s *Sampler) Close() error {
	if s.csv == nil {
		return nil
	}
	return s.csv.Close()
}

func (s *Sampler) Sample(sender, receiver *webrtc.PeerConnection, phase string) error {
	sample, err := s.read(sender, receiver, phase)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.output, "[%.2fs %s/%s] target=%s send=%.3f recv=%s Mbit/s RTT=%sms jitter=%sms loss=%s%% TWCC=%d %s\n",
		sample.Elapsed.Seconds(), sample.Controller, sample.Phase, optionalNumber(sample.TargetMbps), sample.SentMbps,
		optionalNumber(sample.ReceivedMbps), optionalNumber(sample.RTTMillis), optionalNumber(sample.JitterMillis),
		optionalNumber(sample.LossPercent), sample.FeedbackReports, sample.Decision)
	fmt.Fprintf(s.output, "  Frames: generated=%d sent=%d skipped=%d skip_reason=%s\n", sample.Frames.Generated, sample.Frames.Sent, sample.Frames.Skipped, sample.Frames.SkipReason)
	if s.csv != nil {
		return s.csv.Write(sample)
	}
	return nil
}

func (s *Sampler) read(sender, receiver *webrtc.PeerConnection, phase string) (Sample, error) {
	sent, err := s.observer.Snapshot()
	if err != nil {
		return Sample{}, fmt.Errorf("paced RTP write failed: %w", err)
	}
	received := ReadRTP(receiver, "video")
	now := time.Now()
	sample := Sample{
		Frames:    s.frames,
		Timestamp: now, Elapsed: now.Sub(s.startedAt), Interval: now.Sub(s.previousAt),
		Phase: phase, Controller: s.controller, LostPackets: received.LostPackets,
		SentPackets: sent.Packets, ReceivedPackets: received.Packets, FeedbackReports: s.observer.FeedbackReports(),
	}
	sample.TargetMbps, sample.Decision = s.decision()
	sample.RTTMillis, sample.RTTSource = collectRTT(sender.GetStats())
	if sample.RTTMillis == nil {
		if pair, ok := sender.SCTP().Transport().ICETransport().GetSelectedCandidatePairStats(); ok && pair.ResponsesReceived > 0 {
			value := pair.CurrentRoundTripTime * 1000
			sample.RTTMillis, sample.RTTSource = &value, "ice"
		}
	}
	if received.Valid {
		jitter := received.JitterSeconds * 1000
		loss := LossPercent(received.Packets, received.LostPackets)
		rate := RateMbps(received.Bytes, s.previousReceived, sample.Interval)
		sample.JitterMillis, sample.LossPercent, sample.ReceivedMbps = &jitter, &loss, &rate
	}
	sample.SentMbps = RateMbps(sent.Bytes, s.previousSent, sample.Interval)
	s.previousAt, s.previousSent, s.previousReceived = now, sent.Bytes, received.Bytes
	return sample, nil
}

func (s *Sampler) decision() (*float64, string) {
	if s.estimator == nil {
		return nil, "sample schedule; no adaptive controller"
	}
	current := s.estimator.GetTargetBitrate()
	mbps := float64(current) / 1_000_000
	action := "hold"
	if current > s.previousTarget {
		action = "increase"
	} else if current < s.previousTarget {
		action = "decrease"
	}
	s.previousTarget = current
	if s.controller == "fixed" {
		return &mbps, "hold configured bitrate"
	}
	if s.observer.FeedbackReports() == 0 {
		return &mbps, action + "; awaiting TWCC feedback"
	}
	stats := s.estimator.GetStats()
	lossEstimate, _ := stats["averageLoss"].(float64)
	reportedLoss, _ := stats["lastReportedLoss"].(float64)
	return &mbps, fmt.Sprintf("%s; GCC usage=%v state=%v loss_estimate=%.2f%% reported_loss=%.2f%%",
		action, stats["usage"], stats["state"], lossEstimate*100, reportedLoss*100)
}
