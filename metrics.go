package main

import (
	"fmt"
	"time"

	"github.com/pion/webrtc/v4"
)

type mediaTransportMetrics struct {
	receivedBytes       uint64
	receivedHeaderBytes uint64
	receivedPackets     uint64
	lostPackets         int64
	jitter              float64
}

type transportSnapshot struct {
	bytesSent uint64
}

func printTextMetrics(
	peers *peerPair,
	peerADataChannel *webrtc.DataChannel,
	peerBDataChannel *webrtc.DataChannel,
	roundTripTime time.Duration,
) {
	peerAStats, peerAStatsFound := peers.peerA.GetStats().GetDataChannelStats(peerADataChannel)
	peerBStats, peerBStatsFound := peers.peerB.GetStats().GetDataChannelStats(peerBDataChannel)

	fmt.Println("\nText metrics")
	fmt.Println("  Round-trip time:", roundTripTime.Round(time.Microsecond))

	if peerAStatsFound {
		fmt.Printf(
			"  Peer A: sent %d message(s) / %s; received %d message(s) / %s\n",
			peerAStats.MessagesSent,
			formatBytes(peerAStats.BytesSent),
			peerAStats.MessagesReceived,
			formatBytes(peerAStats.BytesReceived),
		)
	}
	if peerBStatsFound {
		fmt.Printf(
			"  Peer B: received %d message(s) / %s; sent %d message(s) / %s\n",
			peerBStats.MessagesReceived,
			formatBytes(peerBStats.BytesReceived),
			peerBStats.MessagesSent,
			formatBytes(peerBStats.BytesSent),
		)
	}
}

func printMediaMetrics(
	peers *peerPair,
	config mediaExperimentConfig,
	sampleCount int,
	applicationBytes uint64,
	finalPayloadBytes int,
	duration time.Duration,
	readCounters *mediaReadCounters,
	peerATransportBefore transportSnapshot,
) {
	transport := collectMediaTransportMetrics(peers, config.kind)
	peerATransportAfter := collectTransportSnapshot(peers.peerA)
	transportBytesSent := peerATransportAfter.bytesSent - peerATransportBefore.bytesSent

	fmt.Printf("\n%s metrics\n", config.name)
	fmt.Printf("  Codec: %s\n", config.codec.MimeType)
	fmt.Printf("  Duration: %s\n", duration.Round(time.Millisecond))
	fmt.Printf("  Samples written by Peer A: %d / %s\n", sampleCount, formatBytes(applicationBytes))
	if config.kind == "video" {
		if config.payloadStepBytes == 0 {
			fmt.Printf("  Video payload per sample: %d B (fixed)\n", config.payloadBytes)
		} else {
			fmt.Printf(
				"  Video payload per sample: %d B initially -> %d B finally (+%d B every %s)\n",
				config.payloadBytes,
				finalPayloadBytes,
				config.payloadStepBytes,
				config.payloadStepInterval,
			)
		}
	}
	fmt.Printf(
		"  Peer A WebRTC transport sent: %s\n",
		formatBytes(transportBytesSent),
	)
	fmt.Printf(
		"  RTP received: %d packet(s) / %s payload / %s headers\n",
		transport.receivedPackets,
		formatBytes(transport.receivedBytes),
		formatBytes(transport.receivedHeaderBytes),
	)
	fmt.Printf(
		"  Receiver read loop: %d packet(s) / %s payload\n",
		readCounters.packets.Load(),
		formatBytes(readCounters.bytes.Load()),
	)
	fmt.Printf("  Packets lost: %d\n", transport.lostPackets)
	fmt.Printf("  Jitter: %.3f ms\n", transport.jitter*1000)
	fmt.Printf("  Average received bitrate: %s\n", formatBitrate(transport.receivedBytes, duration))
}

func collectMediaTransportMetrics(peers *peerPair, kind string) mediaTransportMetrics {
	var metrics mediaTransportMetrics

	for _, report := range peers.peerB.GetStats() {
		inbound, ok := report.(webrtc.InboundRTPStreamStats)
		if !ok || inbound.Kind != kind {
			continue
		}

		metrics.receivedBytes += inbound.BytesReceived
		metrics.receivedHeaderBytes += inbound.HeaderBytesReceived
		metrics.receivedPackets += uint64(inbound.PacketsReceived)
		metrics.lostPackets += int64(inbound.PacketsLost)
		metrics.jitter = inbound.Jitter
	}

	return metrics
}

func collectTransportSnapshot(peer *webrtc.PeerConnection) transportSnapshot {
	var snapshot transportSnapshot

	for _, report := range peer.GetStats() {
		transport, ok := report.(webrtc.TransportStats)
		if !ok {
			continue
		}

		snapshot.bytesSent += transport.BytesSent
	}

	return snapshot
}

func formatBytes(bytes uint64) string {
	const (
		kib = 1024
		mib = 1024 * kib
	)

	switch {
	case bytes >= mib:
		return fmt.Sprintf("%.2f MiB", float64(bytes)/mib)
	case bytes >= kib:
		return fmt.Sprintf("%.2f KiB", float64(bytes)/kib)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func formatBitrate(bytes uint64, duration time.Duration) string {
	if duration <= 0 {
		return "0 bit/s"
	}

	bitsPerSecond := float64(bytes*8) / duration.Seconds()
	switch {
	case bitsPerSecond >= 1_000_000:
		return fmt.Sprintf("%.2f Mbit/s", bitsPerSecond/1_000_000)
	case bitsPerSecond >= 1_000:
		return fmt.Sprintf("%.2f kbit/s", bitsPerSecond/1_000)
	default:
		return fmt.Sprintf("%.0f bit/s", bitsPerSecond)
	}
}
