package experiment

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/pion/webrtc/v4"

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
			sample, err := source.ReadSample(elapsed)
			if errors.Is(err, io.EOF) {
				break sendLoop
			}
			if err != nil {
				return result, fmt.Errorf("read media source: %w", err)
			}
			payload := sample.Data
			if s.controller == nil && config.payloadStepBytes > 0 && len(payload) != result.finalSampleBytes {
				fmt.Fprintf(s.output, "Peer A increased video payload to %d bytes per sample\n", len(payload))
			}
			if err := s.track.local.WriteSample(sample); err != nil {
				return result, fmt.Errorf("Peer A write %s sample: %w", config.kind, err)
			}
			result.samples++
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
