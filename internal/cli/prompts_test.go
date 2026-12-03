package cli

import (
	"bufio"
	"io"
	"strings"
	"testing"

	"github.com/buildingBuild/pion-congestion-experiments/internal/experiment"
)

func TestChooseFileFromMenu(t *testing.T) {
	config := experiment.DefaultConfig()
	input := "4s\n2\n\"/some path/movie.mp4\"\nreceived.ivf\ny\n"
	if err := promptMediaConfig(bufio.NewScanner(strings.NewReader(input)), io.Discard, experiment.Video, &config); err != nil {
		t.Fatal(err)
	}
	if config.Video.Source != experiment.FileVideo || config.Video.InputPath != "/some path/movie.mp4" || !config.Video.Loop {
		t.Fatalf("menu did not select MP4 input: %+v", config.Video)
	}
}
