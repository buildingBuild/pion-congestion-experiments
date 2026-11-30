package congestion

import (
	"fmt"

	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/interceptor/pkg/gcc"

	"github.com/buildingBuild/pion-congestion-experiments/internal/pacing"
)

func New(config Config) (cc.BandwidthEstimator, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	pacer := pacing.New(config.InitialBitrate, config.MinBitrate, config.MaxBitrate)
	if config.Mode == Fixed {
		return &fixedController{pacer: pacer, bitrate: config.InitialBitrate}, nil
	}
	if config.Mode != GCC {
		_ = pacer.Close()
		return nil, fmt.Errorf("controller %q has no paced implementation", config.Mode)
	}
	estimator, err := gcc.NewSendSideBWE(
		gcc.SendSideBWEInitialBitrate(config.InitialBitrate),
		gcc.SendSideBWEMinBitrate(config.MinBitrate),
		gcc.SendSideBWEMaxBitrate(config.MaxBitrate),
		gcc.SendSideBWEPacer(pacer),
	)
	if err != nil {
		_ = pacer.Close()
		return nil, err
	}
	return &gccController{BandwidthEstimator: estimator, minBitrate: config.MinBitrate, maxBitrate: config.MaxBitrate}, nil
}
