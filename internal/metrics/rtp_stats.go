package metrics

import "github.com/pion/webrtc/v4"

// Bytes includes RTP headers in the pinned Pion version.
type RTPStats struct {
	Valid                       bool
	Bytes, HeaderBytes, Packets uint64
	LostPackets                 int64
	JitterSeconds               float64
}

func ReadRTP(peer *webrtc.PeerConnection, kind string) RTPStats {
	var stats RTPStats

	for _, report := range peer.GetStats() {
		inbound, ok := report.(webrtc.InboundRTPStreamStats)
		if !ok || inbound.Kind != kind {
			continue
		}

		stats.Bytes += inbound.BytesReceived
		stats.Valid = true
		stats.HeaderBytes += inbound.HeaderBytesReceived
		stats.Packets += uint64(inbound.PacketsReceived)
		stats.LostPackets += int64(inbound.PacketsLost)
		stats.JitterSeconds = inbound.Jitter
	}

	return stats
}

func TransportBytesSent(peer *webrtc.PeerConnection) uint64 {
	var total uint64
	for _, report := range peer.GetStats() {
		if transport, ok := report.(webrtc.TransportStats); ok {
			total += transport.BytesSent
		}
	}
	return total
}
