package experiment

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/pion/webrtc/v4/pkg/media"
)

func TestVideoFeedbackIntegration(t *testing.T) {
	for _, mode := range []string{"legacy", "fixed", "gcc"} {
		t.Run(mode, func(t *testing.T) {
			config := DefaultConfig()
			config.Controller.Mode, config.Controller.InitialBitrate = mode, 500_000
			config.Metrics.CSVPath = filepath.Join(t.TempDir(), "metrics.csv")
			session := openTestVideo(t, config, nil)
			peers, estimator, observer := session.peers, session.controller, session.observer
			monitor := session.sampler
			started := time.Now()
			monitor.Start(started)
			frame := time.Second / 30
			ticker := time.NewTicker(frame)
			defer ticker.Stop()
			changedTarget := false
			for i := 0; i < 90; i++ {
				<-ticker.C
				payloadBytes := 4000
				if estimator != nil {
					target := estimator.GetTargetBitrate()
					changedTarget = changedTarget || target != config.Controller.InitialBitrate
					if target < config.Controller.MinBitrate || target > config.Controller.MaxBitrate {
						t.Fatalf("target outside configured bounds: %d", target)
					}
					payloadBytes = videoPayloadBytes(target, frame)
				}
				payload := make([]byte, payloadBytes)
				fillSample(payload, i, "video")
				if err := session.track.local.WriteSample(media.Sample{Data: payload, Duration: frame}); err != nil {
					t.Fatal(err)
				}
				if i%15 == 14 {
					if err := monitor.Sample(peers.sender, peers.receiver, "send"); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := monitor.Close(); err != nil {
				t.Fatal(err)
			}
			sent, err := observer.Snapshot()
			if err != nil || sent.Packets == 0 || session.track.received.packets.Load() == 0 {
				t.Fatalf("no successful RTP delivery: sent=%+v received=%d err=%v", sent, session.track.received.packets.Load(), err)
			}
			if mode != "legacy" && observer.FeedbackReports() == 0 {
				t.Fatal("TWCC feedback never reached the sender")
			}
			if mode == "fixed" && changedTarget {
				t.Fatal("fixed controller changed its target")
			}
			if mode == "gcc" && !changedTarget {
				t.Fatal("GCC did not adapt after receiving TWCC feedback")
			}
			file, err := os.Open(config.Metrics.CSVPath)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			rows, err := csv.NewReader(file).ReadAll()
			if err != nil || len(rows) != 7 {
				t.Fatalf("expected header and six live snapshots: rows=%d err=%v", len(rows), err)
			}
			if rate, err := strconv.ParseFloat(rows[2][6], 64); err != nil || rate <= 0 {
				t.Fatalf("CSV has no measured sending throughput: %q", rows[2][6])
			}
			if mode == "legacy" && rows[1][5] != "" {
				t.Fatal("legacy mode reported a controller target that does not exist")
			}
			t.Logf("vnet integration: mode=%s RTP sent=%d received=%d TWCC reports=%d adapted=%v",
				mode, sent.Packets, session.track.received.packets.Load(), observer.FeedbackReports(), changedTarget)
		})
	}
}
