package experiment

import (
	"fmt"
	"io"
	"time"

	"github.com/pion/webrtc/v4"

	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
)

func printTextMetrics(
	output io.Writer,
	peers *peerPair,
	peerADataChannel *webrtc.DataChannel,
	peerBDataChannel *webrtc.DataChannel,
	roundTripTime time.Duration,
) {
	peerAStats, peerAStatsFound := peers.sender.GetStats().GetDataChannelStats(peerADataChannel)
	peerBStats, peerBStatsFound := peers.receiver.GetStats().GetDataChannelStats(peerBDataChannel)

	fmt.Fprintln(output, "\nText metrics")
	fmt.Fprintln(output, "  Round-trip time:", roundTripTime.Round(time.Microsecond))

	if peerAStatsFound {
		fmt.Fprintf(output,
			"  Peer A: sent %d message(s) / %s; received %d message(s) / %s\n",
			peerAStats.MessagesSent,
			formatBytes(peerAStats.BytesSent),
			peerAStats.MessagesReceived,
			formatBytes(peerAStats.BytesReceived),
		)
	}
	if peerBStatsFound {
		fmt.Fprintf(output,
			"  Peer B: received %d message(s) / %s; sent %d message(s) / %s\n",
			peerBStats.MessagesReceived,
			formatBytes(peerBStats.BytesReceived),
			peerBStats.MessagesSent,
			formatBytes(peerBStats.BytesSent),
		)
	}
}

func printMediaMetrics(
	output io.Writer,
	peers *peerPair,
	config mediaConfig,
	result sendResult,
	readCounters *receiveCounters,
	transportBytesBefore uint64,
) {
	transport := metrics.ReadRTP(peers.receiver, config.kind)
	transportBytesAfter := metrics.TransportBytesSent(peers.sender)
	transportBytesSent := transportBytesAfter - transportBytesBefore

	fmt.Fprintf(output, "\n%s metrics\n", config.name)
	fmt.Fprintf(output, "  Codec: %s\n", config.codec.MimeType)
	fmt.Fprintf(output, "  Duration: %s\n", result.duration.Round(time.Millisecond))
	fmt.Fprintf(output, "  Samples written by Peer A: %d / %s\n", result.samples, formatBytes(result.payloadBytes))
	if config.kind == "video" {
		fmt.Fprintf(output, "  Frames: generated=%d sent=%d skipped=%d skip_reason=%s (sent means submitted to Pion)\n", result.frames.Generated, result.frames.Sent, result.frames.Skipped, result.frames.SkipReason)
		if config.videoOptions != nil && config.videoOptions.Video.Source == FileVideo {
			fmt.Fprintln(output, "  Video payload: intact VP8 frames converted from MP4")
			if path := config.videoOptions.Video.RecordPath; path != "" {
				fmt.Fprintf(output, "  Received recording: %s\n", path)
			}
		} else if config.videoOptions != nil && config.videoOptions.Controller.Mode != "legacy" {
			fmt.Fprintf(output, "  Video payload: rate controlled synthetic samples; final size %d B\n", result.finalSampleBytes)
		} else if config.payloadStepBytes == 0 {
			fmt.Fprintf(output, "  Video payload per sample: %d B (fixed)\n", config.payloadBytes)
		} else {
			fmt.Fprintf(output,
				"  Video payload per sample: %d B initially -> %d B finally (+%d B every %s)\n",
				config.payloadBytes,
				result.finalSampleBytes,
				config.payloadStepBytes,
				config.payloadStepInterval,
			)
		}
	}
	fmt.Fprintf(output,
		"  Peer A WebRTC transport sent: %s\n",
		formatBytes(transportBytesSent),
	)
	fmt.Fprintf(output,
		"  RTP received: %d packet(s) / %s total (includes %s headers)\n",
		transport.Packets,
		formatBytes(transport.Bytes),
		formatBytes(transport.HeaderBytes),
	)
	fmt.Fprintf(output,
		"  Receiver read loop: %d packet(s) / %s payload\n",
		readCounters.packets.Load(),
		formatBytes(readCounters.bytes.Load()),
	)
	fmt.Fprintf(output, "  Packets lost: %d\n", transport.LostPackets)
	fmt.Fprintf(output, "  Jitter: %.3f ms\n", transport.JitterSeconds*1000)
	fmt.Fprintf(output, "  Average received bitrate: %s\n", formatBitrate(transport.Bytes, result.duration))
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
