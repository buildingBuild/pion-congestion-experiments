package metrics

import "github.com/pion/webrtc/v4"

// ICE RTT can be stale; neither ICE nor RTCP RTT measures queue delay.
func collectRTT(report webrtc.StatsReport) (*float64, string) {
	for _, value := range report {
		if remote, ok := value.(webrtc.RemoteInboundRTPStreamStats); ok && remote.Kind == "video" && remote.RoundTripTimeMeasurements > 0 {
			rtt := remote.RoundTripTime * 1000
			return &rtt, "rtcp"
		}
	}
	for _, value := range report {
		transport, ok := value.(webrtc.TransportStats)
		if !ok || transport.SelectedCandidatePairID == "" {
			continue
		}
		if pair, ok := report[transport.SelectedCandidatePairID].(webrtc.ICECandidatePairStats); ok && pair.ResponsesReceived > 0 {
			rtt := pair.CurrentRoundTripTime * 1000
			return &rtt, "ice"
		}
	}
	return nil, ""
}
