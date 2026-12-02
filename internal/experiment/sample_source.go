package experiment

import (
	"time"

	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/webrtc/v4/pkg/media"
)

type mediaSource interface {
	ReadSample(elapsed time.Duration) (media.Sample, error)
}

type syntheticSource struct {
	config     mediaConfig
	controller cc.BandwidthEstimator
	payload    []byte
	sample     int
}

func newSyntheticSource(config mediaConfig, controller cc.BandwidthEstimator) *syntheticSource {
	return &syntheticSource{config: config, controller: controller}
}

func (s *syntheticSource) ReadSample(elapsed time.Duration) (media.Sample, error) {
	payload := s.next(s.sample, elapsed)
	s.sample++
	return media.Sample{Data: payload, Duration: s.config.sampleInterval}, nil
}

func (s *syntheticSource) next(sample int, elapsed time.Duration) []byte {
	size := s.config.payloadBytes
	if s.controller != nil {
		size = videoPayloadBytes(s.controller.GetTargetBitrate(), s.config.sampleInterval)
	} else if s.config.payloadStepBytes > 0 {
		size += int(elapsed/s.config.payloadStepInterval) * s.config.payloadStepBytes
	}
	if len(s.payload) != size {
		s.payload = make([]byte, size)
	}
	fillSample(s.payload, sample, s.config.kind)
	return s.payload
}

// Reserve 10% of the RTP target for packetization overhead.
func videoPayloadBytes(bitrate int, sampleInterval time.Duration) int {
	return max(1, int(float64(bitrate)*sampleInterval.Seconds()*0.9/8))
}

func fillSample(payload []byte, sampleNumber int, kind string) {
	for index := range payload {
		if kind == "audio" {
			payload[index] = byte(128 + (index+sampleNumber)%32)
			continue
		}

		payload[index] = byte((index*31 + sampleNumber*17) % 256)
	}
}
