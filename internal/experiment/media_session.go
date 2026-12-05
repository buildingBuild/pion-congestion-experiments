package experiment

import (
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/webrtc/v4"

	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
	"github.com/buildingBuild/pion-congestion-experiments/internal/video"
)

type mediaSession struct {
	peers      *peerPair
	track      *mediaTrack
	controller cc.BandwidthEstimator
	sampler    *metrics.Sampler
	output     io.Writer
	frames     metrics.FrameStats
}

func newMediaSession(config mediaConfig, output io.Writer) (*mediaSession, error) {
	session := &mediaSession{output: output}
	var observer *metrics.Observer
	var err error
	if config.videoOptions != nil {
		session.peers, session.controller, observer, err = newVideoPeerPair(*config.videoOptions, output)
	} else {
		session.peers, err = newPeerPair(output)
	}
	if err != nil {
		return nil, err
	}
	if config.videoOptions != nil {
		config := config.videoOptions
		session.sampler, err = metrics.NewSampler(config.Metrics, config.Controller.Mode, session.controller, observer)
		if err != nil {
			_ = session.close()
			return nil, err
		}
		fmt.Fprintf(output, "Video controller: %s\n", config.Controller.Mode)
	}
	session.track, err = attachMediaTrack(session.peers, config, output)
	if err == nil {
		err = session.peers.negotiate()
	}
	if err == nil {
		err = session.peers.waitUntilConnected()
	}
	if err != nil {
		_ = session.close()
		return nil, err
	}
	return session, nil
}

func (s *mediaSession) sample(phase string) error {
	if s.track != nil && s.track.recorder != nil {
		if err := s.track.recorder.Err(); err != nil {
			return fmt.Errorf("record received video: %w", err)
		}
	}
	if s.sampler == nil {
		return nil
	}
	s.sampler.SetFrameStats(s.frames)
	return s.sampler.Sample(s.peers.sender, s.peers.receiver, phase)
}

func (s *mediaSession) close() error {
	var err error
	if s.sampler != nil {
		err = s.sampler.Close()
	}
	s.peers.close()
	return err
}

type receiveCounters struct {
	packets atomic.Uint64
	bytes   atomic.Uint64
}

type mediaTrack struct {
	local       *webrtc.TrackLocalStaticSample
	received    receiveCounters
	firstPacket chan struct{}
	recorder    *video.Recorder
}

func attachMediaTrack(peers *peerPair, config mediaConfig, output io.Writer) (*mediaTrack, error) {
	local, err := webrtc.NewTrackLocalStaticSample(config.codec, config.kind+"-track", "syntra-stream")
	if err != nil {
		return nil, fmt.Errorf("create %s track: %w", config.kind, err)
	}
	sender, err := peers.sender.AddTrack(local)
	if err != nil {
		return nil, fmt.Errorf("Peer A add %s track: %w", config.kind, err)
	}
	go drainRTCP(sender)
	track := &mediaTrack{local: local, firstPacket: make(chan struct{}, 1), recorder: config.recorder}
	peers.receiver.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		fmt.Fprintf(output, "Peer B received %s track using %s\n", remote.Kind(), remote.Codec().MimeType)
		go readMediaPackets(remote, &track.received, track.firstPacket, track.recorder)
	})
	return track, nil
}

func (t *mediaTrack) waitForPacket(kind string) error {
	select {
	case <-t.firstPacket:
		return nil
	case <-time.After(connectionTimeout):
		return fmt.Errorf("Peer B did not receive the %s track", kind)
	}
}

func drainRTCP(sender *webrtc.RTPSender) {
	buffer := make([]byte, 1500)
	for {
		if _, _, err := sender.Read(buffer); err != nil {
			return
		}
	}
}

func readMediaPackets(track *webrtc.TrackRemote, counters *receiveCounters, firstPacket chan<- struct{}, recorder *video.Recorder) {
	for {
		packet, _, err := track.ReadRTP()
		if err != nil {
			return
		}
		counters.packets.Add(1)
		counters.bytes.Add(uint64(len(packet.Payload)))
		if recorder != nil {
			if err := recorder.WriteRTP(packet); err != nil {
				return
			}
		}
		select {
		case firstPacket <- struct{}{}:
		default:
		}
	}
}
