package experiment

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"

	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
	"github.com/buildingBuild/pion-congestion-experiments/internal/video"
)

type mediaConfig struct {
	name                string
	kind                string
	codec               webrtc.RTPCodecCapability
	sampleInterval      time.Duration
	duration            time.Duration
	payloadBytes        int
	payloadStepBytes    int
	payloadStepInterval time.Duration
	videoOptions        *Config
	source              mediaSource
	recorder            *video.Recorder
}

type sendResult struct {
	frames           metrics.FrameStats
	samples          int
	payloadBytes     uint64
	finalSampleBytes int
	duration         time.Duration
}

func runMedia(config mediaConfig, output io.Writer) (runErr error) {
	fmt.Fprintf(output, "\n=== %s transfer: Peer A -> Peer B ===\n", config.name)
	if config.duration < config.sampleInterval {
		return fmt.Errorf("%s duration must be at least %s", config.kind, config.sampleInterval)
	}
	session, err := newMediaSession(config, output)
	if err != nil {
		return err
	}
	defer func() {
		if err := session.close(); err != nil && runErr == nil {
			runErr = err
		}
	}()
	transportBefore := metrics.TransportBytesSent(session.peers.sender)
	result, err := session.send(config)
	if err != nil {
		return err
	}
	if err := session.track.waitForPacket(config.kind); err != nil {
		return err
	}
	time.Sleep(200 * time.Millisecond)
	if err := session.sample("drain"); err != nil {
		return err
	}
	printMediaMetrics(output, session.peers, config, result, &session.track.received, transportBefore)
	return nil
}

func (s *mediaSession) send(config mediaConfig) (sendResult, error) {
	source := config.source
	if source == nil {
		source = newSyntheticSource(config, s.controller)
	}
	result := sendResult{finalSampleBytes: config.payloadBytes}
	startedAt := time.Now()
	schedule := frameSchedule{interval: config.sampleInterval, next: config.sampleInterval}
	skipping := config.videoOptions != nil && config.videoOptions.Video.FrameSkipping
	if skipping {
		schedule.enabled = true
		schedule.budget = config.videoOptions.Video.FrameLatencyBudget
	}
	var metricsTicks <-chan time.Time
	if s.sampler != nil {
		s.sampler.Start(startedAt)
		metricsTicker := time.NewTicker(config.videoOptions.Metrics.Interval)
		defer metricsTicker.Stop()
		metricsTicks = metricsTicker.C
	}
	ticker := time.NewTicker(config.sampleInterval)
	defer ticker.Stop()
	finished := time.NewTimer(config.duration)
	defer finished.Stop()

sendLoop:
	for {
		select {
		case <-ticker.C:
			elapsed := time.Since(startedAt)
			if elapsed >= config.duration {
				break sendLoop
			}
			if skipping {
				oldest := schedule.next
				_, skipped, ready := schedule.take(elapsed)
				if skipped > 0 {
					result.frames.Skipped += uint64(skipped)
					result.frames.SkipReason = "latency_budget_exceeded"
					s.frames = result.frames
					fmt.Fprintf(s.output, "Skipped %d synthetic frame(s): reason=latency_budget_exceeded lateness=%s budget=%s\n", skipped, elapsed-oldest, schedule.budget)
					// Empty samples advance RTP time without emitting packets or sequence gaps.
					if err := s.track.local.WriteSample(media.Sample{Duration: time.Duration(skipped) * config.sampleInterval}); err != nil {
						return result, fmt.Errorf("advance skipped frame time: %w", err)
					}
				}
				if !ready {
					continue
				}
			}
			sample, err := source.ReadSample(elapsed)
			if errors.Is(err, io.EOF) {
				break sendLoop
			}
			if err != nil {
				return result, fmt.Errorf("read media source: %w", err)
			}
			result.frames.Generated++
			s.frames = result.frames
			payload := sample.Data
			if s.controller == nil && config.payloadStepBytes > 0 && len(payload) != result.finalSampleBytes {
				fmt.Fprintf(s.output, "Peer A increased video payload to %d bytes per sample\n", len(payload))
			}
			if err := s.track.local.WriteSample(sample); err != nil {
				return result, fmt.Errorf("Peer A write %s sample: %w", config.kind, err)
			}
			result.samples++
			result.frames.Sent++
			s.frames = result.frames
			result.payloadBytes += uint64(len(payload))
			result.finalSampleBytes = len(payload)
		case <-metricsTicks:
			if err := s.sample("send"); err != nil {
				return result, err
			}
		case <-finished.C:
			break sendLoop
		}
	}
	result.duration = time.Since(startedAt)
	return result, s.sample("send")
}
