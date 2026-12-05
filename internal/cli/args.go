package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/buildingBuild/pion-congestion-experiments/internal/experiment"
)

func parseArgs(arguments []string) (experiment.Mode, experiment.Config, error) {
	if len(arguments) == 0 {
		return "", experiment.Config{}, fmt.Errorf("a transfer mode is required")
	}

	mode, err := parseMode(arguments[0])
	if err != nil {
		return "", experiment.Config{}, err
	}
	config := experiment.DefaultConfig()
	flags := flag.NewFlagSet("pion-congestion-experiments", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.DurationVar(&config.Duration, "duration", config.Duration, "audio/video transmission duration")
	flags.StringVar(&config.Message, "message", config.Message, "text sent by Peer A")
	flags.IntVar(&config.Video.InitialPayloadBytes, "video-start-bytes", config.Video.InitialPayloadBytes, "initial bytes in each video sample")
	flags.IntVar(&config.Video.PayloadStepBytes, "video-step-bytes", config.Video.PayloadStepBytes, "bytes added to each video sample at every step")
	flags.DurationVar(&config.Video.PayloadStepInterval, "video-step-every", config.Video.PayloadStepInterval, "interval between video payload increases")
	flags.StringVar(&config.Controller.Mode, "controller", config.Controller.Mode, "video controller: legacy, fixed, or gcc")
	flags.IntVar(&config.Controller.InitialBitrate, "bitrate", config.Controller.InitialBitrate, "fixed or initial GCC RTP bitrate in bits/s")
	flags.IntVar(&config.Controller.MinBitrate, "min-bitrate", config.Controller.MinBitrate, "minimum controller RTP bitrate in bits/s")
	flags.IntVar(&config.Controller.MaxBitrate, "max-bitrate", config.Controller.MaxBitrate, "maximum controller RTP bitrate in bits/s")
	flags.DurationVar(&config.Metrics.Interval, "metrics-every", config.Metrics.Interval, "video live metrics interval")
	flags.StringVar(&config.Metrics.CSVPath, "csv", "", "write video metrics to a new CSV file (never overwrite)")
	flags.IntVar(&config.Video.NACKRequests, "nack-retries", config.Video.NACKRequests, "maximum NACK requests per missing packet in fixed/gcc video (1..10)")
	flags.StringVar(&config.Video.Source, "video-source", config.Video.Source, "video source: synthetic or file")
	flags.StringVar(&config.Video.InputPath, "video-file", "", "local MP4 input; selects file source unless video-source is explicit")
	flags.BoolVar(&config.Video.Loop, "video-loop", false, "repeat the file until duration ends")
	flags.BoolVar(&config.Video.FrameSkipping, "frame-skipping", false, "skip synthetic video frames that exceed their schedule latency budget (fixed/gcc)")
	flags.DurationVar(&config.Video.FrameLatencyBudget, "frame-latency-budget", config.Video.FrameLatencyBudget, "maximum synthetic frame schedule delay when skipping is enabled")
	flags.StringVar(&config.Video.RecordPath, "record-video", "", "save received file-source video as a new IVF file")

	if err := flags.Parse(arguments[1:]); err != nil {
		return "", experiment.Config{}, err
	}
	config.Controller.Mode = strings.ToLower(strings.TrimSpace(config.Controller.Mode))
	config.Video.Source = strings.ToLower(strings.TrimSpace(config.Video.Source))
	sourceExplicit := false
	flags.Visit(func(f *flag.Flag) {
		if !includesVideo(mode) && (f.Name == "frame-skipping" || f.Name == "frame-latency-budget") {
			err = fmt.Errorf("frame-skipping options require video or all mode")
		}
		if f.Name == "video-source" {
			sourceExplicit = true
		}
	})
	if err != nil {
		return "", experiment.Config{}, err
	}
	if config.Video.InputPath != "" && !sourceExplicit {
		config.Video.Source = experiment.FileVideo
	}
	if !includesVideo(mode) && (config.Controller.Mode != "legacy" || config.Metrics.CSVPath != "" ||
		config.Video.FrameSkipping || config.Video.Source != experiment.SyntheticVideo || config.Video.InputPath != "" || config.Video.RecordPath != "" || config.Video.Loop) {
		return "", experiment.Config{}, fmt.Errorf("controller, video source, and recording options require video or all mode")
	}
	var conflictingFlag string
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "video-start-bytes", "video-step-bytes", "video-step-every":
			if config.Controller.Mode != "legacy" || config.Video.Source == experiment.FileVideo {
				conflictingFlag = f.Name
			}
		}
	})
	if conflictingFlag != "" {
		return "", experiment.Config{}, fmt.Errorf("-%s requires the synthetic source with the legacy controller", conflictingFlag)
	}

	if remaining := flags.Args(); len(remaining) > 0 {
		config.Message = strings.Join(remaining, " ")
	}

	if err := config.Validate(); err != nil {
		return "", experiment.Config{}, err
	}

	return mode, config, nil
}

func parseMode(value string) (experiment.Mode, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "text":
		return experiment.Text, nil
	case "2", "audio":
		return experiment.Audio, nil
	case "3", "video":
		return experiment.Video, nil
	case "4", "all":
		return experiment.All, nil
	default:
		return "", fmt.Errorf("unknown option %q; choose text, audio, video, or all", value)
	}
}

func includesText(mode experiment.Mode) bool {
	return mode == experiment.Text || mode == experiment.All
}
func includesVideo(mode experiment.Mode) bool {
	return mode == experiment.Video || mode == experiment.All
}
