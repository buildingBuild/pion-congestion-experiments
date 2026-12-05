package experiment

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/pion/webrtc/v4/pkg/media/ivfreader"

	"github.com/buildingBuild/pion-congestion-experiments/internal/video"
)

func TestVideoFileDelivery(t *testing.T) {
	input := testVideoPath(t)
	original, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"fixed", "gcc"} {
		t.Run(mode, func(t *testing.T) {
			directory := fileVideoResults(t, mode)
			config := DefaultConfig()
			config.Duration = 8 * time.Second
			config.Controller.Mode, config.Controller.InitialBitrate = mode, 2_000_000
			config.Video.Source, config.Video.InputPath = FileVideo, input
			config.Video.RecordPath = filepath.Join(directory, "received.ivf")
			config.Metrics.CSVPath = filepath.Join(directory, "metrics.csv")
			prepared, err := prepareVideo(config, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = prepared.close() })
			expected := convertedFrames(t, prepared.input)
			width, height := prepared.input.Size()
			testSession := openTestVideo(t, config, nil, prepared.config)
			session := &mediaSession{
				peers: testSession.peers, track: testSession.track, controller: testSession.controller,
				sampler: testSession.sampler, output: io.Discard,
			}
			result, err := session.send(prepared.config)
			if err != nil {
				t.Fatal(err)
			}
			time.Sleep(200 * time.Millisecond)
			if err := session.sample("drain"); err != nil {
				t.Fatal(err)
			}
			session.peers.close()
			if err := prepared.recorder.Close(); err != nil {
				t.Fatal(err)
			}
			if err := session.sampler.Close(); err != nil {
				t.Fatal(err)
			}
			received := recordedFrames(t, config.Video.RecordPath)
			if result.samples == 0 || len(received) != result.samples || len(received) > len(expected) {
				t.Fatalf("incomplete frame delivery: source=%d sent=%d recorded=%d", len(expected), result.samples, len(received))
			}
			for index, frame := range received {
				if !bytes.Equal(frame, expected[index]) {
					t.Fatalf("encoded frame %d changed during transport", index)
				}
			}
			preview := filepath.Join(directory, "received.mp4")
			decodeRecording(t, config.Video.RecordPath, preview)
			after, err := os.ReadFile(input)
			if err != nil || !bytes.Equal(original, after) {
				t.Fatal("original MP4 was modified")
			}
			hash := sha256.Sum256(original)
			sent, err := testSession.observer.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			manifest, err := json.MarshalIndent(map[string]any{
				"input": filepath.Base(input), "input_sha256": hex.EncodeToString(hash[:]),
				"network": "pion-vnet in-memory", "controller": mode,
				"source_frames": len(expected), "sent_frames": result.samples, "received_frames": len(received),
				"encoded_frames_match": true, "ffmpeg_decode_passed": true,
				"width": width, "height": height, "rtp_packets_sent": sent.Packets,
				"twcc_reports": testSession.observer.FeedbackReports(), "elapsed_ms": result.duration.Milliseconds(),
			}, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, "run.json"), append(manifest, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s MP4 delivery: %d/%d intact frames, %dx%d, %d RTP packets, %d TWCC reports; decoded recording: %s",
				mode, len(received), len(expected), width, height, sent.Packets, testSession.observer.FeedbackReports(), preview)
		})
	}
}

func testVideoPath(t *testing.T) string {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	if path := os.Getenv("PION_TEST_VIDEO"); path != "" {
		return path
	}
	path := filepath.Join(t.TempDir(), "test video.mp4")
	command := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=160x90:rate=30", "-t", "0.4",
		"-c:v", "mpeg4", "-threads", "1", path)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create MP4 fixture: %v: %s", err, output)
	}
	return path
}

func convertedFrames(t *testing.T, source *video.Source) [][]byte {
	t.Helper()
	var frames [][]byte
	for {
		frame, err := source.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		frames = append(frames, frame)
	}
	if err := source.Rewind(); err != nil {
		t.Fatal(err)
	}
	return frames
}

func recordedFrames(t *testing.T, path string) [][]byte {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, _, err := ivfreader.NewWith(file)
	if err != nil {
		t.Fatal(err)
	}
	var frames [][]byte
	for {
		frame, _, err := reader.ParseNextFrame()
		if errors.Is(err, io.EOF) {
			return frames
		}
		if err != nil {
			t.Fatal(err)
		}
		frames = append(frames, frame)
	}
}

func decodeRecording(t *testing.T, input, output string) {
	t.Helper()
	command := exec.Command("ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-xerror", "-n",
		"-i", input, "-an", "-c:v", "libx264", "-threads", "2", "-pix_fmt", "yuv420p", "-movflags", "+faststart", output)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("decode received video: %v: %s", err, output)
	}
}

func fileVideoResults(t *testing.T, controller string) string {
	t.Helper()
	base := os.Getenv("PION_VIDEO_RESULTS_DIR")
	if base == "" {
		return t.TempDir()
	}
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(base, controller+"-")
	if err != nil {
		t.Fatal(err)
	}
	return directory
}
