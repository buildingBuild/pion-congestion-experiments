package video

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Path     string
	Bitrate  int
	Duration time.Duration
	Loop     bool
}

func Open(config Config) (*Source, error) {
	if config.Duration <= 0 || config.Bitrate <= 0 {
		return nil, fmt.Errorf("video duration and encoding bitrate must be positive")
	}
	path, err := filepath.Abs(config.Path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("open input video: %w", err)
	}
	if !info.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".mp4") {
		return nil, fmt.Errorf("input video must be a regular .mp4 file")
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("MP4 playback requires ffmpeg on PATH: %w", err)
	}
	directory, err := os.MkdirTemp("", "pion-video-")
	if err != nil {
		return nil, err
	}
	output := filepath.Join(directory, "video.ivf")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, ffmpeg,
		"-nostdin", "-hide_banner", "-loglevel", "error",
		"-protocol_whitelist", "file,pipe", "-i", path,
		"-map", "0:v:0", "-an", "-sn", "-dn",
		"-t", strconv.FormatFloat(config.Duration.Seconds(), 'f', 6, 64),
		"-vf", "fps=30,scale=trunc(iw/2)*2:trunc(ih/2)*2,format=yuv420p",
		"-c:v", "libvpx", "-deadline", "realtime", "-cpu-used", "4", "-threads", "2",
		"-b:v", strconv.Itoa(config.Bitrate), "-g", "30", "-auto-alt-ref", "0",
		"-f", "ivf", output,
	)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		_ = os.RemoveAll(directory)
		if ctx.Err() != nil {
			return nil, fmt.Errorf("video conversion timed out: %w", ctx.Err())
		}
		return nil, fmt.Errorf("convert MP4 to VP8: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	source, err := openIVF(output, config.Loop)
	if err != nil {
		_ = os.RemoveAll(directory)
		return nil, err
	}
	source.directory = directory
	return source, nil
}
