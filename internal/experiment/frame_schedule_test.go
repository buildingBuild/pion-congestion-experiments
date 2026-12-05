package experiment

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/transport/v4/vnet"
	"github.com/pion/webrtc/v4/pkg/media"
)

func TestFrameScheduleSlowdownAndRecovery(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("skipping=%v", enabled), func(t *testing.T) {
			schedule := frameSchedule{interval: 20 * time.Millisecond, next: 20 * time.Millisecond, budget: 30 * time.Millisecond, enabled: enabled}
			for _, elapsed := range []time.Duration{20, 40, 60} {
				_, skipped, ready := schedule.take(elapsed * time.Millisecond)
				if skipped != 0 || !ready {
					t.Fatalf("normal frame: skipped=%d ready=%v", skipped, ready)
				}
			}
			scheduled, skipped, ready := schedule.take(200 * time.Millisecond)
			wantSkipped := 0
			if enabled {
				wantSkipped = 5
			}
			if skipped != wantSkipped || !ready {
				t.Fatalf("slowdown: skipped=%d ready=%v", skipped, ready)
			}
			if enabled && scheduled != 180*time.Millisecond {
				t.Fatalf("resumed at %s", scheduled)
			}
			for _, elapsed := range []time.Duration{220, 240, 260} {
				_, skipped, ready = schedule.take(elapsed * time.Millisecond)
				if skipped != 0 || !ready {
					t.Fatalf("recovery: skipped=%d ready=%v", skipped, ready)
				}
			}
		})
	}
}

func TestFrameScheduleDeadlineBoundary(t *testing.T) {
	schedule := frameSchedule{interval: 20 * time.Millisecond, next: 20 * time.Millisecond, budget: 5 * time.Millisecond, enabled: true}
	if _, skipped, ready := schedule.take(25 * time.Millisecond); skipped != 0 || !ready {
		t.Fatal("frame at its deadline must be eligible")
	}
	if _, skipped, ready := schedule.take(45*time.Millisecond + 1); skipped != 1 || ready {
		t.Fatal("expired frame must be skipped without generating a future frame")
	}
	if scheduled, skipped, ready := schedule.take(60 * time.Millisecond); scheduled != 60*time.Millisecond || skipped != 0 || !ready {
		t.Fatal("did not resume at next frame")
	}
}

type burstSource struct {
	calls int
	burst bool
	times []time.Duration
}

func (s *burstSource) ReadSample(elapsed time.Duration) (media.Sample, error) {
	s.calls++
	s.times = append(s.times, elapsed)
	size := 200
	if s.burst && s.calls == 3 {
		size = 16000
	}
	payload := make([]byte, size)
	fillSample(payload, s.calls, "video")
	return media.Sample{Data: payload, Duration: 20 * time.Millisecond}, nil
}

func TestFrameSkippingPacedSend(t *testing.T) {
	for _, controller := range []string{"fixed", "gcc"} {
		for _, enabled := range []bool{false, true} {
			for _, burst := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/skipping=%v/slowdown=%v", controller, enabled, burst), func(t *testing.T) {
					config := DefaultConfig()
					config.Controller.Mode = controller
					config.Controller.MinBitrate, config.Controller.InitialBitrate, config.Controller.MaxBitrate = 1000000, 1000000, 1000000
					config.Video.FrameSkipping = enabled
					config.Video.FrameLatencyBudget = 30 * time.Millisecond
					var mu sync.Mutex
					var sequences []uint16
					var timestamps []uint32
					filter := func(chunk vnet.Chunk) bool {
						data := chunk.UserData()
						if len(data) >= 12 && data[0]>>6 == 2 && !(data[1] >= 192 && data[1] <= 223) {
							mu.Lock()
							sequences = append(sequences, binary.BigEndian.Uint16(data[2:4]))
							if data[1]&0x80 != 0 {
								timestamps = append(timestamps, binary.BigEndian.Uint32(data[4:8]))
							}
							mu.Unlock()
						}
						return true
					}
					peers := openTestVideo(t, config, filter)
					var output bytes.Buffer
					session := &mediaSession{peers: peers.peers, track: peers.track, controller: peers.controller, sampler: peers.sampler, output: &output}
					source := &burstSource{burst: burst}
					result, err := session.send(mediaConfig{kind: "video", duration: 600 * time.Millisecond, sampleInterval: 20 * time.Millisecond, videoOptions: &config, source: source})
					if err != nil {
						t.Fatal(err)
					}
					if result.frames.Generated != uint64(source.calls) || result.frames.Sent != result.frames.Generated || result.samples != source.calls {
						t.Fatalf("incorrect counters: %+v calls=%d", result, source.calls)
					}
					if enabled && burst {
						if result.frames.Skipped == 0 || result.frames.SkipReason != "latency_budget_exceeded" || !strings.Contains(output.String(), "reason=latency_budget_exceeded") {
							t.Fatalf("missing skip accounting: %+v %s", result.frames, output.String())
						}
					} else if result.frames.Skipped != 0 {
						t.Fatalf("unexpected skipped frames: %+v", result.frames)
					}
					if source.calls < 10 || source.times[len(source.times)-1] < 500*time.Millisecond {
						t.Fatalf("sending did not recover: %v", source.times)
					}
					time.Sleep(50 * time.Millisecond)
					mu.Lock()
					defer mu.Unlock()
					for i := 1; i < len(sequences); i++ {
						if sequences[i] != sequences[i-1]+1 {
							t.Fatalf("skipping introduced RTP sequence gap: %d -> %d", sequences[i-1], sequences[i])
						}
					}
					var gap bool
					for i := 1; i < len(timestamps); i++ {
						if timestamps[i]-timestamps[i-1] > 1800 {
							gap = true
						}
					}
					if enabled && burst && !gap {
						t.Fatal("skipped frames did not advance RTP timestamp")
					}
				})
			}
		}
	}
}
