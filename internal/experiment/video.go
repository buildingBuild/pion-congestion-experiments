package experiment

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"

	"github.com/buildingBuild/pion-congestion-experiments/internal/video"
)

func runVideo(config Config, output io.Writer) (runErr error) {
	prepared, err := prepareVideo(config, output)
	if err != nil {
		return err
	}
	defer func() { runErr = errors.Join(runErr, prepared.close()) }()
	return runMedia(prepared.config, output)
}

type preparedVideo struct {
	config   mediaConfig
	input    *video.Source
	recorder *video.Recorder
}

func prepareVideo(config Config, output io.Writer) (*preparedVideo, error) {
	prepared := &preparedVideo{config: mediaConfig{
		name: "Video",
		kind: "video",
		codec: webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeVP8,
			ClockRate: 90000,
		},
		sampleInterval:      time.Second / 30,
		duration:            config.Duration,
		payloadBytes:        config.Video.InitialPayloadBytes,
		payloadStepBytes:    config.Video.PayloadStepBytes,
		payloadStepInterval: config.Video.PayloadStepInterval,
		videoOptions:        &config,
	}}
	if config.Video.Source == SyntheticVideo {
		return prepared, nil
	}
	encodingBitrate := config.Controller.InitialBitrate * 9 / 10
	fmt.Fprintf(output, "Video source: %s\nEncoding to VP8 at %d bit/s before transmission\n", config.Video.InputPath, encodingBitrate)
	input, err := video.Open(video.Config{
		Path: config.Video.InputPath, Bitrate: encodingBitrate, Duration: config.Duration, Loop: config.Video.Loop,
	})
	if err != nil {
		return nil, err
	}
	prepared.input = input
	prepared.config.source = &fileSamples{input: input}
	prepared.config.payloadStepBytes = 0
	if config.Video.RecordPath != "" {
		width, height := input.Size()
		prepared.recorder, err = video.NewRecorder(config.Video.RecordPath, width, height)
		if err != nil {
			_ = prepared.close()
			return nil, fmt.Errorf("create received video: %w", err)
		}
		prepared.config.recorder = prepared.recorder
	}
	return prepared, nil
}

func (v *preparedVideo) close() error {
	var err error
	if v.recorder != nil {
		err = v.recorder.Close()
	}
	if v.input != nil {
		err = errors.Join(err, v.input.Close())
	}
	return err
}

type fileSamples struct{ input *video.Source }

func (s *fileSamples) ReadSample(_ time.Duration) (media.Sample, error) {
	frame, err := s.input.Next()
	return media.Sample{Data: frame, Duration: time.Second / 30}, err
}
