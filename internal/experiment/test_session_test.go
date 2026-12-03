package experiment

import (
	"io"
	"testing"

	"github.com/pion/ice/v4"
	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/logging"
	"github.com/pion/transport/v4/vnet"
	"github.com/pion/webrtc/v4"

	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
)

type testVideoSession struct {
	peers      *peerPair
	controller cc.BandwidthEstimator
	observer   *metrics.Observer
	track      *mediaTrack
	sampler    *metrics.Sampler
}

func openTestVideo(t *testing.T, config Config, filter vnet.ChunkFilter, mediaOptions ...mediaConfig) *testVideoSession {
	t.Helper()
	senderSettings, receiverSettings := virtualSettingsWithFilter(t, filter)
	peers, controller, observer, err := newVideoPeerPairWithSettings(config, senderSettings, receiverSettings, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(peers.close)
	trackConfig := mediaConfig{kind: "video", codec: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8, ClockRate: 90000}}
	if len(mediaOptions) > 0 {
		trackConfig = mediaOptions[0]
	}
	track, err := attachMediaTrack(peers, trackConfig, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if err := peers.negotiate(); err != nil {
		t.Fatal(err)
	}
	if err := peers.waitUntilConnected(); err != nil {
		t.Fatal(err)
	}
	sampler, err := metrics.NewSampler(config.Metrics, config.Controller.Mode, controller, observer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sampler.Close() })
	return &testVideoSession{peers: peers, controller: controller, observer: observer, track: track, sampler: sampler}
}

func virtualSettingsWithFilter(t *testing.T, filter vnet.ChunkFilter) (webrtc.SettingEngine, webrtc.SettingEngine) {
	t.Helper()
	router, err := vnet.NewRouter(&vnet.RouterConfig{
		CIDR: "192.0.2.0/24", LoggerFactory: logging.NewDefaultLoggerFactory(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if filter != nil {
		router.AddChunkFilter(filter)
	}
	var settings [2]webrtc.SettingEngine
	for i, ip := range []string{"192.0.2.1", "192.0.2.2"} {
		network, err := vnet.NewNet(&vnet.NetConfig{StaticIPs: []string{ip}})
		if err != nil {
			t.Fatal(err)
		}
		if err := router.AddNet(network); err != nil {
			t.Fatal(err)
		}
		settings[i].SetNet(network)
		settings[i].SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
		settings[i].SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	}
	if err := router.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = router.Stop() })
	return settings[0], settings[1]
}
