package metrics

import (
	"github.com/pion/webrtc/v4"
	"testing"
)

func TestRTTRequiresMeasurementAndLabelsSource(t *testing.T) {
	report := webrtc.StatsReport{
		"transport": webrtc.TransportStats{SelectedCandidatePairID: "selected"},
		"selected":  webrtc.ICECandidatePairStats{CurrentRoundTripTime: .025},
		"unused":    webrtc.ICECandidatePairStats{CurrentRoundTripTime: .8, ResponsesReceived: 1},
	}
	if value, _ := collectRTT(report); value != nil {
		t.Fatal("reported an unmeasured or unselected candidate RTT")
	}
	report["selected"] = webrtc.ICECandidatePairStats{CurrentRoundTripTime: .025, ResponsesReceived: 1}
	if value, source := collectRTT(report); value == nil || *value != 25 || source != "ice" {
		t.Fatalf("ICE fallback: %v, %q", value, source)
	}
	report["remote"] = webrtc.RemoteInboundRTPStreamStats{Kind: "video", RoundTripTime: .03, RoundTripTimeMeasurements: 1}
	if value, source := collectRTT(report); value == nil || *value != 30 || source != "rtcp" {
		t.Fatalf("RTCP preference: %v, %q", value, source)
	}
}
