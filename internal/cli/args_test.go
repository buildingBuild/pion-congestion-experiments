package cli

import (
	"testing"
	"time"
)

func TestCommandLineCompatibility(t *testing.T) {
	_, config, err := parseArgs([]string{"text", "hello", "from", "A"})
	if err != nil || config.Message != "hello from A" || config.Controller.Mode != "legacy" {
		t.Fatalf("text compatibility: %+v, %v", config, err)
	}
	_, config, err = parseArgs([]string{"video", "-duration", "3s", "-video-start-bytes", "3000", "-video-step-bytes", "500"})
	if err != nil || config.Duration != 3*time.Second || config.Video.InitialPayloadBytes != 3000 || config.Video.PayloadStepBytes != 500 {
		t.Fatalf("legacy video compatibility: %+v, %v", config, err)
	}
	_, config, err = parseArgs([]string{"video", "-controller", "GCC", "-bitrate", "600000", "-metrics-every", "250ms"})
	if err != nil || config.Controller.Mode != "gcc" || config.Controller.InitialBitrate != 600000 || config.Metrics.Interval != 250*time.Millisecond {
		t.Fatalf("GCC config: %+v, %v", config, err)
	}
}

func TestRejectInvalidControllerConfiguration(t *testing.T) {
	cases := [][]string{
		{"video", "-controller", "syntra"},
		{"video", "-controller", "gcc", "-video-step-bytes", "100"},
		{"video", "-controller", "fixed", "-bitrate", "0"},
		{"video", "-min-bitrate", "2000000"},
		{"video", "-max-bitrate", "100000001"},
		{"video", "-metrics-every", "0s"},
		{"audio", "-controller", "gcc"},
		{"text", "-csv", "ignored.csv"},
		{"video", "-nack-retries", "0"},
		{"video", "-nack-retries", "11"},
		{"video", "-video-source", "file"},
		{"video", "-video-source", "unknown"},
		{"video", "-video-file", "clip.mp4", "-video-step-bytes", "100"},
		{"video", "-video-file", "clip.mp4", "-video-source", "synthetic"},
		{"audio", "-video-file", "clip.mp4"},
		{"video", "-video-file", "clip.mp4", "-record-video", "output.mp4"},
		{"video", "-video-loop"},
	}
	for _, args := range cases {
		t.Run(args[len(args)-1], func(t *testing.T) {
			if _, _, err := parseArgs(args); err == nil {
				t.Fatalf("accepted invalid arguments %v", args)
			}
		})
	}
}

func TestFileSourceArguments(t *testing.T) {
	_, config, err := parseArgs([]string{"video", "-video-file", "/some path/clip.mp4", "-controller", "gcc", "-video-loop", "-record-video", "received.ivf"})
	if err != nil {
		t.Fatal(err)
	}
	if config.Video.Source != "file" || config.Video.InputPath != "/some path/clip.mp4" || !config.Video.Loop || config.Video.RecordPath != "received.ivf" {
		t.Fatalf("file options were not parsed: %+v", config.Video)
	}
}

func TestFrameSkippingArguments(t *testing.T) {
	for _, controller := range []string{"fixed", "gcc"} {
		_, config, err := parseArgs([]string{"video", "-controller", controller, "-frame-skipping", "-frame-latency-budget", "75ms"})
		if err != nil || !config.Video.FrameSkipping || config.Video.FrameLatencyBudget != 75*time.Millisecond {
			t.Fatalf("frame skipping: %+v %v", config, err)
		}
	}
	_, config, err := parseArgs([]string{"video"})
	if err != nil || config.Video.FrameSkipping {
		t.Fatal("frame skipping should default to disabled")
	}
	for _, args := range [][]string{
		{"video", "-frame-skipping"},
		{"video", "-controller", "gcc", "-video-file", "clip.mp4", "-frame-skipping"},
		{"video", "-controller", "fixed", "-frame-latency-budget", "0s"},
		{"video", "-controller", "fixed", "-frame-latency-budget", "-1ms"},
		{"audio", "-frame-skipping"},
		{"text", "-frame-latency-budget", "10ms"},
	} {
		if _, _, err := parseArgs(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
