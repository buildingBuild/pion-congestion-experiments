package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

const mediaExperimentDuration = 2 * time.Second

type mediaExperimentConfig struct {
	name           string
	kind           string
	codec          webrtc.RTPCodecCapability
	sampleDuration time.Duration
	payloadBytes   int
}

type mediaReadCounters struct {
	packets atomic.Uint64
	bytes   atomic.Uint64
}

func runAudioExperiment() error {
	return runMediaExperiment(mediaExperimentConfig{
		name: "Audio",
		kind: "audio",
		codec: webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypePCMU,
			ClockRate: 8000,
			Channels:  1,
		},
		sampleDuration: 20 * time.Millisecond,
		payloadBytes:   160,
	})
}

func runVideoExperiment() error {
	return runMediaExperiment(mediaExperimentConfig{
		name: "Video",
		kind: "video",
		codec: webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeVP8,
			ClockRate: 90000,
		},
		sampleDuration: time.Second / 30,
		payloadBytes:   4000,
	})
}

func runMediaExperiment(config mediaExperimentConfig) error {
	fmt.Printf("\n=== %s transfer: Peer A -> Peer B ===\n", config.name)

	peers, err := newPeerPair()
	if err != nil {
		return err
	}
	defer peers.close()

	localTrack, err := webrtc.NewTrackLocalStaticSample(
		config.codec,
		config.kind+"-track",
		"syntra-stream",
	)
	if err != nil {
		return fmt.Errorf("create %s track: %w", config.kind, err)
	}

	sender, err := peers.peerA.AddTrack(localTrack)
	if err != nil {
		return fmt.Errorf("Peer A add %s track: %w", config.kind, err)
	}
	go drainRTCP(sender)

	firstPacketReceived := make(chan struct{}, 1)
	var readCounters mediaReadCounters

	peers.peerB.OnTrack(func(
		remoteTrack *webrtc.TrackRemote,
		_ *webrtc.RTPReceiver,
	) {
		fmt.Printf(
			"Peer B received %s track using %s\n",
			remoteTrack.Kind(),
			remoteTrack.Codec().MimeType,
		)

		go readMediaPackets(remoteTrack, &readCounters, firstPacketReceived)
	})

	if err := peers.negotiate(); err != nil {
		return err
	}
	if err := peers.waitUntilConnected(); err != nil {
		return err
	}

	peerATransportBefore := collectTransportSnapshot(peers.peerA)
	sampleCount := int(mediaExperimentDuration / config.sampleDuration)
	payload := make([]byte, config.payloadBytes)
	startedAt := time.Now()
	ticker := time.NewTicker(config.sampleDuration)

	for sampleNumber := 0; sampleNumber < sampleCount; sampleNumber++ {
		<-ticker.C
		fillPayload(payload, sampleNumber, config.kind)

		if err := localTrack.WriteSample(media.Sample{
			Data:     payload,
			Duration: config.sampleDuration,
		}); err != nil {
			ticker.Stop()
			return fmt.Errorf("Peer A write %s sample: %w", config.kind, err)
		}
	}
	ticker.Stop()
	transferDuration := time.Since(startedAt)

	select {
	case <-firstPacketReceived:
	case <-time.After(connectionTimeout):
		return fmt.Errorf("Peer B did not receive the %s track", config.kind)
	}

	time.Sleep(200 * time.Millisecond)
	printMediaMetrics(
		peers,
		config,
		sampleCount,
		uint64(sampleCount*config.payloadBytes),
		transferDuration,
		&readCounters,
		peerATransportBefore,
	)

	return nil
}

func drainRTCP(sender *webrtc.RTPSender) {
	buffer := make([]byte, 1500)
	for {
		if _, _, err := sender.Read(buffer); err != nil {
			return
		}
	}
}

func readMediaPackets(
	remoteTrack *webrtc.TrackRemote,
	counters *mediaReadCounters,
	firstPacketReceived chan<- struct{},
) {
	for {
		packet, _, err := remoteTrack.ReadRTP()
		if err != nil {
			return
		}

		counters.packets.Add(1)
		counters.bytes.Add(uint64(len(packet.Payload)))

		select {
		case firstPacketReceived <- struct{}{}:
		default:
		}
	}
}

func fillPayload(payload []byte, sampleNumber int, kind string) {
	for index := range payload {
		if kind == "audio" {
			// PCMU accepts one encoded audio byte per sample.
			payload[index] = byte(128 + (index+sampleNumber)%32)
			continue
		}

		// Deterministic bytes provide repeatable synthetic VP8 transport traffic.
		payload[index] = byte((index*31 + sampleNumber*17) % 256)
	}
}
