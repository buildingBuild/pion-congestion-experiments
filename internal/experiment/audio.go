package experiment

import (
	"io"
	"time"

	"github.com/pion/webrtc/v4"
)

func runAudio(duration time.Duration, output io.Writer) error {
	return runMedia(mediaConfig{
		name: "Audio",
		kind: "audio",
		codec: webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypePCMU,
			ClockRate: 8000,
			Channels:  1,
		},
		sampleInterval: 20 * time.Millisecond,
		duration:       duration,
		payloadBytes:   160,
	}, output)
}
