package video

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func testMP4(t *testing.T) string {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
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

func TestMP4FramesAndLoop(t *testing.T) {
	path := testMP4(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source, err := Open(Config{Path: path, Bitrate: 500_000, Duration: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = source.Close() })
	directory := source.directory
	width, height := source.Size()
	if width != 160 || height != 90 {
		t.Fatalf("wrong converted dimensions: %dx%d", width, height)
	}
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
	if len(frames) != 12 {
		t.Fatalf("expected 12 encoded frames, got %d", len(frames))
	}
	if frames[0][0]&1 != 0 {
		t.Fatal("file does not begin with a VP8 keyframe")
	}
	source.loop = true
	frame, err := source.Next()
	if err != nil || !bytes.Equal(frame, frames[0]) {
		t.Fatalf("loop did not restart at the first intact frame: %v", err)
	}
	if err := source.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(directory); !os.IsNotExist(err) {
		t.Fatal("temporary conversion files were not removed")
	}
	if _, err := source.Next(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("closed source remained readable: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatal("original MP4 was changed")
	}
}

func TestMP4ConversionError(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	path := filepath.Join(t.TempDir(), "broken.mp4")
	if err := os.WriteFile(path, []byte("not a movie"), 0644); err != nil {
		t.Fatal(err)
	}
	if source, err := Open(Config{Path: path, Bitrate: 500_000, Duration: time.Second}); err == nil {
		_ = source.Close()
		t.Fatal("invalid input was accepted")
	}
}

func TestRecordingDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "received.ivf")
	original := []byte("existing recording")
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}
	if recording, err := NewRecorder(path, 160, 90); err == nil {
		_ = recording.Close()
		t.Fatal("existing recording was overwritten")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatal("existing recording was modified")
	}
}
