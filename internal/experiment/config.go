package experiment

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/buildingBuild/pion-congestion-experiments/internal/congestion"
	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
)

const defaultMessage = "Hello from Peer A"

const (
	SyntheticVideo = "synthetic"
	FileVideo      = "file"
)

type Mode string

const (
	Text  Mode = "text"
	Audio Mode = "audio"
	Video Mode = "video"
	All   Mode = "all"
)

type Config struct {
	Message    string
	Duration   time.Duration
	Video      VideoConfig
	Controller congestion.Config
	Metrics    metrics.Config
}

type VideoConfig struct {
	Source              string
	InputPath           string
	RecordPath          string
	Loop                bool
	InitialPayloadBytes int
	PayloadStepBytes    int
	PayloadStepInterval time.Duration
	NACKRequests        int
	FrameSkipping       bool
	FrameLatencyBudget  time.Duration
}

func DefaultConfig() Config {
	return Config{
		Message:  defaultMessage,
		Duration: 2 * time.Second,
		Video: VideoConfig{
			Source:              SyntheticVideo,
			InitialPayloadBytes: 4000,
			PayloadStepBytes:    1000,
			PayloadStepInterval: time.Second,
			NACKRequests:        2,
			FrameLatencyBudget:  100 * time.Millisecond,
		},
		Controller: congestion.Config{
			Mode:           congestion.Legacy,
			InitialBitrate: 1_000_000,
			MinBitrate:     100_000,
			MaxBitrate:     5_000_000,
		},
		Metrics: metrics.Config{Interval: 500 * time.Millisecond},
	}
}

func (c Config) Validate() error {
	if c.Video.FrameLatencyBudget <= 0 {
		return fmt.Errorf("frame-latency-budget must be greater than zero")
	}
	if c.Video.FrameSkipping && (c.Video.Source != SyntheticVideo || c.Controller.Mode == congestion.Legacy) {
		return fmt.Errorf("frame-skipping requires synthetic video with fixed or gcc control")
	}
	switch c.Video.Source {
	case SyntheticVideo:
		if c.Video.InputPath != "" || c.Video.Loop || c.Video.RecordPath != "" {
			return fmt.Errorf("video-file, video-loop, and record-video require the file video source")
		}
	case FileVideo:
		if c.Video.InputPath == "" {
			return fmt.Errorf("the file video source requires video-file")
		}
		if !strings.EqualFold(filepath.Ext(c.Video.InputPath), ".mp4") {
			return fmt.Errorf("video-file must be an .mp4 file")
		}
		if c.Video.RecordPath != "" && !strings.EqualFold(filepath.Ext(c.Video.RecordPath), ".ivf") {
			return fmt.Errorf("record-video must use an .ivf extension")
		}
	default:
		return fmt.Errorf("unknown video source %q; choose synthetic or file", c.Video.Source)
	}
	if err := c.Controller.Validate(); err != nil {
		return err
	}
	if c.Controller.Mode != congestion.Legacy && c.Controller.MinBitrate < 100_000 {
		return fmt.Errorf("paced video requires min-bitrate >= 100000 bits/s to cover RTP overhead at 30 fps")
	}
	if c.Duration <= 0 {
		return fmt.Errorf("duration must be greater than zero")
	}
	if c.Metrics.Interval < 10*time.Millisecond {
		return fmt.Errorf("metrics-every must be at least 10ms")
	}
	if c.Video.NACKRequests < 1 || c.Video.NACKRequests > 10 {
		return fmt.Errorf("nack-retries must be between 1 and 10")
	}
	if c.Video.InitialPayloadBytes <= 0 {
		return fmt.Errorf("video-start-bytes must be greater than zero")
	}
	if c.Video.PayloadStepBytes < 0 {
		return fmt.Errorf("video-step-bytes cannot be negative")
	}
	if c.Video.PayloadStepBytes > 0 && c.Video.PayloadStepInterval <= 0 {
		return fmt.Errorf("video-step-every must be greater than zero when video-step-bytes is enabled")
	}
	return nil
}
