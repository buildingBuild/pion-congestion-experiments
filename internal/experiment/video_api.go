package experiment

import (
	"io"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/interceptor/pkg/nack"
	"github.com/pion/webrtc/v4"

	"github.com/buildingBuild/pion-congestion-experiments/internal/congestion"
	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
)

func newVideoPeerPair(config Config, output io.Writer) (*peerPair, cc.BandwidthEstimator, *metrics.Observer, error) {
	return newVideoPeerPairWithSettings(config, localSettingEngine(), localSettingEngine(), output)
}

func newVideoPeerPairWithSettings(config Config, senderSettings, receiverSettings webrtc.SettingEngine, output io.Writer) (*peerPair, cc.BandwidthEstimator, *metrics.Observer, error) {
	mediaEngine := &webrtc.MediaEngine{}
	if err := mediaEngine.RegisterDefaultCodecs(); err != nil {
		return nil, nil, nil, err
	}
	registry := &interceptor.Registry{}
	observer := &metrics.Observer{}
	// Registered first to measure writes after pacing.
	registry.Add(observer)
	var estimator cc.BandwidthEstimator
	if config.Controller.Mode != "legacy" {
		factory, err := cc.NewInterceptor(func() (cc.BandwidthEstimator, error) {
			return congestion.New(config.Controller)
		})
		if err != nil {
			return nil, nil, nil, err
		}
		factory.OnNewPeerConnection(func(_ string, controller cc.BandwidthEstimator) { estimator = controller })
		registry.Add(factory)
		if err := webrtc.ConfigureTWCCHeaderExtensionSender(mediaEngine, registry); err != nil {
			return nil, nil, nil, err
		}
	}
	if err := webrtc.RegisterDefaultInterceptors(mediaEngine, registry); err != nil {
		return nil, nil, nil, err
	}
	senderAPI := webrtc.NewAPI(webrtc.WithSettingEngine(senderSettings),
		webrtc.WithMediaEngine(mediaEngine), webrtc.WithInterceptorRegistry(registry))
	receiverAPI := webrtc.NewAPI(webrtc.WithSettingEngine(receiverSettings))
	if config.Controller.Mode != "legacy" {
		receiverEngine := &webrtc.MediaEngine{}
		if err := receiverEngine.RegisterDefaultCodecs(); err != nil {
			return nil, nil, nil, err
		}
		receiverRegistry := &interceptor.Registry{}
		if err := webrtc.RegisterDefaultInterceptorsWithOptions(receiverEngine, receiverRegistry,
			webrtc.WithNackGeneratorOptions(nack.GeneratorMaxNacksPerPacket(uint16(config.Video.NACKRequests)))); err != nil {
			return nil, nil, nil, err
		}
		receiverAPI = webrtc.NewAPI(webrtc.WithSettingEngine(receiverSettings), webrtc.WithMediaEngine(receiverEngine),
			webrtc.WithInterceptorRegistry(receiverRegistry))
	}
	peers, err := createPeerPair(senderAPI, receiverAPI, output)
	return peers, estimator, observer, err
}
